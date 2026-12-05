package engine

import "t20engine/domain/catalog/transcript"

// raceDefinitionsFromBook são as raças do livro com as habilidades delas, na forma do motor: os bônus de
// atributo e o que cada habilidade soma na ficha. Da escolha de uma habilidade o motor lê só a troca por
// poder da Tormenta (`swapFor`).
func raceDefinitionsFromBook() []RaceDefinition {
	out := make([]RaceDefinition, len(transcript.RaceDefinitions))
	for i, race := range transcript.RaceDefinitions {
		out[i] = RaceDefinition{
			ID:               race.ID,
			Name:             race.Name,
			AttributeBonuses: attributeBonusesFromBook(race.AttributeBonuses),
			Abilities:        raceAbilitiesFromBook(race.Abilities),
		}
	}
	return out
}

// attributeBonusesFromBook troca a lista ordenada do livro pelo mapa que o motor consulta por atributo.
func attributeBonusesFromBook(bonuses transcript.OrderedMap[int]) map[string]int {
	if bonuses == nil {
		return nil
	}
	out := make(map[string]int, len(bonuses))
	for _, e := range bonuses {
		out[e.Key] = e.Value
	}
	return out
}

func raceAbilitiesFromBook(abilities []transcript.RaceAbility) []RaceAbility {
	if abilities == nil {
		return nil
	}
	out := make([]RaceAbility, len(abilities))
	for i, a := range abilities {
		out[i] = RaceAbility{
			ID:             a.ID,
			Name:           a.Name,
			Modifiers:      modifiersFromBook(a.Modifiers),
			Ancestry:       a.Ancestry,
			ProficientWith: proficiencyReachesFromBook(a.ProficientWith),
		}
		for _, v := range a.Variants {
			out[i].Variants = append(out[i].Variants, RaceAbilityVariant{ID: v.ID, Modifiers: modifiersFromBook(v.Modifiers)})
		}
		if a.Choice != nil {
			out[i].Choice = &RaceAbilityChoice{SwapFor: a.Choice.SwapFor}
		}
		if a.NaturalWeapon != nil {
			weapon := *a.NaturalWeapon
			out[i].NaturalWeapon = &weapon
		}
	}
	return out
}

// proficiencyReachesFromBook copia as proficiências que a habilidade concede, com a lista de armas de
// cada uma, para o motor nunca escrever no livro compilado.
func proficiencyReachesFromBook(reaches []transcript.ProficiencyReach) []ProficiencyReach {
	if len(reaches) == 0 {
		return nil
	}
	out := make([]ProficiencyReach, len(reaches))
	for i, reach := range reaches {
		out[i] = reach
		out[i].Weapons = bookStrings(reach.Weapons)
	}
	return out
}
