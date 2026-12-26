package sheet

import (
	"testing"

	"t20engine/domain/book"
)

// "Armas, armaduras, escudos e esotéricos podem ser feitos ou banhados de um material especial" (p166). O vestuário comum
// não, e a melhoria de vestuário segue servindo ao esotérico.
func TestTheEsotericTakesSpecialMaterial(t *testing.T) {
	for _, c := range []struct {
		overlay, item string
		fits          bool
	}{
		{"material-mitral", "cajado-arcano", true},
		{"material-madeira-tollon", "varinha-arcana", true},
		{"material-mitral", "simbolo-sagrado", false},
		{"material-madeira-tollon", "armadura-completa", false},
		{"melhoria-harmonizado-esoterico", "cajado-arcano", true},
	} {
		overlay, item := book.ItemByID(c.overlay), book.ItemByID(c.item)
		if overlay == nil || item == nil {
			t.Fatalf("o catálogo não tem %s ou %s", c.overlay, c.item)
		}
		if got := OverlayFits(*overlay, *item); got != c.fits {
			t.Errorf("%s em %s: cabe = %v; o livro diz %v", overlay.Name, item.Name, got, c.fits)
		}
	}
}
