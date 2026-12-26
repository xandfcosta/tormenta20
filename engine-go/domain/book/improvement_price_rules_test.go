package book

import "testing"

// O preço das melhorias é pelo NÚMERO delas no item, e não por melhoria (Tabela 3-7, p164).
func TestTheImprovementPriceGrowsWithTheCount(t *testing.T) {
	for count, want := range map[int]int{0: 0, 1: 300, 2: 3000, 3: 9000, 4: 18000, 5: 18000} {
		if got := ImprovementsPrice(count); got != want {
			t.Errorf("%d melhoria(s) custam T$ %d; a Tabela 3-7 dá T$ %d", count, got, want)
		}
	}
}

// "Apenas armas de madeira — arcos, bordões, clavas, lanças, piques e tacapes —, escudos leves e esotéricos" (p167). O item
// específico segue a base dele: o Cajado da vida é um bordão.
func TestTheTollonWoodIsOnlyForWoodenItems(t *testing.T) {
	tollon := *ItemByID("material-madeira-tollon")
	for id, want := range map[string]bool{
		"arco-longo": true, "bordao": true, "clava": true, "lanca": true, "lanca-montada": true, "pique": true, "tacape": true,
		"escudo-leve": true, "cajado-arcano": true, "cajado-da-vida": true,
		"espada-longa": false, "besta-leve": false, "escudo-pesado": false, "armadura-completa": false,
	} {
		item := ItemByID(id)
		if item == nil {
			t.Fatalf("o catálogo não tem %s", id)
		}
		if got := FitsOverlayFamily(*item, tollon) && ImprovementFitsItem(tollon, *item); got != want {
			t.Errorf("%s de madeira tollon: cabe = %v; o livro diz %v", item.Name, got, want)
		}
	}
}

// O id que o verbete cita tem de existir: errado, o pré-requisito nunca se cumpre e a peça some da lista, sem erro nenhum.
func TestEveryItemRestrictionNamesAnItemOfTheBook(t *testing.T) {
	measured := 0
	for _, overlay := range Catalogs().Items {
		var cited []string
		if overlay.Requires != "" {
			cited = append(cited, overlay.Requires)
		}
		if only := overlay.FitsOnly; only != nil {
			cited = append(append(cited, only.Items...), only.Except...)
		}
		for _, id := range cited {
			measured++
			if ItemByID(id) == nil {
				t.Errorf("%s cita %q, que não é item do catálogo", overlay.Name, id)
			}
		}
	}
	if measured == 0 {
		t.Fatal("nenhum verbete com restrição: o teste não mediu nada")
	}
}
