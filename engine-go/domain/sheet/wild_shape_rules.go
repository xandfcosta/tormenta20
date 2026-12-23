package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// WildShapeFits confere a forma contra o quadro da p63 e os poderes do druida, e devolve a forma como se grava e o
// PM que ela custa.
func WildShapeFits(dto CharacterDTO, shape engine.WildShape) (engine.WildShape, int, error) {
	if _, found := engine.WildShapeStatsOf(shape.Form, shape.Tier); !found {
		return shape, 0, fmt.Errorf("a forma %q no nível %q não está no quadro da p63", shape.Form, shape.Tier)
	}
	if err := primalFormFits(dto, shape); err != nil {
		return shape, 0, err
	}
	stats, _ := engine.WildShapeStatsOfShape(shape)
	if powerID := engine.WildTierPowerID(shape.Tier); !OwnsPower(dto, powerID) {
		return shape, 0, fmt.Errorf("a forma %s pede o poder %s, e o personagem não o tem (p62)", shape.Tier, powerName(powerID))
	}
	if !slices.Contains(engine.WildShapeDamageTypes, shape.DamageType) {
		return shape, 0, fmt.Errorf("o dano da arma da forma é corte, impacto ou perfuração (p63), e veio %q", shape.DamageType)
	}
	if _, chosen := stats.Moves[shape.Movement]; stats.Moves != nil && !chosen {
		return shape, 0, fmt.Errorf("a %s pede o deslocamento escolhido (p63), e veio %q", engine.WildFormName(shape.Form), shape.Movement)
	}
	if stats.Moves == nil {
		shape.Movement = ""
	}
	// O custo da forma passa pelas regras de custo da ficha, com a classe do poder dela.
	cost := AbilityCostRules(dto).Price(engine.WildTierPM(shape.Tier), book.ClassOfPower(engine.WildTierPowerID(shape.Tier)))
	return shape, cost, nil
}

// primalFormFits confere a segunda forma da Forma Primal (p62): ela pede o poder, é OUTRO animal ("dois
// tipos"), e a arma e o tamanho vêm de uma das duas.
func primalFormFits(dto CharacterDTO, shape engine.WildShape) error {
	if shape.Second == "" {
		return nil
	}
	if !OwnsPower(dto, engine.PrimalFormPowerID) {
		return fmt.Errorf("a segunda forma pede o poder Forma Primal (p62), e o personagem não o tem")
	}
	if shape.Second == shape.Form {
		return fmt.Errorf("a Forma Primal são dois tipos de animais (p62), e veio %s duas vezes", engine.WildFormName(shape.Form))
	}
	if _, found := engine.WildShapeStatsOf(shape.Second, shape.Tier); !found {
		return fmt.Errorf("a segunda forma %q no nível %q não está no quadro da p63", shape.Second, shape.Tier)
	}
	for _, from := range []engine.WildForm{shape.WeaponFrom, shape.SizeFrom} {
		if from != "" && from != shape.Form && from != shape.Second {
			return fmt.Errorf("a arma e o tamanho vêm de uma das duas formas (%s ou %s), e veio %q",
				engine.WildFormName(shape.Form), engine.WildFormName(shape.Second), from)
		}
	}
	return nil
}

// powerName é o nome do poder para a recusa, ou o id quando o catálogo não o conhece.
func powerName(id string) string {
	if power, found := book.ClassPowers()[id]; found {
		return power.Name
	}
	return id
}
