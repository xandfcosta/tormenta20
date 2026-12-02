package table

import (
	"testing"

	"t20engine/domain/live"
)

// A CONTAGEM se escreve num lugar só, e as três superfícies leem dele: a forma LONGA na faixa (do perigo e do teste
// avulso de cada um), a CURTA no cartão Marcar, e o placar com o resto ao lado na faixa do teste avulso do grupo. As
// formas longa, curta e o placar esperados são os que as três escritas separadas produziam antes da unificação; o
// resto ao lado do placar só se desenha no avulso do grupo, que sempre tem exigido e falha total.
func TestTheCountIsWrittenOnceInEveryForm(t *testing.T) {
	marks := func(kinds ...string) []live.ExtendedMark {
		var out []live.ExtendedMark
		for i, k := range kinds {
			out = append(out, live.ExtendedMark{Kind: k, Seq: i + 1})
		}
		return out
	}
	S, D, F := live.ExtendedSuccess, live.ExtendedDouble, live.ExtendedFailure
	cases := []struct {
		name                      string
		test                      live.ExtendedTest
		long, short, score, tally string
	}{
		{"o avulso do grupo", live.ExtendedTest{Required: 5, Marks: marks(S, S, F)},
			"2 de 5 sucessos · 1 de 3 falhas", "2/5 · 1 falha", "2/5", "sucessos · 1 de 3 falhas"},
		{"o avulso sem marca", live.ExtendedTest{Required: 3},
			"0 de 3 sucessos · 0 de 3 falhas", "0/3", "0/3", "sucessos · 0 de 3 falhas"},
		{"o que chegou, com o que conta dois", live.ExtendedTest{Required: 3, Marks: marks(S, D)},
			"3 de 3 sucessos · 0 de 3 falhas · chegou", "3/3 · chegou", "3/3", "sucessos · 0 de 3 falhas"},
		{"a falha total", live.ExtendedTest{Required: 3, Marks: marks(F, F, F)},
			"0 de 3 sucessos · 3 de 3 falhas · falha total", "0/3 · 3 falhas · falha total", "0/3", "sucessos · 3 de 3 falhas"},
		{"as paredes, que somam rodadas",
			live.ExtendedTest{NoFailureLimit: true, ClockStep: &live.ExtendedClockStep{Every: 2, Rounds: 1}, Marks: marks(S, S)},
			"2 sucessos · +1 rodada", "2 · +1 rodada", "2", "sucessos"},
		{"o navegar, que tira rodadas",
			live.ExtendedTest{NoFailureLimit: true, ClockStep: &live.ExtendedClockStep{Every: 1, Rounds: -1}, Marks: marks(S)},
			"1 sucesso · −1 rodada", "1 · −1 rodada", "1", "sucessos"},
		{"a avalanche, com a faixa só na longa",
			live.ExtendedTest{NoFailureLimit: true, Bands: []live.ExtendedBand{{UpTo: 2, Says: "soterramento"}, {Says: "ileso"}}, Marks: marks(D)},
			"2 sucessos · soterramento", "2", "2", "sucessos"},
		{"sem exigido nem falha total, com uma falha", live.ExtendedTest{NoFailureLimit: true, Marks: marks(S, F)},
			"1 sucesso · 1 falha", "1 · 1 falha", "1", "sucessos · 1 falha"},
	}
	for _, c := range cases {
		got := writeCount(c.test, "")
		if got.Long != c.long || got.Short != c.short || got.Score != c.score || got.Tally != c.tally {
			t.Errorf("%s: escreveu longa %q, curta %q, placar %q e resto %q; want %q, %q, %q e %q",
				c.name, got.Long, got.Short, got.Score, got.Tally, c.long, c.short, c.score, c.tally)
		}
	}
}
