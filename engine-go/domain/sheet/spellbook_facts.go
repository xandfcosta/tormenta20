package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/book"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
)

// O GRIMÓRIO: a magia aprendida, a esquecida, e a memorizada pelo mago (p37) — os fatos e a regra do livro que os
// decide, o círculo que se aprende, quem memoriza e quanto.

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

// LearnSpell põe a magia no grimório, e devolve o id da decisão da linha nova (`RecordedID` dá o real, depois da
// gravação).
//
// O livro é conferido aqui: uma magia que não existe seria uma linha órfã no grimório, que a ficha desenha como um
// espaço em branco. E o círculo também: aprende-se a magia "de um tipo e círculo que possa lançar com aquela
// classe" (p170), e a acima dele não se aprende (o conjurador, `CasterOf`). A magia de fora da lista das classes
// se aprende, porque um poder pode ensiná-la; a ficha só avisa. A que já está no grimório recusa.
func (d *Decision) LearnSpell(catalogID string) (int64, error) {
	if _, known := book.SpellByID(catalogID); !known {
		return 0, fmt.Errorf("a magia %q não existe no livro", catalogID)
	}
	dto, err := d.Sheet()
	if err != nil {
		return 0, err
	}
	if refusal := CasterOf(dto).Spell(catalogID).AboveTheCircle; refusal != "" {
		return 0, errors.New(refusal)
	}
	if known, err := knownSpellID(d.sheet, catalogID); err != nil || known != 0 {
		if err == nil {
			err = fmt.Errorf("a magia %q já está no grimório da ficha %d", catalogID, d.sheet.ID)
		}
		return 0, err
	}
	id := d.newID()
	return id, d.add(SpellLearned{SpellID: id, CatalogID: catalogID, LearnedAt: dbvalue.NowISO()})
}

// ForgetSpell tira a magia do grimório. A que não está lá não tem o que esquecer.
func (d *Decision) ForgetSpell(catalogID string) error {
	known, err := knownSpellID(d.sheet, catalogID)
	if err != nil || known == 0 {
		return err
	}
	return d.add(SpellForgotten{SpellID: known})
}

// ToggleMemorized memoriza ou desmemoriza a magia do mago (p37).
//
// Ela recebe a MAGIA e não o estado desejado: mandar "memorizada" perde para o clique repetido e para a segunda
// aba aberta no mesmo personagem — quem sabe o que está lá é a ficha refeita, e é ela que inverte. Memorizar
// pergunta ao conjurador (`MemorizeRefusal`): só o mago memoriza, e até metade do que conhece. Desmemorizar sempre
// se pode.
func (d *Decision) ToggleMemorized(catalogID string) error {
	spells, err := d.sheet.Spells()
	if err != nil {
		return err
	}
	for _, spell := range spells {
		if spell.Catalogspellid != catalogID {
			continue
		}
		memorize := spell.Prepared == 0
		if memorize {
			dto, err := d.Sheet()
			if err != nil {
				return err
			}
			if refusal := CasterOf(dto).MemorizeRefusal(catalogID); refusal != "" {
				return errors.New(refusal)
			}
		}
		return d.add(SpellMemorized{SpellID: spell.ID, Memorized: memorize})
	}
	return fmt.Errorf("a magia %q não está no grimório", catalogID)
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
