package sheet

import (
	"context"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// recordCharacterFacts grava os fatos na linha do tempo do personagem e as mudanças de linha deles nas tabelas da
// ficha, na transação do gesto: o fato e a projeção que ele explica saem no mesmo commit. A primeira vez, a
// gênese leva a ficha inteira como estava, lida pela mesma transação.
//
// Fora de gesto ela recusa: sem a transação, a gênese leria por outra conexão, e o fato sairia num commit e a
// ficha em outro.
func recordCharacterFacts(ctx context.Context, q *sqlcgen.Queries, characterID int64, facts ...characterFact) error {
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
	recorded := make([]journal.Fact, len(facts))
	for i, fact := range facts {
		recorded[i] = fact
	}
	recordedAt, err := journal.Append(ctx, q, journal.CharacterTimeline(characterID), genesis, recorded...)
	if err != nil {
		return err
	}
	for _, fact := range facts {
		if err := db.WriteCharacterRows(ctx, conn, rowChangesOf(fact, characterID, recordedAt)...); err != nil {
			return fmt.Errorf("projetar o fato %s na ficha %d: %w", fact.FactKind(), characterID, err)
		}
	}
	return nil
}
