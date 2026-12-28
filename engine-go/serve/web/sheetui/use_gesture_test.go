package sheetui

import (
	"strings"
	"testing"

	"t20engine/domain/book"
)

// O Usar de um instantâneo sai de UMA cadeia (`useGesture`): degraus, aliado e custo em PV são jeitos de pagar o mesmo
// Usar, e o primeiro ramo que casa exclui os outros. Um poder com dois jeitos que nenhum gesto funde perderia um deles
// da tela em silêncio — o custo em PV sem o diálogo, o aliado sem o corte.
func TestEveryInstantWithTwoWaysToUseIsMerged(t *testing.T) {
	// Os pares que um gesto já FUNDE. Degraus e aliado: o diálogo de degraus leva os preços com o corte do aliado
	// (`useDegrees.AllyPrices`), e é assim que a Cura pelas Mãos (p82) chega à Caridade (p83).
	merged := map[string]bool{"degraus+aliado": true}
	seen := map[string]bool{}
	for _, a := range book.Activations() {
		if a.Kind != "instant" {
			continue
		}
		var ways []string
		if a.Scaling != nil {
			ways = append(ways, "degraus")
		}
		if a.AllyTarget {
			ways = append(ways, "aliado")
		}
		if a.HPCost != nil {
			ways = append(ways, "custo em PV")
		}
		pair := strings.Join(ways, "+")
		seen[pair] = true
		if len(ways) > 1 && !merged[pair] {
			t.Errorf("%s (%s) se usa por %s, e o useGesture desenha só o primeiro: funda os dois num gesto e "+
				"ponha o par em `merged`", a.ID, a.Name, pair)
		}
	}
	for pair := range merged {
		if !seen[pair] {
			t.Errorf("nenhum poder do livro se usa mais por %s: ou a varredura lê o campo errado, ou o par sai de `merged`", pair)
		}
	}
}
