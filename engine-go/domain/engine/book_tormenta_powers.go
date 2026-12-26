package engine

import "t20engine/domain/catalog/transcript"

// tormentaPower é o que o motor lê de um poder da Tormenta (p136-137): o nome que assina a parcela, a arma natural, que é
// carta de ataque, e os números que ele dá sempre.
type tormentaPower struct {
	Name          string
	NaturalWeapon *NaturalWeapon
	Modifiers     []Modifier
}

// tormentaPowersFromBook são os poderes da Tormenta do livro, por id.
func tormentaPowersFromBook() map[string]tormentaPower {
	powers := make(map[string]tormentaPower, len(transcript.TormentaPowers))
	for _, p := range transcript.TormentaPowers {
		powers[p.ID] = tormentaPower{Name: p.Name, NaturalWeapon: CopyOf(p.NaturalWeapon), Modifiers: ModifiersFromBook(p.Modifiers)}
	}
	return powers
}
