package engine

import "t20engine/domain/catalog/transcript"

// originsFromBook são as origens do livro (p85-95) na forma do motor. O benefício da lista e o poder único
// são dois tipos no livro e um só no motor: do benefício o motor lê o poder que ele aponta e a perícia
// que ele treina; do poder único, os modificadores e o parceiro.
func originsFromBook() []OriginDefinition {
	out := make([]OriginDefinition, len(transcript.Origins))
	for i, origin := range transcript.Origins {
		// O Amnésico tem a lista VAZIA, e não ausente: é o mestre quem escolhe (p86).
		var benefits []OriginBenefit
		if origin.Benefits != nil {
			benefits = make([]OriginBenefit, 0, len(origin.Benefits))
		}
		for _, b := range origin.Benefits {
			benefits = append(benefits, OriginBenefit{
				ID:        b.ID,
				Name:      b.Name,
				PowerUid:  b.PowerUID,
				PowerPick: b.PowerPick,
				Expertise: b.Expertise,
			})
		}
		unique := origin.UniquePower
		out[i] = OriginDefinition{
			ID:       origin.ID,
			Name:     origin.Name,
			Benefits: benefits,
			UniquePower: OriginBenefit{
				ID:        unique.ID,
				Name:      unique.Name,
				Modifiers: ModifiersFromBook(unique.Modifiers),
				Partner:   partnerGrantFromBook(unique.Partner),
			},
		}
	}
	return out
}
