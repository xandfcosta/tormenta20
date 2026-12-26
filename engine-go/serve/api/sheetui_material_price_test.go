package api

import (
	"strings"
	"testing"
)

// A folha do item escreve o preço do material PARA ELE (Tabela 3-9, p167): na armadura pesada o adamante sai por
// T$ 18000, e não pelos T$ 3000 da arma.
func TestTheImprovementDialogWritesTheMaterialPriceOfTheItem(t *testing.T) {
	f, id := fighterFixture(t)
	for _, c := range []struct{ item, name, want string }{
		{"espada-longa", "Espada longa", "Adamante · T$ 3000<"},
		{"armadura-completa", "Armadura completa", "Adamante · T$ 18000<"},
		{"escudo-pesado", "Escudo pesado", "Adamante · T$ 6000<"},
	} {
		dialog := improvementDialog(t, f, id, itemSemeia(t, f, id, c.item, c.name, ""))
		if !strings.Contains(dialog, c.want) {
			t.Errorf("a folha de %s não escreve %q", c.name, c.want)
		}
	}
}
