package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
)

// OS GESTOS DE ESCOLHA DA RAÇA E DA DEVOÇÃO: a habilidade que pede escolha, a variante, a distribuição de atributos,
// a ascendência, o deus e os poderes concedidos dele.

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
		dto.RaceAbilityChoices = variantSwapped(*dto, chosen)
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

// PickDevotion faz a ficha devota de `god`, ou de ninguém com o vazio. Os poderes concedidos que o deus novo não
// concede saem junto.
func (d *Decision) PickDevotion(god string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		dto.God = &god
		ofTheGod := GrantedPowerIDs(*dto, god)
		dto.GodPowers = slices.DeleteFunc(slices.Clone(dto.GodPowers), func(power string) bool {
			return !slices.Contains(ofTheGod, power)
		})
		return nil
	})
	return err
}

// PickGrantedPower marca ou desmarca o poder concedido `power`. O marcado sai, seja de que deus for; o novo tem de
// ser do deus da ficha. Ele cabe nos que a devoção dá (`GrantedPowerLimit`) ou, além deles, numa vaga de poder
// livre da classe, porque o concedido é um poder geral (p124). Sem vaga, na devoção que dá um só e com ele
// marcado, o novo troca o outro, como numa escolha de um; no resto, tirar é um gesto, para ninguém perder um
// poder sem pedir.
func (d *Decision) PickGrantedPower(power string) error {
	_, err := d.changeChoices(func(dto *CharacterDTO) error {
		held, err := grantedPowersAfterPick(*dto, power)
		if err != nil {
			return err
		}
		dto.GodPowers = held
		return nil
	})
	return err
}

// grantedPowersAfterPick são os poderes concedidos depois de tocar `power`, pela regra do `PickGrantedPower`.
func grantedPowersAfterPick(dto CharacterDTO, power string) ([]string, error) {
	held := slices.Clone(dto.GodPowers)
	if slices.Contains(held, power) {
		return slices.DeleteFunc(held, func(name string) bool { return name == power }), nil
	}
	if dto.God == nil || *dto.God == "" {
		return nil, fmt.Errorf("sem deus, não há poder concedido para escolher: %s", book.GrantedPowerName(power))
	}
	god := *dto.God
	offered := GrantedPowerIDs(dto, god)
	if !slices.Contains(offered, power) {
		return nil, fmt.Errorf("%s não é um poder que %s concede", book.GrantedPowerName(power), book.DevotionName(god))
	}
	limit := GrantedPowerLimit(dto, god)
	ofTheGod := slices.DeleteFunc(slices.Clone(held), func(name string) bool { return !slices.Contains(offered, name) })
	switch {
	case len(ofTheGod) < limit:
	case FreePowerSlots(dto) > 0:
	case limit == 1 && len(ofTheGod) == 1:
		held = slices.DeleteFunc(held, func(name string) bool { return slices.Contains(offered, name) })
	default:
		given := "1 poder concedido"
		if limit != 1 {
			given = fmt.Sprintf("%d poderes concedidos", limit)
		}
		return nil, fmt.Errorf("a devoção a %s dá %s, e um a mais ocupa uma vaga de poder da classe (p124), mas não há vaga livre: tire um antes de escolher %s",
			book.DevotionName(god), given, book.GrantedPowerName(power))
	}
	return append(held, power), nil
}

// variantSwapped troca a variante escolhida dentro da MESMA habilidade: as outras opções dela saem, e as de outras
// habilidades ficam.
func variantSwapped(dto CharacterDTO, chosen string) string {
	siblings := variantSiblings(dto, chosen)
	after := []string{chosen}
	for _, current := range UnmarshalStrings(dto.RaceAbilityChoices) {
		if !siblings[current] {
			after = append(after, current)
		}
	}
	return MarshalStrings(&after)
}

// variantSiblings são todas as opções da habilidade de raça a que a variante escolhida pertence — inclusive ela.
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
	return map[string]bool{}
}
