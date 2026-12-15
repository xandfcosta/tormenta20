package sheet

import (
	"context"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// recordCharacterFacts grava os fatos na linha do tempo do personagem e os aplica às tabelas da ficha, na
// transação do gesto: o fato e a projeção que ele explica saem no mesmo commit. A primeira vez, a gênese leva a
// ficha inteira como estava, lida pela mesma transação.
//
// Fora de gesto ela recusa: sem a transação, a gênese leria por outra conexão, e o fato sairia num commit e a
// ficha em outro.
func recordCharacterFacts(ctx context.Context, q *sqlcgen.Queries, characterID int64, facts ...journal.Fact) error {
	if len(facts) == 0 {
		return nil
	}
	conn, open := journal.OpenTx(ctx)
	if !open {
		return fmt.Errorf("o fato %s da ficha %d pede um gesto aberto (journal.GestureTx.Do)", facts[0].FactKind(),
			characterID)
	}
	genesis := func() (journal.Fact, error) {
		rows, err := db.CharacterRows(ctx, conn, characterID)
		return CharacterGenesis{Rows: rows}, err
	}
	if err := journal.Append(ctx, q, journal.CharacterTimeline(characterID), genesis, facts...); err != nil {
		return err
	}
	for _, fact := range facts {
		if err := projectCharacterFact(ctx, q, characterID, fact); err != nil {
			return err
		}
	}
	return nil
}

// projectCharacterFact aplica o fato às tabelas da ficha. É o único código que grava o que estes fatos dizem, e
// faz o mesmo que o `ApplyCharacterFact` faz à ficha refeita.
func projectCharacterFact(ctx context.Context, q *sqlcgen.Queries, characterID int64, fact journal.Fact) error {
	var at string
	switch f := fact.(type) {
	case ConditionMarked:
		if err := q.AddCharacterActiveCondition(ctx, sqlcgen.AddCharacterActiveConditionParams{
			Characterid: characterID, Conditionid: f.Condition,
		}); err != nil {
			return fmt.Errorf("pôr a condição %q na ficha %d: %w", f.Condition, characterID, err)
		}
		at = f.At
	case ConditionCleared:
		if err := q.RemoveCharacterActiveCondition(ctx, sqlcgen.RemoveCharacterActiveConditionParams{
			Characterid: characterID, Conditionid: f.Condition,
		}); err != nil {
			return fmt.Errorf("tirar a condição %q da ficha %d: %w", f.Condition, characterID, err)
		}
		at = f.At
	case WildShapeReverted:
		if err := q.ClearCharacterWildShape(ctx, characterID); err != nil {
			return fmt.Errorf("reverter a forma selvagem da ficha %d: %w", characterID, err)
		}
		at = f.At
	case DamageSet:
		if err := saveDamage(ctx, q, characterID, f); err != nil {
			return err
		}
		at = f.At
	case TempPoolsDrained:
		if err := writeDrain(ctx, q, f); err != nil {
			return err
		}
		at = f.At
	case TempPoolRestored:
		p := f.Pool
		if err := q.RestoreActiveEffect(ctx, sqlcgen.RestoreActiveEffectParams{
			ID: p.ID, Characterid: characterID, Source: p.Source, Catalogid: p.CatalogID, Scope: p.Scope,
			Modifiers: p.Modifiers, Createdat: p.CreatedAt,
		}); err != nil {
			return fmt.Errorf("devolver a poça %s da ficha %d: %w", p.CatalogID, characterID, err)
		}
		at = f.At
	default:
		return fmt.Errorf("o fato %s não tem projeção na ficha", fact.FactKind())
	}
	// O updatedAt É a versão da ficha: a ficha embutida e a fila da Mesa se renovam por ele.
	if err := q.TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: at, ID: characterID}); err != nil {
		return fmt.Errorf("carimbar a ficha %d: %w", characterID, err)
	}
	return nil
}
