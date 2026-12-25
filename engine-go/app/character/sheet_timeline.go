package character

import (
	"context"
	"fmt"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// sheetRecorder é o registro da linha do tempo da ficha (`journal.Recorder`): aqui fica o que é só da ficha — como
// ela começa, como se lê, se aplica e se projeta um fato dela —, e o resto é o mesmo da campanha. O comando decide
// sobre a ficha que ele refez, e a gravação confere que ela não andou desde então (ADR 0015).
var sheetRecorder = journal.Recorder[*RebuiltSheet]{
	What:       "a ficha",
	StartedBy:  "o nascimento, a cópia ou a gênese do boot",
	Timeline:   journal.CharacterTimeline,
	StartKinds: WholeSheetFactKinds,
	New:        NewRebuiltSheet,
	Decode:     DecodeSheetFact,
	Apply:      ApplySheetFact,
	Project:    projectSheetFact,
	Portrait: func(rebuilt *RebuiltSheet) (journal.Fact, error) {
		rows, err := sheetToRows(rebuilt.CharacterState)
		return CharacterPortrait{Rows: rows}, err
	},
}

// projectSheetFact grava nas tabelas, pela transação do gesto, as linhas que o fato mudou: ela o aplica a uma cópia da
// ficha de antes e compara as duas (`sheetChanges`). O fato de ficha inteira não se projeta: as tabelas já são ele.
func projectSheetFact(
	ctx context.Context, tx sqlcgen.DBTX, characterID int64, before *RebuiltSheet, fact journal.Fact, recordedAt string,
) error {
	if _, whole := wholeSheetIn(fact); whole {
		return nil
	}
	if before == nil {
		return fmt.Errorf("a ficha %d não foi refeita, e sem a de antes não há como saber que linhas o fato mudou",
			characterID)
	}
	// A cópia rasa basta: as listas da ficha nunca mudam no lugar (`sheet.CharacterState`).
	after := *before.CharacterState
	if err := sheet.ApplyCharacterFact(&after, fact, recordedAt); err != nil {
		return err
	}
	changes, err := sheetChanges(before.CharacterState, &after)
	if err != nil {
		return err
	}
	return db.SheetRows.Write(ctx, tx, changes...)
}

// RecordBirth grava o nascimento da ficha: o gesto que a criou já escreveu as tabelas, e o fato leva a ficha
// inteira lida de volta pela mesma transação. É o primeiro fato da linha do tempo dela, e sobre a ficha que já tem
// algum ele recusa: o Append gravaria a gênese só na linha vazia, e o nascimento sumiria sem ninguém saber.
func RecordBirth(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return CharacterBorn{Rows: rows} })
}

// RecordGenesis grava a gênese da ficha que existia antes do diário: a ficha inteira como está, lida pela
// transação do gesto. Quem a chama é o boot (`Boot.RecordMissingGeneses`), uma vez por ficha sem linha do
// tempo; as que nascem ou são copiadas começam pelo fato delas.
func RecordGenesis(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.Row) journal.Fact { return CharacterGenesis{Rows: rows} })
}

// RecordMigration grava a ficha como a migração de dados a deixou, lida pela transação do gesto. Quem a chama é o
// boot (`Boot.RecordPendingMigrations`), uma vez por ficha que a migração marcou; a ficha tem de ter linha do
// tempo, e a do boot que a começa (`Boot.RecordMissingGeneses`) roda antes.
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

// OpenedSheet é a decisão de um comando com a ficha refeita de que ela partiu: a decisão é regra e não sabe de linha do
// tempo, e a gravação precisa da posição que a ficha tinha quando se decidiu sobre ela (ADR 0015).
type OpenedSheet struct {
	*sheet.Decision
	decidedOn *RebuiltSheet
	// loansBefore são os parceiros passados a outros quando a decisão abriu: gravar os fatos leva o `decidedOn` para depois
	// deles, e a comparação não veria o parceiro que voltou.
	loansBefore []engine.PartnerLoan
}

// mintedIn é a tabela em que mora cada espécie de linha nova (`sheet.MintedKind`): é a sequência dela que dá o id.
var mintedIn = map[sheet.MintedKind]string{
	sheet.MintedEffect:       "active_effects",
	sheet.MintedSpell:        "character_spells",
	sheet.MintedExpertise:    "character_expertises",
	sheet.MintedLevelChoice:  "character_level_choices",
	sheet.MintedItem:         "character_items",
	sheet.MintedDose:         "character_item_doses",
	sheet.MintedGrantedPower: "character_granted_powers",
	sheet.MintedPartnerLoan:  "character_partner_loans",
}

// RecordDecision grava os fatos da decisão, numa transação aberta pelo comando; fora de uma ela recusa, porque o
// fato sairia num commit e a ficha em outro. Se a ficha andou desde que ela foi refeita, recusa com
// `journal.ErrTimelineMoved` sem gravar nada, e o comando decide de novo.
//
//	err := gestureTx.Do(ctx, "gravar o atributo", func(ctx context.Context) error {
//		return character.RecordDecision(ctx, gestureTx.Queries(ctx), opened)
//	})
func RecordDecision(ctx context.Context, q *sqlcgen.Queries, opened *OpenedSheet) error {
	if !opened.Changes() {
		return nil
	}
	decided, err := opened.FactsToRecord(func(kind sheet.MintedKind) (int64, error) {
		conn, open := journal.OpenTx(ctx)
		if !open {
			return 0, fmt.Errorf("o id de uma linha nova (%s) pede um gesto aberto (journal.GestureTx.Do)", kind)
		}
		table, known := mintedIn[kind]
		if !known {
			return 0, fmt.Errorf("a linha nova da espécie %q não diz em que tabela mora: ligue-a em `mintedIn`", kind)
		}
		return db.SheetRows.NextID(ctx, conn, table)
	})
	if err != nil {
		return err
	}
	facts := make([]journal.Fact, len(decided))
	for i, fact := range decided {
		facts[i] = fact
	}
	return sheetRecorder.Record(ctx, q, opened.decidedOn, facts...)
}
