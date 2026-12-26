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

// O cajado se faz de mitral (p166), pelo preço de esotérico, e a folha diz o que o mitral faz nele.
func TestTheStaffIsMadeOfMitralAndTheSheetSaysWhatItDoes(t *testing.T) {
	f, id := fighterFixture(t)
	staff := itemSemeia(t, f, id, "cajado-arcano", "Cajado arcano", "")
	if dialog := improvementDialog(t, f, id, staff); !strings.Contains(dialog, "Mitral · T$ 3000<") {
		t.Error("a folha do cajado não oferece o mitral por T$ 3000")
	}
	if refusal := improvements(t, f, id, staff, `{"item_improvements":[],"item_material":"material-mitral"}`); refusal != "" {
		t.Fatalf("o cajado de mitral foi recusado: %q", refusal)
	}
	if page := bagPage(t, f, f.player, id); !strings.Contains(page, "ao lançar magia, +2 PM para +2 na CD dela") {
		t.Error("a folha do cajado de mitral não diz o que ele faz")
	}
}
