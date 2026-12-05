package engine

import "t20engine/domain/catalog/transcript"

// raceAttributesFromBook é a tabela de atributo POR RAÇA do livro, pelo id da raça, na forma do motor: o
// modificador de atributo e o tamanho e o deslocamento do verbete.
func raceAttributesFromBook() map[string]RaceAttributeEntry {
	out := make(map[string]RaceAttributeEntry, len(transcript.Races))
	for _, race := range transcript.Races {
		rule := race.AttributeRule
		mod := AttributeMod{
			Kind:    rule.Kind,
			Mods:    orderedIntsFromBook(rule.Mods),
			Count:   rule.Count,
			Value:   rule.Value,
			Exclude: rule.Exclude,
		}
		if rule.Penalty != nil {
			penalty := *rule.Penalty
			mod.Penalty = &penalty
		}
		if rule.Variants != nil {
			mod.Variants = make(map[string]orderedInts, len(rule.Variants))
			for _, v := range rule.Variants {
				mod.Variants[v.Key] = orderedIntsFromBook(v.Value)
			}
		}
		out[race.ID] = RaceAttributeEntry{Name: race.Name, AttributeMod: mod, Size: race.Size, Speed: race.Displacement}
	}
	return out
}

// orderedIntsFromBook guarda os pares atributo→quantidade na ordem em que o livro os escreve.
func orderedIntsFromBook(m transcript.OrderedMap[int]) orderedInts {
	var out orderedInts
	for _, e := range m {
		out.pairs = append(out.pairs, attrDelta{attr: e.Key, amount: e.Value})
	}
	return out
}
