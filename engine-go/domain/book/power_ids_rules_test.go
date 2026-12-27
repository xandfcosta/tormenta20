package book

import (
	"testing"

	"t20engine/domain/catalog/transcript"
)

// O acervo da ficha junta os poderes de todos os catálogos pelo id, sem dizer de qual veio. Um id repetido faria um poder
// abrir a folha do outro, e a escolha de um valer para os dois.
func TestNoTwoPowersOfTheSheetShareAnID(t *testing.T) {
	catalogOf := map[string]string{}
	claim := func(id, catalog string) {
		if other, taken := catalogOf[id]; taken {
			t.Errorf("o id %q é de um poder em %q e de outro em %q: mude o id de um deles", id, other, catalog)
		}
		catalogOf[id] = catalog
	}
	for id := range ClassPowers() {
		claim(id, "classe")
	}
	for id := range GeneralPowers() {
		claim(id, "geral")
	}
	for _, power := range transcript.GrantedPowers {
		claim(power.ID, "concedido")
	}
	for _, origin := range Origins() {
		if origin.UniquePower.ID != "" {
			claim(origin.UniquePower.ID, "origem "+origin.Name)
		}
	}
	for key, race := range RaceTraitsByKey() {
		// O índice das raças tem cada uma duas vezes, pelo id e pelo nome.
		if key != race.ID {
			continue
		}
		for _, ability := range race.Abilities {
			claim(ability.ID, "raça "+race.Name)
		}
	}
}

func TestTheGrantedPowerHasOneIDInTheCatalogAndOnTheSheet(t *testing.T) {
	for _, granted := range transcript.GrantedPowers {
		if power, found := DivinePowerOf(granted.ID); !found || power.ID != granted.ID {
			t.Errorf("o poder concedido %q aparece no acervo como %q (achado: %v)", granted.ID, power.ID, found)
		}
	}
}
