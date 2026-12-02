package table

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/live"
)

// countWriting é a contagem de uma linha do teste estendido, escrita uma vez para as três superfícies que a mostram.
// A SOMA é do `live.ExtendedTest.TallyOf`; aqui mora só a escrita, para a faixa e o cartão não divergirem na
// palavra.
type countWriting struct {
	// Long é a faixa: os sucessos (de quantos, quando há exigido), as falhas (de quantas, quando há falha total), as
	// rodadas que os sucessos mexem no relógio, o desfecho e a faixa que a ficha prevê — que só o estado do mestre
	// traz, porque a redação a tira do jogador.
	Long string
	// Short é o cartão Marcar, ao lado dos botões: "1/3", "2 · +1 rodada", "1/3 · 1 falha". Ela tem de caber numa
	// linha com as marcas a 390px, e por isso não leva a faixa da ficha nem a falha zerada.
	Short string
	// Score é o número grande da faixa do avulso do grupo ("2/5"), e Tally o que vem ao lado dele
	// ("sucessos · 1 de 3 falhas"), sem o desfecho, que a frase de baixo diz por extenso.
	Score, Tally string
}

// writeCount escreve a contagem da linha entryID do teste ("" no do grupo).
//
//	writeCount(t, "").Long // "2 de 5 sucessos · 1 de 3 falhas"
func writeCount(t live.ExtendedTest, entryID string) countWriting {
	tally := t.TallyOf(entryID)
	score := fmt.Sprint(tally.Successes)
	successes := plural(tally.Successes, "1 sucesso", fmt.Sprintf("%d sucessos", tally.Successes))
	if t.Required > 0 {
		score = fmt.Sprintf("%d/%d", tally.Successes, t.Required)
		successes = fmt.Sprintf("%d de %d sucessos", tally.Successes, t.Required)
	}
	failures := ""
	if tally.Failures > 0 {
		failures = plural(tally.Failures, "1 falha", fmt.Sprintf("%d falhas", tally.Failures))
	}
	longFailures := failures
	if !t.NoFailureLimit {
		longFailures = fmt.Sprintf("%d de %d falhas", tally.Failures, live.ExtendedFailureLimit)
	}
	rounds := ""
	if r := t.ClockRounds(); r != 0 {
		rounds = signed(int64(r)) + " " + plural(abs(r), "rodada", "rodadas")
	}
	outcome := ""
	switch tally.Outcome {
	case live.ExtendedReached:
		outcome = "chegou"
	case live.ExtendedTotalFailure:
		outcome = "falha total"
	}
	return countWriting{
		Long:  joinCount(successes, longFailures, rounds, outcome, t.BandOf(tally.Successes)),
		Short: joinCount(score, failures, rounds, outcome),
		Score: score,
		Tally: joinCount("sucessos", longFailures),
	}
}

// joinCount junta os pedaços que existem com o separador das contagens.
func joinCount(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(p string) bool { return p == "" }), " · ")
}
