package book

import (
	"slices"
	"strings"
)

// O CRESCIMENTO DE UMA HABILIDADE: em que níveis da classe ela ganha um degrau.
//
// O livro escreve isso de dois jeitos. O Ataque Especial ganha um verbete por degrau ("Ataque Especial +8", p65), e a Fúria
// cresce no texto dela, sem nome novo (p41). Quem vende o degrau é sempre a habilidade de base, pelo nível na classe.

// lastClassLevel é o último nível que uma classe alcança (p35).
const lastClassLevel = 20

// GrowthLevels são os níveis da classe em que a habilidade `id` ganha um degrau, vazio na que não cresce.
//
//	GrowthLevels("class.barbaro.furia") // [6 11 16]
func GrowthLevels(id string) []int {
	power, known := ClassPowers()[id]
	if !known {
		return nil
	}
	if power.Choice != nil && len(power.Choice.CountLevels) > 0 {
		return slices.DeleteFunc(slices.Clone(power.Choice.CountLevels), func(level int) bool {
			return power.GrantedAtLevel != nil && level <= *power.GrantedAtLevel
		})
	}
	first, every := growthStep(power)
	if first <= 0 || every <= 0 {
		return nil
	}
	levels := []int{}
	for level := first; level <= lastClassLevel; level += every {
		levels = append(levels, level)
	}
	return levels
}

// growthStep é o nível do primeiro degrau e de quantos em quantos vêm os outros, onde quer que o verbete os escreva: no
// impulso do golpe, no situacional ou na ativação.
func growthStep(power ClassPower) (first, every int) {
	if power.Boost != nil {
		return power.Boost.Degrees.FirstStepLevel, power.Boost.Degrees.StepEveryLevels
	}
	if power.Degrees != nil {
		return power.Degrees.FirstStepLevel, power.Degrees.StepEveryLevels
	}
	if activation := ActivationOf(power.ID, ""); activation != nil && activation.Scaling != nil {
		return activation.Scaling.FirstStepLevel, activation.Scaling.StepEveryLevels
	}
	return 0, 0
}

// GrownAbility é a habilidade de base que o verbete `id` faz crescer, vazio quando ele não é o degrau de nenhuma.
//
//	GrownAbility("class.guerreiro.ataque-especial-8") // "class.guerreiro.ataque-especial-4"
func GrownAbility(id string) string {
	step, known := ClassPowers()[id]
	if !known || step.GrantedAtLevel == nil {
		return ""
	}
	for baseID, base := range ClassPowers() {
		if baseID != id && base.ClassName == step.ClassName && base.GrantedAtLevel != nil &&
			nameWithoutDegree(base.Name) == nameWithoutDegree(step.Name) && slices.Contains(GrowthLevels(baseID), *step.GrantedAtLevel) {
			return baseID
		}
	}
	return ""
}

// nameWithoutDegree tira do nome o tamanho do degrau: "Ataque Especial +8" e "Golpe Divino (+2d8)" são "Ataque Especial" e
// "Golpe Divino".
func nameWithoutDegree(name string) string {
	if at := strings.IndexAny(name, "0123456789"); at >= 0 {
		name = name[:at]
	}
	return strings.TrimRight(name, " (+")
}
