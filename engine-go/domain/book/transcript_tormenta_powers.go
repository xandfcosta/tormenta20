package book

import "t20engine/domain/catalog/transcript"

// tormentaPowersFromTranscript são os poderes da Tormenta (p136-137) na forma da tela, por id, lidos direto em Go.
// A tela só lê da arma natural o nome; quem a conta é o motor. O `Kind` "tormenta" quem põe é o `PowerCatalogs`,
// que junta estes aos poderes gerais.
func tormentaPowersFromTranscript() map[string]GeneralPower {
	out := make(map[string]GeneralPower, len(transcript.TormentaPowers))
	for _, p := range transcript.TormentaPowers {
		power := GeneralPower{
			ID: p.ID, Name: p.Name, Description: p.Description, BookPage: p.BookPage, WordedEffects: cloneOrNil(p.WordedEffects),
			RequiresPower: p.RequiresPower, RequiresOtherPowers: p.RequiresOtherPowers,
		}
		if p.NaturalWeapon != nil {
			power.NaturalWeapon = &namedNaturalWeapon{Name: p.NaturalWeapon.Name}
		}
		out[p.ID] = power
	}
	return out
}
