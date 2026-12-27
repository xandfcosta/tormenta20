package sheet

import (
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O TREINO QUE FAZ CRESCER uma habilidade que o personagem já tem: a Fúria do bárbaro 5, que no 6º ganha um degrau (p41).

// trainingInForce é o treino da ficha com a habilidade de base que ele faz crescer: o degrau com verbete próprio é um id, e
// quem o vende é outro.
func trainingInForce(training *engine.Training) *engine.Training {
	if training == nil {
		return nil
	}
	inForce := *training
	inForce.Grows = book.GrownAbility(training.Ability)
	return &inForce
}

// growthsAtNextLevel são as habilidades de `held` que crescem no nível `classLevel` de `class` sem que uma das novas, em
// `gained`, já seja o degrau delas.
func growthsAtNextLevel(held, gained []OwnedPower, class string, classLevel int64) []OwnedPower {
	growths := []OwnedPower{}
	for _, power := range held {
		if power.Owner != class || !slices.Contains(book.GrowthLevels(power.ID), int(classLevel)) {
			continue
		}
		if slices.ContainsFunc(gained, func(step OwnedPower) bool { return book.GrownAbility(step.ID) == power.ID }) {
			continue
		}
		power.Name = growthName(power.Name)
		growths = append(growths, power)
	}
	return growths
}

func growthName(ability string) string { return ability + " (degrau seguinte)" }

// trainsAGrowth diz que a habilidade treinada já é da ficha hoje, e o que o treino deu foi o degrau dela.
func trainsAGrowth(dto CharacterDTO) bool {
	if dto.Training == nil {
		return false
	}
	ability, _ := book.PowerByID(dto.Training.Ability)
	return ability.GrantedAtLevel != nil && slices.ContainsFunc(dto.Classes, func(class ClassDTO) bool {
		return class.ClassName == ability.ClassName && class.Level >= int64(*ability.GrantedAtLevel)
	})
}

// isPickOfTheGrowth diz se a escolha `row` só cabe por causa do degrau treinado: as de hoje são as primeiras, até o limite
// do nível de hoje, e a que passa dele é do treino (o segundo terreno do Explorador 6, p50).
func isPickOfTheGrowth(dto CharacterDTO, row LevelChoiceDTO) bool {
	power, known := book.ClassPowers()[row.Ref]
	if row.Kind != LevelKindPick || !known || power.Choice == nil {
		return false
	}
	today := dto
	today.Training = nil
	limit, _ := levelChoiceLimit(today, power)
	before := 0
	for _, other := range dto.LevelChoices {
		if other.Kind == LevelKindPick && other.Ref == row.Ref && other.ID != row.ID && chosenBefore(other, row) {
			before++
		}
	}
	return before >= limit
}

// chosenBefore ordena duas escolhas pelo nível, com a que ainda não tem nível por último, e pela ordem em que se gravaram.
func chosenBefore(a, b LevelChoiceDTO) bool {
	if (a.Level == 0) != (b.Level == 0) {
		return b.Level == 0
	}
	if a.Level != b.Level {
		return a.Level < b.Level
	}
	return a.ID < b.ID
}
