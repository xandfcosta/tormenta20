package sheet

import (
	"context"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// recordCharacterFacts grava os fatos que um decisor tirou de `decidedOn`, a ficha refeita sobre a qual ele
// decidiu: se a linha do tempo andou desde então, ela recusa (`journal.ErrTimelineMoved`). Fora de gesto ela
// recusa, porque o fato sairia num commit e a ficha em outro.
func recordCharacterFacts(ctx context.Context, q *sqlcgen.Queries, decidedOn *CharacterState, facts ...characterFact) error {
	return sheetRecorder.Record(ctx, q, decidedOn, asJournalFacts(facts)...)
}

// recordCharacterFactsWithoutReading grava o fato que não depende do que a ficha tem — o item novo, a montaria, a
// forma —, sem conferir posição. A ficha sem linha do tempo recusa: toda ficha começa pelo nascimento, pela cópia
// ou, se é de antes do diário, pela gênese que o boot grava, e uma gênese gravada aqui esconderia a que escapou.
func recordCharacterFactsWithoutReading(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, facts ...characterFact,
) error {
	return sheetRecorder.RecordWithoutReading(ctx, q, characterID, asJournalFacts(facts)...)
}

// recordOnTheCommandSheet grava o que o CHAMADOR decidiu sobre a ficha refeita no mesmo comando — o nível que sai,
// a troca planejada —, sobre a ficha que o comando guarda: é ela que o chamador leu.
func recordOnTheCommandSheet(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, facts ...characterFact,
) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, state, facts...)
}

func asJournalFacts(facts []characterFact) []journal.Fact {
	recorded := make([]journal.Fact, len(facts))
	for i, fact := range facts {
		recorded[i] = fact
	}
	return recorded
}

// RecordBirth grava o nascimento da ficha: o gesto que a criou já escreveu as tabelas, e o fato leva a ficha
// inteira lida de volta pela mesma transação. É o primeiro fato da linha do tempo dela, e sobre a ficha que já tem
// algum ele recusa: o Append gravaria a gênese só na linha vazia, e o nascimento sumiria sem ninguém saber.
func RecordBirth(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return CharacterBorn{Rows: rows} })
}

// RecordGenesis grava a gênese da ficha que existia antes do diário: a ficha inteira como está, lida pela
// transação do gesto. Quem a chama é o boot (`character.RecordMissingGeneses`), uma vez por ficha sem linha do
// tempo; as que nascem ou são copiadas começam pelo fato delas.
func RecordGenesis(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return CharacterGenesis{Rows: rows} })
}

// CharacterMigrated é a ficha inteira como uma migração de dados a deixou, lida das tabelas e gravada no meio da
// linha do tempo (ver GLOSSARY, **migração da ficha**). Não muda nada nas tabelas: ela é o que as tabelas já têm.
type CharacterMigrated struct {
	Rows []db.Row `json:"rows"`
}

func (CharacterMigrated) FactKind() string { return "character-migrated" }

// RecordMigration grava a ficha como a migração de dados a deixou, lida pela transação do gesto. Quem a chama é o
// boot (`character.RecordPendingMigrations`), uma vez por ficha que a migração marcou; a ficha tem de ter linha do
// tempo, e a do boot que a começa (`RecordMissingGeneses`) roda antes.
func RecordMigration(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	rows, err := wholeSheetOf(ctx, characterID, "a migração")
	if err != nil {
		return err
	}
	return sheetRecorder.RecordWithoutReading(ctx, q, characterID, CharacterMigrated{Rows: rows})
}

// RecordCopy grava a cópia da ficha que entrou na campanha, como o RecordBirth grava o nascimento.
func RecordCopy(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return CharacterCopied{Rows: rows} })
}

func recordTheStart(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, start func([]db.Row) journal.Fact,
) error {
	return sheetRecorder.Start(ctx, q, characterID, func() (journal.Fact, error) {
		rows, err := wholeSheetOf(ctx, characterID, "o começo")
		if err != nil {
			return nil, err
		}
		return start(rows), nil
	})
}

// wholeSheetOf é a ficha inteira lida das tabelas pela transação do gesto, para o fato que a leva inteira: o começo
// da linha do tempo e a migração. Os dois diferem só no que exigem da linha do tempo, e é isso que cada um diz ao
// funil.
func wholeSheetOf(ctx context.Context, characterID int64, what string) ([]db.Row, error) {
	conn, open := journal.OpenTx(ctx)
	if !open {
		return nil, fmt.Errorf("%s da ficha %d pede um gesto aberto (journal.GestureTx.Do)", what, characterID)
	}
	return db.SheetRows.Rows(ctx, conn, characterID)
}
