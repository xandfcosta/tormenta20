package book

import "testing"

// O material tem um preço para cada tipo de item (Tabela 3-9, p167), e o travessão é "não se faz".
func TestTheMaterialPriceFollowsTheKindOfItem(t *testing.T) {
	for _, c := range []struct {
		material, item string
		want           int
	}{
		{"material-adamante", "espada-longa", 3000},
		{"material-adamante", "armadura-acolchoada", 6000},
		{"material-adamante", "armadura-completa", 18000},
		{"material-adamante", "escudo-pesado", 6000},
		{"material-gelo-eterno", "armadura-completa", 3000},
		{"material-mitral", "armadura-completa", 12000},
		{"material-madeira-tollon", "escudo-leve", 1500},
		{"material-madeira-tollon", "armadura-completa", 0},
	} {
		material, item := ItemByID(c.material), ItemByID(c.item)
		if material == nil || item == nil {
			t.Fatalf("o catálogo não tem %s ou %s", c.material, c.item)
		}
		got, sold := MaterialPrice(*material, *item)
		if got != c.want || sold != (c.want > 0) {
			t.Errorf("%s em %s custa T$ %d (vendido: %v); a Tabela 3-9 dá T$ %d", material.Name, item.Name, got, sold, c.want)
		}
	}
}
