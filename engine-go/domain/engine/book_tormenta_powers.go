package engine

import "t20engine/domain/catalog/transcript"

// tormentaPowersFromBook são os poderes da Tormenta do livro como o motor os pergunta: quais ids são da Tormenta,
// e a arma natural dos que dão uma (p137), que é carta de ataque. Dos outros campos o motor não lê nada.
func tormentaPowersFromBook() (ids map[string]bool, naturalWeapons map[string]NaturalWeapon) {
	ids = make(map[string]bool, len(transcript.TormentaPowers))
	naturalWeapons = map[string]NaturalWeapon{}
	for _, p := range transcript.TormentaPowers {
		ids[p.ID] = true
		if p.NaturalWeapon != nil {
			naturalWeapons[p.ID] = *p.NaturalWeapon
		}
	}
	return ids, naturalWeapons
}
