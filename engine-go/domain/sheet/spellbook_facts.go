package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/book"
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

func (f SpellLearned) applyTo(s *CharacterState) error {
	s.Spells = with(s.Spells, SpellDTO{ID: f.SpellID, CatalogSpellID: f.CatalogID, LearnedAt: f.LearnedAt}, spellOrder)
	return nil
}

// SpellForgotten é a magia que sai do grimório.
type SpellForgotten struct {
	SpellID int64 `json:"spellId"`
}

func (SpellForgotten) FactKind() string { return "spell-forgotten" }

func (f SpellForgotten) applyTo(s *CharacterState) error {
	s.Spells = without(s.Spells, func(spell SpellDTO) bool { return spell.ID == f.SpellID })
	return nil
}

// SpellMemorized é a magia memorizada, ou desmemorizada, pelo mago.
type SpellMemorized struct {
	SpellID   int64 `json:"spellId"`
	Memorized bool  `json:"memorized"`
}

func (SpellMemorized) FactKind() string { return "spell-memorized" }

func (f SpellMemorized) applyTo(s *CharacterState) error {
	spells, found := changed(s.Spells, func(spell SpellDTO) bool { return spell.ID == f.SpellID },
		func(spell *SpellDTO) { spell.Prepared = f.Memorized })
	if !found {
		return fmt.Errorf("a magia %d não está na ficha refeita %d", f.SpellID, s.ID)
	}
	s.Spells = spells
	return nil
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
	if knownSpellID(d.sheet, catalogID) != 0 {
		return 0, fmt.Errorf("a magia %q já está no grimório da ficha %d", catalogID, d.sheet.ID)
	}
	id := d.newID()
	return id, d.add(SpellLearned{SpellID: id, CatalogID: catalogID, LearnedAt: d.at})
}

// ForgetSpell tira a magia do grimório. A que não está lá não tem o que esquecer.
func (d *Decision) ForgetSpell(catalogID string) error {
	known := knownSpellID(d.sheet, catalogID)
	if known == 0 {
		return nil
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
	for _, spell := range d.sheet.Spells {
		if spell.CatalogSpellID != catalogID {
			continue
		}
		memorize := !spell.Prepared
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
func knownSpellID(state *CharacterState, catalogID string) int64 {
	for _, spell := range state.Spells {
		if spell.CatalogSpellID == catalogID {
			return spell.ID
		}
	}
	return 0
}
