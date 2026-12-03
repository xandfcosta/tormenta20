package sheetui

import (
	"strings"
	"testing"

	"t20engine/domain/book"
)

// A escolha em PAR oferece um item por companheiro que o druida tem e tipo que ele ainda não é: "Guardião →
// Fortão" (decisão do dono). O companheiro que a ficha não tem não aparece.
func TestThePairedChoiceOffersEachOwnedCompanionWithEachNewType(t *testing.T) {
	improved := book.ClassPowers()["class.druida.companheiro-animal-aprimorado"]
	picks := map[string][]string{"class.druida.companheiro-animal": {"guardiao", "combatente"}}
	options := optionsOf(improved, picks, nil)
	// Os tipos do Aprimorado são sete, mais as oito espécies de montaria no lugar da "montaria" (p262): cada
	// companheiro tem quatorze tipos que ainda não é.
	if len(options) != 28 {
		t.Errorf("dois companheiros e quinze tipos deram %d opções; são quatorze tipos novos para cada um, 28", len(options))
	}
	found := false
	for _, o := range options {
		if o.Value == "guardiao:guardiao" || strings.HasPrefix(o.Value, "perseguidor") {
			t.Errorf("a opção %q oferece o tipo que ele já é, ou um companheiro que a ficha não tem", o.Value)
		}
		if o.Value == "guardiao:fortao" && o.Label == "Guardião → Fortão" {
			found = true
		}
	}
	if !found {
		t.Errorf("não há a opção guardiao:fortao escrita \"Guardião → Fortão\": %+v", options)
	}
	magical := book.ClassPowers()["class.druida.companheiro-animal-magico"]
	if got := optionsOf(magical, picks, nil); len(got) != 8 || got[0].Label != "Guardião → Adepto" {
		t.Errorf("o Mágico de dois companheiros oferece os quatro tipos mágicos a cada um, nomeados pelo livro: %+v", got)
	}
}
