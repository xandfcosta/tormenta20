package character

import (
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// engineSheetOf é a ficha como o motor a lê, para um gesto que pergunta a ele: o mundo dela e o personagem. A recusa
// diz qual ficha e o que o gesto ia perguntar (`asks`), porque sem o motor o gesto não tem a quem.
//
//	world, ch, err := engineSheetOf(dto, "montar") // "a ficha 8 chegou sem o mundo dela, e montar pergunta ao motor"
func engineSheetOf(dto sheet.CharacterDTO, asks string) (*engine.Ruleset, engine.Character, error) {
	if dto.Ruleset == nil {
		return nil, engine.Character{}, fmt.Errorf("a ficha %d chegou sem o mundo dela, e %s pergunta ao motor", dto.ID, asks)
	}
	ch, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return nil, engine.Character{}, fmt.Errorf("a ficha %d não chegou ao motor (%v), e %s pergunta a ele", dto.ID, err, asks)
	}
	return dto.Ruleset, ch, nil
}
