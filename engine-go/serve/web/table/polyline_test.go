package table

import (
	"strings"
	"testing"

	"t20engine/domain/engine"
)

// Os guardas da RÉGUA DE VÁRIAS PARADAS (ALE-203, item 5 do dono).
//
// "A régua não permite calcular distâncias com mais de uma parada. Ao montar uma
// régua, não tem como apagá-la sem trocar de ferramenta."
//
// A aritmética de UMA perna não é medida aqui: `engine.Measure` tem guarda de
// regra próprio, escrito contra a p224. O que se prende deste lado é a
// composição — o total é a soma das pernas —, o formato do rótulo, e a família de
// armadilha que esta superfície descobriu no Datastar.

// A polilinha mede um CAMINHO, e o caminho é a soma dos trechos. Com DUAS
// paradas ela é uma reta e o total é a régua de sempre, que é o caso que não
// pode ter mudado.
func TestTheTotalIsTheSumOfTheLegs(t *testing.T) {
	line := polylineReading([]engine.Square{{}, {X: 3}})
	if signalText(t, line, "ruler_text") != rulerReading(engine.Measure(engine.Square{}, engine.Square{X: 3})) {
		t.Errorf("a régua de duas paradas deixou de ser a régua de sempre: %q", signalText(t, line, "ruler_text"))
	}

	// Três paradas: 3 + 4 = 7 quadrados de caminho.
	path := polylineReading([]engine.Square{{}, {X: 3}, {X: 3, Y: 4}})
	if !strings.HasPrefix(signalText(t, path, "ruler_text"), "7 quadrados") {
		t.Errorf("o total de 3+4 pernas saiu %q, esperado 7 quadrados", signalText(t, path, "ruler_text"))
	}
	if labels := signalList(t, path, "ruler_labels"); len(labels) != 2 {
		t.Errorf("três paradas deram %d rótulos, esperado 2 pernas: %v", len(labels), labels)
	}
}

// TestTheLegLabelComesInMetres — pedido do dono, e ele é sobre a UNIDADE.
//
// Sobre a linha cabe uma unidade só, e a que a mesa fala em voz alta é o metro:
// "ele está a nove metros" é a frase do turno, e "seis quadrados" obriga a
// converter de cabeça. A frase do TOTAL continua trazendo as duas, porque lá cabe.
func TestTheLegLabelComesInMetres(t *testing.T) {
	reading := polylineReading([]engine.Square{{}, {X: 6}})
	labels := signalList(t, reading, "ruler_labels")
	if len(labels) != 1 || labels[0] != "9,0m" {
		t.Errorf("a perna de 6 quadrados saiu %v, esperado [\"9,0m\"] — 6 × 1,5m (p236)", labels)
	}
	// E o TOTAL continua trazendo as duas unidades e a faixa.
	total := signalText(t, reading, "ruler_text")
	for _, chunk := range []string{"6 quadrados", "9,0m", "alcance"} {
		if !strings.Contains(total, chunk) {
			t.Errorf("a frase do total perdeu %q: %q", chunk, total)
		}
	}
}

// O instante logo depois de um clique tem a MIRA em cima da parada que acabou de
// nascer. Um "0,0m" piscando sob o dedo é ruído sobre o gesto que a pessoa está
// fazendo, e o vazio é o que apaga o nó (ver `existsLabel`).
func TestAZeroLengthLegHasNoLabel(t *testing.T) {
	reading := polylineReading([]engine.Square{{X: 4, Y: 4}, {X: 4, Y: 4}})
	if labels := signalList(t, reading, "ruler_labels"); len(labels) != 1 || labels[0] != "" {
		t.Errorf("a perna de zero saiu %v, esperado um rótulo VAZIO", labels)
	}
}
