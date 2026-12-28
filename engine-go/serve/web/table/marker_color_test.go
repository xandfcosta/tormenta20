package table

import (
	"testing"

	"t20engine/domain/board"
)

// O FALLBACK da cor de marcador fica NA CENA, e a varredura da folha foi para
// o `convention/` (ALE-278): esta é a regra de uma função, aquela é a
// convenção do repositório inteiro — e foi a que quebrou ao mudar de casa,
// porque lia um caminho relativo ao `api`.

// TestAnUnknownMarkerColorFallsBackToTheDefault — o caminho do dado torto.
//
// A cor vem do banco, logo é dado de CLIENTE: ela entra num `style`, e string
// livre daqui seria injeção de CSS no estado da mesa. O prefixo é escrito à mão
// porque é o da folha (o `convention` confere cada cor lá): uma variável que não
// existe deixa todo marcador sem cor, sem erro nenhum.
func TestAnUnknownMarkerColorFallsBackToTheDefault(t *testing.T) {
	standard := "var(--marcador-" + board.DefaultMarkerColor() + ")"

	for _, crooked := range []string{"gold", "red", "'; background: url(x)", ""} {
		if got := markerColor(crooked); got != standard {
			t.Errorf("a cor %q devolveu %q em vez do padrão %q", crooked, got, standard)
		}
	}
	for _, c := range board.MarkerColors {
		if got, want := markerColor(c.ID), "var(--marcador-"+c.ID+")"; got != want {
			t.Errorf("a cor %q devolveu %q, queria %q", c.ID, got, want)
		}
	}
}
