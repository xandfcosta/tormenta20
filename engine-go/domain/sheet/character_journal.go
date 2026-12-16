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

// RecordBirth grava o nascimento da ficha: o gesto que a criou já escreveu as tabelas, e o fato leva a ficha
// inteira lida de volta pela mesma transação. É o primeiro fato da linha do tempo dela, e sobre a ficha que já tem
// algum ele recusa: o Append gravaria a gênese só na linha vazia, e o nascimento sumiria sem ninguém saber.
func RecordBirth(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.CharacterRow) journal.Fact { return CharacterBorn{Rows: rows} })
}

// RecordCopy grava a cópia da ficha que entrou na campanha, como o RecordBirth grava o nascimento.
func RecordCopy(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.CharacterRow) journal.Fact { return CharacterCopied{Rows: rows} })
}

func recordTheStart(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, start func([]db.CharacterRow) journal.Fact,
) error {
	conn, open := journal.OpenTx(ctx)
	if !open {
		return fmt.Errorf("começar a linha do tempo da ficha %d pede um gesto aberto (journal.GestureTx.Do)", characterID)
	}
	recorded, err := journal.FactsIn(ctx, q, journal.CharacterTimeline(characterID))
	if err != nil {
		return err
	}
	if recorded != 0 {
		return fmt.Errorf("a ficha %d já tem %d fatos, e o nascimento ou a cópia só se grava como o primeiro",
			characterID, recorded)
	}
	rows, err := db.CharacterRows(ctx, conn, characterID)
	if err != nil {
		return err
	}
	_, err = journal.Append(ctx, q, journal.CharacterTimeline(characterID), func() (journal.Fact, error) {
		return start(rows), nil
	})
	return err
}
