package sheet

import (
	"context"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// recordCharacterFacts grava os fatos que um decisor tirou da ficha. Fora de gesto ela recusa, porque o fato sairia
// num commit e a ficha em outro.
//
// A ficha sem linha do tempo também recusa: toda ficha começa pelo nascimento, pela cópia ou, se é de antes do
// diário, pela gênese que o boot grava. Uma gênese gravada aqui esconderia a ficha que escapou desses três.
func recordCharacterFacts(ctx context.Context, q *sqlcgen.Queries, characterID int64, facts ...characterFact) error {
	if len(facts) == 0 {
		return nil
	}
	noTimeline := func() (journal.Fact, error) {
		return nil, fmt.Errorf("a ficha %d não tem linha do tempo, e o fato %s só se grava depois do nascimento, da "+
			"cópia ou da gênese do boot", characterID, facts[0].FactKind())
	}
	recorded := make([]journal.Fact, len(facts))
	for i, fact := range facts {
		recorded[i] = fact
	}
	return appendToSheet(ctx, q, characterID, noTimeline, recorded...)
}

// appendToSheet é a ÚNICA gravação na linha do tempo da ficha, e é por ser a única que a ficha que o gesto guardou
// continua sendo a linha do tempo: ela grava os fatos, projeta nas tabelas os que mudam linhas, aplica cada um à
// ficha guardada e, ao cruzar um múltiplo do `portraitEvery`, grava o retrato. O que a linha do tempo vazia ganha
// antes dos fatos vem por parâmetro, como no `journal.Append`: o começo da ficha, ou a recusa de quem pede a linha
// começada.
//
// O fato de ficha inteira não se projeta: as tabelas já são ele.
func appendToSheet(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, onEmpty func() (journal.Fact, error),
	facts ...journal.Fact,
) error {
	conn, open := journal.OpenTx(ctx)
	if !open {
		// Sem fato não se chega aqui fora do gesto: o começo passa antes pelo `wholeSheetOf`, que já recusa.
		return fmt.Errorf("o fato %s da ficha %d pede um gesto aberto (journal.GestureTx.Do)",
			facts[0].FactKind(), characterID)
	}
	timeline := journal.CharacterTimeline(characterID)
	// Sem a ficha guardada, a posição vem do banco, e o retrato refaz a ficha depois de gravar.
	state, kept := journal.KeptInGesture[*CharacterState](ctx, rebuiltSheetKey(characterID))
	before := int64(0)
	if kept {
		before = state.Position
	} else {
		var err error
		if before, err = journal.FactsIn(ctx, q, timeline); err != nil {
			return err
		}
	}
	recordedAt, err := journal.Append(ctx, q, timeline, onEmpty, facts...)
	if err != nil {
		return err
	}
	for _, fact := range facts {
		changed, projects := fact.(characterFact)
		if !projects {
			continue
		}
		if err := db.WriteCharacterRows(ctx, conn, rowChangesOf(changed, characterID, recordedAt)...); err != nil {
			return fmt.Errorf("projetar o fato %s na ficha %d: %w", fact.FactKind(), characterID, err)
		}
	}
	if kept {
		if err := state.follow(recordedAt, facts...); err != nil {
			return err
		}
	}
	if (before+int64(len(facts)))/portraitEvery == before/portraitEvery {
		return nil
	}
	// O retrato sai da ficha REFEITA, e não das tabelas: uma gravação por fora da projeção não entra na história.
	if state, err = loadCharacterState(ctx, q, characterID); err != nil {
		return err
	}
	portrait := state.portrait()
	if recordedAt, err = journal.Append(ctx, q, timeline, onEmpty, portrait); err != nil {
		return err
	}
	return state.follow(recordedAt, portrait)
}

// RecordBirth grava o nascimento da ficha: o gesto que a criou já escreveu as tabelas, e o fato leva a ficha
// inteira lida de volta pela mesma transação. É o primeiro fato da linha do tempo dela, e sobre a ficha que já tem
// algum ele recusa: o Append gravaria a gênese só na linha vazia, e o nascimento sumiria sem ninguém saber.
func RecordBirth(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.CharacterRow) journal.Fact { return CharacterBorn{Rows: rows} })
}

// RecordGenesis grava a gênese da ficha que existia antes do diário: a ficha inteira como está, lida pela
// transação do gesto. Quem a chama é o boot (`character.RecordMissingGeneses`), uma vez por ficha sem linha do
// tempo; as que nascem ou são copiadas começam pelo fato delas.
func RecordGenesis(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.CharacterRow) journal.Fact { return CharacterGenesis{Rows: rows} })
}

// CharacterMigrated é a ficha inteira como uma migração de dados a deixou, lida das tabelas e gravada no meio da
// linha do tempo (ver GLOSSARY, **migração da ficha**). Não muda nada nas tabelas: ela é o que as tabelas já têm.
type CharacterMigrated struct {
	Rows []db.CharacterRow `json:"rows"`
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
	return appendToSheet(ctx, q, characterID, func() (journal.Fact, error) {
		return nil, fmt.Errorf("a ficha %d foi marcada como migrada e não tem linha do tempo: a gênese do boot "+
			"roda antes da migração da ficha", characterID)
	}, CharacterMigrated{Rows: rows})
}

// RecordCopy grava a cópia da ficha que entrou na campanha, como o RecordBirth grava o nascimento.
func RecordCopy(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	return recordTheStart(ctx, q, characterID, func(rows []db.CharacterRow) journal.Fact { return CharacterCopied{Rows: rows} })
}

func recordTheStart(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, start func([]db.CharacterRow) journal.Fact,
) error {
	recorded, err := journal.FactsIn(ctx, q, journal.CharacterTimeline(characterID))
	if err != nil {
		return err
	}
	if recorded != 0 {
		return fmt.Errorf("a ficha %d já tem %d fatos, e o nascimento, a cópia ou a gênese só se grava como o primeiro",
			characterID, recorded)
	}
	rows, err := wholeSheetOf(ctx, characterID, "o começo")
	if err != nil {
		return err
	}
	return appendToSheet(ctx, q, characterID, func() (journal.Fact, error) { return start(rows), nil })
}

// wholeSheetOf é a ficha inteira lida das tabelas pela transação do gesto, para o fato que a leva inteira: o começo
// da linha do tempo e a migração. Os dois diferem só no que exigem da linha do tempo, e é isso que cada um diz ao
// funil.
func wholeSheetOf(ctx context.Context, characterID int64, what string) ([]db.CharacterRow, error) {
	conn, open := journal.OpenTx(ctx)
	if !open {
		return nil, fmt.Errorf("%s da ficha %d pede um gesto aberto (journal.GestureTx.Do)", what, characterID)
	}
	return db.CharacterRows(ctx, conn, characterID)
}
