package sheet

import (
	"slices"
	"strings"

	"t20engine/domain/book"
)

// O TREINAMENTO NA FICHA (p277): o que o personagem já recebeu do próximo nível, e onde isso muda as contas que olham o
// nível. O poder treinado ocupa a vaga do próximo nível, e a escolha dele é uma linha por nível como as outras, já no
// nível seguinte ao da ficha: ao subir, ela está no lugar.

// nextLevelOf é o próximo nível do personagem.
func nextLevelOf(dto CharacterDTO) int64 { return classLevelSum(dto) + 1 }

// trainedPower é o poder escolhido na vaga do próximo nível, vazio quando não há treino ou quando o que se treinou é a
// habilidade que o nível dá sozinho.
func trainedPower(dto CharacterDTO) string {
	if dto.Training == nil {
		return ""
	}
	if power, _ := book.PowerByID(dto.Training.Ability); power.GrantedAtLevel != nil {
		return ""
	}
	return dto.Training.Ability
}

// isTrainedRow diz se a linha é do treino: a do poder treinado, no próximo nível, ou a escolha que a habilidade treinada
// deixou fazer (o terreno do Explorador, p50).
func isTrainedRow(dto CharacterDTO, row LevelChoiceDTO) bool {
	if dto.Training == nil || dto.Training.Ability == "" || row.Ref != dto.Training.Ability {
		return false
	}
	if trainsAGrowth(dto) {
		return isPickOfTheGrowth(dto, row)
	}
	return trainedPower(dto) == "" || row.Level == nextLevelOf(dto)
}

// trainedRows são as escolhas que saem com o treino.
func trainedRows(dto CharacterDTO) []LevelChoiceDTO {
	rows := []LevelChoiceDTO{}
	for _, row := range dto.LevelChoices {
		if isTrainedRow(dto, row) {
			rows = append(rows, row)
		}
	}
	// A linha do poder que se repete é uma só: a escolha que não é do treino ainda precisa dela.
	return slices.DeleteFunc(rows, func(row LevelChoiceDTO) bool {
		return row.Kind == LevelKindPower && slices.ContainsFunc(dto.LevelChoices, func(other LevelChoiceDTO) bool {
			return other.Kind == LevelKindPick && other.Ref == row.Ref && !isTrainedRow(dto, other)
		})
	})
}

// SlotsOfClass são as vagas de poder que a classe `class` da ficha dá, com a do próximo nível quando o poder dela já foi
// treinado.
func SlotsOfClass(dto CharacterDTO, class ClassDTO) int {
	slots := PowerSlots(class.Level)
	if trainedPower(dto) != "" && dto.Training.ClassName == class.ClassName {
		slots++
	}
	return slots
}

// PathsOfClass são os caminhos que a classe `class` da ficha já abre, com os da habilidade treinada.
func PathsOfClass(dto CharacterDTO, class ClassDTO) []ChoiceOption {
	opening := classPaths[class.ClassName].Ability
	return LevelPaths(class.ClassName, int64(dto.Training.ClassLevelOf(opening, int(class.Level))))
}

// classesToCast são as classes com o nível que decide o círculo: quem treinou as magias do próximo nível já as alcança.
func classesToCast(dto CharacterDTO) []ClassDTO {
	if dto.Training == nil || !strings.Contains(dto.Training.Ability, ".magias-") {
		return dto.Classes
	}
	classes := slices.Clone(dto.Classes)
	for i := range classes {
		if classes[i].ClassName == dto.Training.ClassName {
			classes[i].Level++
		}
	}
	return classes
}
