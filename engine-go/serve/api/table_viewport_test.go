package api

import (
	"net/http"
	"regexp"
	"testing"
)

func TestNoLayerReadsThePointWithoutAddingTheViewport(t *testing.T) {
	f := newSceneFixture(t)
	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Taverna do Javali","new_ground":"tavern"}`); rec.Code != http.StatusOK {
		t.Fatalf("abrir o tabuleiro deu %d", rec.Code)
	}
	screen := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()

	// Só quem vira CASA (`floor`) ou CANTO (`round`) soma a janela: arrastar a vista e ancorar o zoom medem o ponto cru de
	// propósito.
	squares := regexp.MustCompile(`Math\.(?:floor|round)\(\(?window\.cena\.floorAt\(evt\)\.([xy])( \+ \$viewport_([xy]))?`).
		FindAllStringSubmatch(screen, -1)
	// O CONTROLE: sem ele, "não achei nenhuma leitura crua" é indistinguível de "não achei leitura nenhuma".
	if len(squares) < 8 {
		t.Fatalf("a cena só tem %d pontos virando casa: o canal não está aberto, e a ausência abaixo não é evidência", len(squares))
	}
	for _, read := range squares {
		if read[1] != read[3] {
			t.Errorf("uma camada faz %q sem somar a janela do mesmo eixo: com a vista arrastada ela clica no quadrado errado", read[0])
		}
	}
}
