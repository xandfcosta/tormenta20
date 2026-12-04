package book

import (
	"encoding/json"
	"slices"
	"testing"

	"t20engine/domain/catalog"
)

// A LISTA DE PODERES DO DEUS É DERIVADA DOS VERBETES DOS PODERES. O verbete do poder concedido diz que deuses o
// concedem; uma segunda lista, no verbete do deus, diria o mesmo fato de novo, e as duas poderiam discordar. A
// carta do deus mostra os poderes na ordem alfabética, que é a do verbete do deus no livro (p132-136).
func TestEveryGodCardListsThePowersFromTheirEntries(t *testing.T) {
	raw, ok := catalog.Resource("gods")
	if !ok {
		t.Fatal("catálogo de deuses ausente")
	}
	var written []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &written); err != nil {
		t.Fatalf("deuses: %v", err)
	}
	for _, god := range written {
		if _, again := god["poderesConcedidos"]; again {
			t.Errorf("o deus %s escreve a própria lista de poderes: ela sai dos verbetes de `granted-powers`, "+
				"que dizem os deuses de cada poder", god["id"])
		}
	}

	byID := map[string]God{}
	for _, god := range CatalogGods() {
		byID[god.ID] = god
	}
	// O exemplo, conferido no verbete de Khalmyr (p99).
	want := []string{"Coragem Total", "Dom da Verdade", "Espada Justiceira", "Reparar Injustiça"}
	if got := byID["khalmyr"].GrantedPowers; !slices.Equal(got, want) {
		t.Errorf("Khalmyr concede %v; o livro diz %v", got, want)
	}
	// Em Valkaria (p105), como em Megalokk e Thwor, a ordem em que os poderes aparecem na lista deles não é a do
	// verbete do deus — e o verbete começa por Almejar o Impossível.
	if got := byID["valkaria"].GrantedPowers; len(got) != 4 || got[0] != "Almejar o Impossível" {
		t.Errorf("Valkaria concede %v; o livro começa por Almejar o Impossível", got)
	}
	if got := byID[DevotionTauron].GrantedPowers; len(got) != 0 {
		t.Errorf("Tauron, morto, concede %v; ele não concede nada (p25)", got)
	}
	// O CONTROLE: os vinte deuses do livro, quatro poderes cada (p127).
	granting := 0
	for _, god := range byID {
		if god.Dead {
			continue
		}
		granting++
		if len(god.GrantedPowers) != 4 {
			t.Errorf("%s concede %d poderes; cada deus do livro concede quatro", god.Name, len(god.GrantedPowers))
		}
	}
	if granting != 20 {
		t.Errorf("%d deuses vivos no catálogo; o livro tem 20", granting)
	}
}
