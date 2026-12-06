package book

import "t20engine/domain/catalog/transcript"

// racesFromTranscript são as raças do livro (p18-31) no que a tela lê delas, por id, direto em Go: o tamanho, o
// deslocamento, a visão, a regra de atributo, as ascendências e o resumo de cada habilidade. A penalidade e as
// variantes da regra de atributo são do motor, que as lê pelo leitor dele.
func racesFromTranscript() map[string]Race {
	out := make(map[string]Race, len(transcript.Races))
	for _, r := range transcript.Races {
		race := Race{
			ID:             r.ID,
			Name:           r.Name,
			Tier:           r.Tier,
			Size:           r.Size,
			Speed:          r.Displacement,
			Darkvision:     r.Darkvision,
			LowLightVision: r.LowLightVision,
			AttributeMod: RaceAttribute{
				Kind:    r.AttributeRule.Kind,
				Count:   r.AttributeRule.Count,
				Value:   r.AttributeRule.Value,
				Exclude: r.AttributeRule.Exclude,
			},
			Ancestries: cloneOrNil(r.Ancestries),
			BookPage:   r.BookPage,
		}
		if mods := r.AttributeRule.Mods; len(mods) > 0 {
			race.AttributeMod.Mods = make(map[string]int, len(mods))
			for _, e := range mods {
				race.AttributeMod.Mods[e.Key] = e.Value
			}
		}
		if r.Abilities != nil {
			race.Abilities = make([]RaceTrait, len(r.Abilities))
		}
		for i, a := range r.Abilities {
			race.Abilities[i] = RaceTrait{Name: a.Name, Summary: a.Summary}
		}
		out[r.ID] = race
	}
	return out
}
