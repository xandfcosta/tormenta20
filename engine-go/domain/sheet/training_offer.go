package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// TrainingOffer é o que um treino pode dar: os benefícios do próximo nível, se ele for da classe ClassName.
type TrainingOffer struct {
	Level      int64
	ClassName  string
	ClassLevel int64
	// Difficulty é a CD dos três testes: 10 + metade do nível de hoje.
	Difficulty int64
	HitPoints  engine.VitalLevelLine
	ManaPoints engine.VitalLevelLine
	// Abilities são as habilidades que o nível dá sozinho, com as que crescem nele, e GivesPower diz que ele dá uma vaga de poder.
	Abilities  []OwnedPower
	GivesPower bool
	// GivesExpertises diz que o nível é par, e soma +1 em todas as perícias.
	GivesExpertises bool
}

// TrainingOfferOf é o que a ficha pode treinar em `class`, e a recusa quando não há próximo nível nela.
//
//	offer, err := sheet.TrainingOfferOf(dto, "Guerreiro") // {Level: 6, Difficulty: 12, Abilities: [Ataque Extra], …}
func TrainingOfferOf(dto CharacterDTO, class string) (TrainingOffer, error) {
	at := slices.IndexFunc(dto.Classes, func(c ClassDTO) bool { return c.ClassName == class })
	if at < 0 {
		return TrainingOffer{}, fmt.Errorf("%s não é uma classe deste personagem", class)
	}
	next := nextLevelOf(dto)
	if next > maxCharacterLevel {
		return TrainingOffer{}, fmt.Errorf("o personagem está no %dº nível, que é o último: não há próximo nível para treinar", maxCharacterLevel)
	}
	if dto.Training != nil && dto.Training.ClassName != class {
		return TrainingOffer{}, fmt.Errorf("o treino para o nível %d é de %s, e não de %s", next, dto.Training.ClassName, class)
	}
	offer := TrainingOffer{
		Level: next, ClassName: class, ClassLevel: dto.Classes[at].Level + 1, Difficulty: 10 + (next-1)/2,
		GivesPower: PowerSlots(dto.Classes[at].Level+1) > PowerSlots(dto.Classes[at].Level), GivesExpertises: next%2 == 0,
	}
	today := dto
	today.Training = nil
	character, err := EngineCharacterFrom(today)
	if err != nil {
		return TrainingOffer{}, fmt.Errorf("montar o personagem do motor (%d): %w", dto.ID, err)
	}
	offer.HitPoints, offer.ManaPoints = dto.Ruleset.NextLevelVitals(dto.Ruleset.VitalContextFor(character), class)
	held := automaticClassPowersOf(today)
	for _, power := range automaticClassPowersOf(atNextLevel(today, class)) {
		if !slices.ContainsFunc(held, func(owned OwnedPower) bool { return owned.ID == power.ID }) {
			offer.Abilities = append(offer.Abilities, power)
		}
	}
	offer.Abilities = append(offer.Abilities, growthsAtNextLevel(held, offer.Abilities, class, offer.ClassLevel)...)
	return offer, nil
}

// atNextLevel é a ficha como ficaria um nível acima em `class`, sem escolher nada: é ela que a conferência do poder
// treinado olha.
func atNextLevel(dto CharacterDTO, class string) CharacterDTO {
	next := nextLevelOf(dto)
	raised := WithLevelChoices(dto, append(slices.Clone(dto.LevelChoices),
		LevelChoiceDTO{Level: next, Kind: LevelKindClass, Ref: class}))
	raised.Training, raised.Level = nil, next
	raised.Classes = slices.Clone(dto.Classes)
	for i := range raised.Classes {
		if raised.Classes[i].ClassName == class {
			raised.Classes[i].Level++
		}
	}
	return raised
}

// TrainedBenefit é um benefício já recebido, como a tela o mostra.
type TrainedBenefit struct {
	Benefit string
	Name    string
	Detail  string
}

// TrainedBenefitsOf são os benefícios que o personagem já treinou, na ordem do livro.
func TrainedBenefitsOf(dto CharacterDTO) []TrainedBenefit {
	if dto.Training == nil {
		return nil
	}
	offer, err := TrainingOfferOf(dto, dto.Training.ClassName)
	if err != nil {
		return nil
	}
	trained := []TrainedBenefit{}
	if dto.Training.HitPoints {
		trained = append(trained, TrainedBenefit{Benefit: TrainedHitPoints, Name: fmt.Sprintf("%d PV", offer.HitPoints.Total)})
	}
	if dto.Training.ManaPoints {
		trained = append(trained, TrainedBenefit{Benefit: TrainedManaPoints, Name: fmt.Sprintf("%d PM", offer.ManaPoints.Total)})
	}
	if dto.Training.Ability != "" {
		name, detail := powerShownAs(dto.Training.Ability)
		if trainsAGrowth(dto) {
			name = growthName(name)
		}
		for _, row := range trainedRows(dto) {
			if row.Kind == LevelKindPick {
				detail = pickShownAs(row.Ref, row.Pick)
			}
		}
		trained = append(trained, TrainedBenefit{Benefit: TrainedAbility, Name: name, Detail: detail})
	}
	if dto.Training.Expertises {
		trained = append(trained, TrainedBenefit{Benefit: TrainedExpertises, Name: "+1 em todas as perícias"})
	}
	return trained
}

// trainedPowerRows são as linhas do poder `power` na vaga do próximo nível de `class`, e a recusa do que o livro não
// deixa. Quem confere é a mesma conferência das escolhas, sobre a ficha um nível acima.
func trainedPowerRows(dto CharacterDTO, class, power, option string) ([]LevelChoiceDTO, error) {
	chosen, found := book.PowerByID(power)
	if !found {
		return nil, fmt.Errorf("o poder %q não existe no livro", power)
	}
	if chosen.ClassName != "" && chosen.ClassName != class {
		return nil, fmt.Errorf("%s é de %s, e a vaga do próximo nível é de %s", chosen.Name, chosen.ClassName, class)
	}
	if chosen.Choice != nil && option == "" {
		return nil, fmt.Errorf("%s pede uma escolha: diga qual junto do poder", chosen.Name)
	}
	repeats := chosen.Choice != nil && chosen.Choice.Repeatable
	held := slices.Contains(UnmarshalStrings(dto.ClassPowers), power)
	if held && !repeats {
		return nil, fmt.Errorf("%s já foi escolhido: o treino pede um poder que a ficha ainda não tem", chosen.Name)
	}
	if err := refuseOwnedOption(dto, power, option, LevelChoiceDTO{}); err != nil {
		return nil, err
	}
	rows := []LevelChoiceDTO{}
	if option != "" {
		rows = append(rows, LevelChoiceDTO{Level: nextLevelOf(dto), Kind: LevelKindPick, Ref: power, Pick: option})
	}
	picked := slices.Clone(rows)
	if !held {
		rows = append(rows, LevelChoiceDTO{Level: nextLevelOf(dto), Kind: LevelKindPower, Ref: power})
	}
	raised := atNextLevel(dto, class)
	hypothesis := WithLevelChoices(raised, append(raised.LevelChoices, rows...))
	hypothesis.Expertises = withTrainingOf(hypothesis.Expertises, LevelSwap{Added: picked})
	if err := refuseSameTier(hypothesis.LevelChoices, picked); err != nil {
		return nil, err
	}
	return rows, WithChoicesValid(hypothesis)
}
