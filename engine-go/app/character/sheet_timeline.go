package character

import (
	"context"
	"fmt"
	"t20engine/domain/sheet"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// sheetRecorder é o registro da linha do tempo da ficha (`journal.Recorder`): aqui fica o que é só da ficha — como
// ela começa, como se lê, se aplica e se projeta um fato dela —, e o resto é o mesmo da campanha. O comando decide
// sobre a ficha que ele refez, e a gravação confere que ela não andou desde então (ADR 0015).
var sheetRecorder = journal.Recorder[*sheet.CharacterState]{
	What:       "a ficha",
	StartedBy:  "o nascimento, a cópia ou a gênese do boot",
	Timeline:   journal.CharacterTimeline,
	StartKinds: sheet.WholeSheetFactKinds,
	New:        func() *sheet.CharacterState { return &sheet.CharacterState{} },
	Decode:     sheet.DecodeCharacterFact,
	Apply:      sheet.ApplyCharacterFact,
	Project:    projectCharacterFact,
	Portrait:   func(s *sheet.CharacterState) journal.Fact { return s.Portrait() },
}

// projectCharacterFact grava nas tabelas da ficha o fato que muda linhas, pela transação do gesto. O fato de ficha
// inteira não se projeta: as tabelas já são ele.
func projectCharacterFact(ctx context.Context, tx sqlcgen.DBTX, characterID int64, fact journal.Fact,
	recordedAt string,
) error {
	changes, projects := sheet.RowChangesOf(fact, characterID, recordedAt)
	if !projects {
		return nil
	}
	return db.SheetRows.Write(ctx, tx, changes...)
}

// RecordBirth grava o nascimento da ficha: o gesto que a criou já escreveu as tabelas, e o fato leva a ficha
// inteira lida de volta pela mesma transação. É o primeiro fato da linha do tempo dela, e sobre a ficha que já tem
// algum ele recusa: o Append gravaria a gênese só na linha vazia, e o nascimento sumiria sem ninguém saber.
func RecordBirth(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return sheet.CharacterBorn{Rows: rows} })
}

// RecordGenesis grava a gênese da ficha que existia antes do diário: a ficha inteira como está, lida pela
// transação do gesto. Quem a chama é o boot (`Boot.RecordMissingGeneses`), uma vez por ficha sem linha do
// tempo; as que nascem ou são copiadas começam pelo fato delas.
func RecordGenesis(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return sheet.CharacterGenesis{Rows: rows} })
}

// RecordMigration grava a ficha como a migração de dados a deixou, lida pela transação do gesto. Quem a chama é o
// boot (`Boot.RecordPendingMigrations`), uma vez por ficha que a migração marcou; a ficha tem de ter linha do
// tempo, e a do boot que a começa (`Boot.RecordMissingGeneses`) roda antes.
func RecordMigration(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	rows, err := wholeSheetOf(ctx, characterID, "a migração")
	if err != nil {
		return err
	}
	return sheetRecorder.RecordWithoutReading(ctx, q, characterID, sheet.CharacterMigrated{Rows: rows})
}

// RecordCopy grava a cópia da ficha que entrou na campanha, como o RecordBirth grava o nascimento.
func RecordCopy(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return sheet.CharacterCopied{Rows: rows} })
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

// RecordDecision grava os fatos da decisão, numa transação aberta pelo comando; fora de uma ela recusa, porque o
// fato sairia num commit e a ficha em outro. Se a ficha andou desde que ela foi refeita, recusa com
// `journal.ErrTimelineMoved` sem gravar nada, e o comando decide de novo.
//
//	err := gestureTx.Do(ctx, "gravar o atributo", func(ctx context.Context) error {
//		return character.RecordDecision(ctx, gestureTx.Queries(ctx), decision)
//	})
func RecordDecision(ctx context.Context, q *sqlcgen.Queries, decision *sheet.Decision) error {
	if !decision.Changes() {
		return nil
	}
	facts, err := decision.FactsToRecord(func(table string) (int64, error) {
		conn, open := journal.OpenTx(ctx)
		if !open {
			return 0, fmt.Errorf("o id de uma linha nova de %s pede um gesto aberto (journal.GestureTx.Do)", table)
		}
		return db.SheetRows.NextID(ctx, conn, table)
	})
	if err != nil {
		return err
	}
	return sheetRecorder.Record(ctx, q, decision.DecidedOn(), facts...)
}
