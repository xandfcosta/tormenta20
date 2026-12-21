package sheet

import (
	"context"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// OS FATOS DO GRIMÓRIO: a magia aprendida, a esquecida, e a memorizada pelo mago (p37). A regra do livro — o
// círculo que se aprende, quem memoriza e quanto — fica com quem chama; aqui mora o que vira linha.

// SpellLearned é a magia posta no grimório, com o id que a linha ganha e a hora em que entrou.
type SpellLearned struct {
	SpellID   int64  `json:"spellId"`
	CatalogID string `json:"catalogId"`
	LearnedAt string `json:"learnedAt"`
}

func (SpellLearned) FactKind() string { return "spell-learned" }

func (f SpellLearned) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{db.PutRow("character_spells", map[string]any{
		"id": f.SpellID, "characterId": id, "catalogSpellId": f.CatalogID, "prepared": 0, "learnedAt": f.LearnedAt,
	}, "id")}
}

// SpellForgotten é a magia que sai do grimório.
type SpellForgotten struct {
	SpellID int64 `json:"spellId"`
}

func (SpellForgotten) FactKind() string { return "spell-forgotten" }

func (f SpellForgotten) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.DeleteRow("character_spells", map[string]any{"id": f.SpellID})}
}

// SpellMemorized é a magia memorizada, ou desmemorizada, pelo mago.
type SpellMemorized struct {
	SpellID   int64 `json:"spellId"`
	Memorized bool  `json:"memorized"`
}

func (SpellMemorized) FactKind() string { return "spell-memorized" }

func (f SpellMemorized) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.PatchRow("character_spells", map[string]any{"id": f.SpellID},
		map[string]any{"prepared": boolColumn(f.Memorized)})}
}

// LearnSpell põe a magia `catalogID` no grimório e devolve o id da linha. A que já está lá recusa.
//
//	id, err := sheet.LearnSpell(ctx, q, characterID, "bola-de-fogo")
func LearnSpell(ctx context.Context, q *sqlcgen.Queries, characterID int64, catalogID string) (int64, error) {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return 0, err
	}
	if known, err := knownSpellID(state, catalogID); err != nil || known != 0 {
		if err == nil {
			err = fmt.Errorf("a magia %q já está no grimório da ficha %d", catalogID, characterID)
		}
		return 0, err
	}
	next, err := nextSheetID(ctx, "character_spells", fmt.Sprintf("aprender %q na ficha %d", catalogID, characterID))
	if err != nil {
		return 0, err
	}
	return next, recordCharacterFacts(ctx, q, state, SpellLearned{SpellID: next, CatalogID: catalogID, LearnedAt: dbvalue.NowISO()})
}

// ForgetSpell tira a magia `catalogID` do grimório. A que não está lá não tem o que esquecer.
func ForgetSpell(ctx context.Context, q *sqlcgen.Queries, characterID int64, catalogID string) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	known, err := knownSpellID(state, catalogID)
	if err != nil || known == 0 {
		return err
	}
	return recordCharacterFacts(ctx, q, state, SpellForgotten{SpellID: known})
}

// SetSpellMemorized grava a magia `spellID` do grimório como memorizada, ou não.
func SetSpellMemorized(ctx context.Context, q *sqlcgen.Queries, characterID, spellID int64, memorized bool) error {
	return recordCharacterFactsWithoutReading(ctx, q, characterID, SpellMemorized{SpellID: spellID, Memorized: memorized})
}

// knownSpellID é o id da magia no grimório, e zero quando ela não está lá.
func knownSpellID(state *CharacterState, catalogID string) (int64, error) {
	spells, err := state.Spells()
	if err != nil {
		return 0, err
	}
	for _, spell := range spells {
		if spell.Catalogspellid == catalogID {
			return spell.ID, nil
		}
	}
	return 0, nil
}
