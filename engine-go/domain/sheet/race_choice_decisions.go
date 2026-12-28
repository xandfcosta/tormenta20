package sheet

import (
	"fmt"

	"t20engine/domain/book"
)

// OS GESTOS DE ESCOLHA DA RAÇA: a habilidade que pede escolha, a variante, a distribuição de atributos e a
// ascendência.

// PickRaceAbility liga ou desliga a escolha `option` da habilidade de raça `ability`. A Memória Póstuma e o
// Versátil TREINAM a perícia escolhida (p29, p19): a conferência vê a ficha já treinada, e o treino entra depois da
// escolha.
func (d *Decision) PickRaceAbility(ability, option string) error {
	toTrain := ""
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		if toTrain = TrainsOnPick(*dto, ability, option); toTrain != "" {
			dto.Expertises = trainedCopy(dto.Expertises, toTrain)
		}
		return WithRaceAbilityPick(dto, ability, option)
	})
	if err != nil || toTrain == "" {
		return err
	}
	return d.ToggleExpertiseTraining(toTrain)
}

// PickRaceVariant escolhe a variante `chosen` de uma habilidade de raça, no lugar da outra da MESMA habilidade.
func (d *Decision) PickRaceVariant(chosen string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		siblings := variantSiblings(*dto, chosen)
		if siblings == nil {
			return fmt.Errorf("a variante %q não é de nenhuma habilidade das raças desta ficha", chosen)
		}
		dto.RaceAbilityChoices = variantSwapped(*dto, chosen, siblings)
		return nil
	})
	return err
}

// DistributeRaceAttributes grava a distribuição `picks` de atributos da raça primária, que tem de fechar para cada
// raça da ficha.
//
// Quem recusa a combinação inválida NÃO é o `WithChoicesValid`: a distribuição tem regra PRÓPRIA (distintas,
// contagem exata, atributo proibido), e quem a conhece é o `RaceAttributeChoiceIsComplete` do catálogo.
func (d *Decision) DistributeRaceAttributes(picks []string) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	blob, err := WithFloatingPicks(dto.RaceAttributeChoices, picks)
	if err != nil {
		return err
	}
	if dto.Ruleset != nil && dto.Ruleset.Book() != nil {
		for _, race := range dto.Races {
			if !dto.Ruleset.Book().RaceAttributeChoiceIsComplete(race.Race, blob) {
				return fmt.Errorf("a distribuição não fecha para %s: ela pede atributos distintos", book.RaceLabel(race.Race))
			}
		}
	}
	return d.writeRaceAttributeChoice(dto, blob)
}

// PickAncestry escolhe a ascendência `ancestry` da raça, que mora no mesmo blob da distribuição de atributos.
func (d *Decision) PickAncestry(ancestry string) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	blob, err := WithAncestry(dto.RaceAttributeChoices, ancestry)
	if err != nil {
		return err
	}
	return d.writeRaceAttributeChoice(dto, blob)
}

// writeRaceAttributeChoice escreve o blob da distribuição de atributos. Ela é a única escolha que não passa pela
// conferência das escolhas (`changeChoices`): o que ela pode desfazer é a perícia escolhida que o atributo pagava.
func (d *Decision) writeRaceAttributeChoice(dto CharacterDTO, blob string) error {
	if err := KeepsChosenExpertises(dto, func(changed *CharacterDTO) { changed.RaceAttributeChoices = blob }); err != nil {
		return err
	}
	return d.WriteChoices(ChoiceWrite{RaceAttributeChoices: &blob})
}

// variantSwapped troca a variante escolhida dentro da MESMA habilidade: as outras opções dela saem, e as de outras
// habilidades ficam.
func variantSwapped(dto CharacterDTO, chosen string, siblings map[string]bool) string {
	after := []string{chosen}
	for _, current := range UnmarshalStrings(dto.RaceAbilityChoices) {
		if !siblings[current] {
			after = append(after, current)
		}
	}
	return MarshalStrings(&after)
}

// variantSiblings são todas as opções da habilidade de raça a que a variante escolhida pertence — inclusive ela —, e nil quando
// nenhuma raça da ficha a oferece.
func variantSiblings(dto CharacterDTO, chosen string) map[string]bool {
	for _, r := range dto.Races {
		race, found := book.RaceTraitsByKey()[r.Race]
		if !found {
			continue
		}
		for _, ability := range race.Abilities {
			ofAbility := map[string]bool{}
			for _, variant := range ability.Variants {
				ofAbility[variant.ID] = true
			}
			if ofAbility[chosen] {
				return ofAbility
			}
		}
	}
	return nil
}
