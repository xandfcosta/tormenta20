package engine

import "t20engine/domain/catalog/transcript"

// generalPowersFromBook são os poderes gerais do livro na forma do motor, que lê deles o que soma na ficha:
// os modificadores e o parceiro que o poder dá.
func generalPowersFromBook() []GeneralPower {
	out := make([]GeneralPower, len(transcript.GeneralPowers))
	for i, p := range transcript.GeneralPowers {
		out[i] = GeneralPower{
			ID:        p.ID,
			Uid:       p.UID,
			Name:      p.Name,
			Modifiers: ModifiersFromBook(p.Modifiers),
			Partner:   partnerGrantFromBook(p.Partner),
		}
	}
	return out
}
