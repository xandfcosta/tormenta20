package engine

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// grantedPowersFromBook são os poderes concedidos do livro na forma do motor, que lê deles só o que soma na ficha.
func grantedPowersFromBook() []GrantedPower {
	out := make([]GrantedPower, len(transcript.GrantedPowers))
	for i, p := range transcript.GrantedPowers {
		out[i] = GrantedPower{
			ID:            p.ID,
			Name:          p.Name,
			Gods:          slices.Clone(p.Gods),
			Modifiers:     ModifiersFromBook(p.Modifiers),
			NaturalWeapon: CopyOf(p.NaturalWeapon),
			Partner:       partnerGrantFromBook(p.Partner),
		}
	}
	return out
}
