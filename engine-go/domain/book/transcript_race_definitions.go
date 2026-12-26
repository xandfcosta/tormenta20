package book

import (
	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
)

// raceDefinitionsFromTranscript são as habilidades de cada raça (p18-31) na forma da tela, direto em Go: o tipo de
// criatura e, de cada habilidade, o texto, as variantes que se escolhem, os modificadores, a escolha, as
// proficiências, a arma natural pelo nome e a ascendência em que ela vale.
func raceDefinitionsFromTranscript() []RaceForScreen {
	out := make([]RaceForScreen, len(transcript.RaceDefinitions))
	for i, r := range transcript.RaceDefinitions {
		race := RaceForScreen{ID: r.ID, Name: r.Name, Type: r.Type}
		if r.Abilities != nil {
			race.Abilities = make([]RaceAbility, len(r.Abilities))
		}
		for j, a := range r.Abilities {
			ability := RaceAbility{
				ID:                a.ID,
				Name:              a.Name,
				Description:       a.Description,
				BookPage:          a.BookPage,
				Modifiers:         engine.ModifiersFromBook(a.Modifiers),
				Choice:            powerChoiceFromTranscript(a.Choice),
				GrantsProficiency: cloneOrNil(a.GrantsProficiency),
				Ancestry:          a.Ancestry,
				WordedEffects:     cloneOrNil(a.WordedEffects),
			}
			for _, v := range a.Variants {
				ability.Variants = append(ability.Variants, AbilityVariant{ID: v.ID, Name: v.Name})
			}
			if a.NaturalWeapon != nil {
				ability.NaturalWeapon = &namedNaturalWeapon{Name: a.NaturalWeapon.Name}
			}
			race.Abilities[j] = ability
		}
		out[i] = race
	}
	return out
}
