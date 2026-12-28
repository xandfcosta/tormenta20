package search

import (
	"fmt"
	"sync"
	"testing"
)

// A TOLERÂNCIA A ERRO DE DIGITAÇÃO, medida onde ela mora.
//
// O caso veio do teste do buscador junto com o pacote (ALE-278): ele chama a
// função direto e não sabe nada de tela, então esta é a camada dele. Os outros
// casos daquele arquivo pedem por HTTP e afirmam o que a pessoa vê — esses
// ficaram lá.

// TestTheNearlyEqualGapFitsInTwoLetters.
//
// PROVADO VERMELHO: a primeira versão do `noMatch` devolvia `len(letras)+1`
// quando o alvo não casava, e num resto de UMA letra isso é 2 — dentro da folga.
// O efeito medido: "abal" casava com "Naja" pelo último "a", e a busca por nome
// devolvia 282 entradas em vez de uma. Sentinela calculado a partir da entrada é
// sentinela que a entrada alcança.
func TestTheNearlyEqualGapFitsInTwoLetters(t *testing.T) {
	if !isNearlyEqual("necromante", "ncromante") {
		t.Error("uma letra pulada devia casar — é o typo que se comete de verdade")
	}
	if isNearlyEqual("naja", "abal") {
		t.Error("“abal” casou com “naja”: o buraco não está sendo contado")
	}
	if isNearlyEqual("dragao venerave", "dv") {
		t.Error("duas letras distantes casaram um nome inteiro")
	}
}

// TestFoldAnswersParallelRequests: cada pedido HTTP dobra texto na própria
// goroutine, e dois jogadores buscando ao mesmo tempo não podem derrubar um ao
// outro nem receber o texto do outro.
func TestFoldAnswersParallelRequests(t *testing.T) {
	const searchers = 16
	const foldsEach = 2000
	cases := map[string]string{
		"Anão":             "anao",
		"Atuação":          "atuacao",
		"Bola de Fogo":     "bola de fogo",
		"Explosão Cônica":  "explosao conica",
		"Capitão-Baluarte": "capitao-baluarte",
	}

	failures := make(chan string, searchers)
	var searching sync.WaitGroup
	for range searchers {
		searching.Add(1)
		go func() {
			defer searching.Done()
			defer func() {
				if broken := recover(); broken != nil {
					failures <- fmt.Sprintf("o Fold estourou: %v", broken)
				}
			}()
			for range foldsEach {
				for accented, want := range cases {
					if got := Fold(accented); got != want {
						failures <- fmt.Sprintf("Fold(%q) = %q, esperava %q", accented, got, want)
						return
					}
				}
			}
		}()
	}
	searching.Wait()
	close(failures)

	for failure := range failures {
		t.Error(failure)
	}
}

// A REGRA DO FILTRO DAS LISTAS: sem acento, sem caixa, e tolerante a letra FALTANDO, numa direção só. Letra trocada ou
// sobrando não passa: numa lista de seis campanhas, isso devolveria quase sempre a lista inteira.
//
// Cada caso é o que o `rankItem` do `@tanstack/match-sorter-utils` responde, de onde a regra foi portada, inclusive os
// que espantam: uma letra casa em qualquer posição, e um nome curto casa como subsequência de uma sinopse longa.
// Apertar isso é decisão de produto.
func TestMatchesFiltersTheLists(t *testing.T) {
	valkaria := []string{"Sombras de Valkaria", "Uma campanha sobre a Tormenta"}
	wynlla := "Campanha de intriga arcana na Academia Arcana de Wynlla — segredos proibidos e um necromante à espreita."

	for _, tc := range []struct {
		name   string
		fields []string
		search string
		want   bool
	}{
		{"campo com acento, busca sem", []string{"Anão"}, "anao", true},
		{"campo sem acento, busca com", []string{"anao"}, "Anão", true},
		{"caixa diferente no campo", []string{"Necromante"}, "necromante", true},
		{"caixa diferente na busca", []string{"Sombras de Valkaria"}, "VALKARIA", true},
		{"outra palavra", []string{"Anão"}, "elfo", false},
		{"letra pulada no começo", []string{"Necromante"}, "ncromante", true},
		{"letra pulada no meio da palavra", []string{"Sombras de Valkaria"}, "valkria", true},
		{"letra trocada", []string{"Necromante"}, "nzcromante", false},
		{"letra sobrando", []string{"Anão"}, "anaox", false},
		{"uma letra, no começo", []string{"Anão"}, "a", true},
		{"uma letra, no meio", []string{"Sombras"}, "a", true},
		{"uma letra que o campo não tem", []string{"Sombras"}, "z", false},
		{"busca vazia não filtra", []string{"qualquer coisa"}, "", true},
		{"busca só de espaço não filtra", []string{"qualquer coisa"}, "   ", true},
		{"acha pelo segundo campo", valkaria, "tormenta", true},
		{"não está em campo nenhum", valkaria, "dragão", false},
		{"subsequência espalhada pela sinopse longa", []string{"Segredos de Wynlla", wynlla}, "tauron", true},
		{"o nome curto sozinho não casa", []string{"Segredos de Wynlla"}, "tauron", false},
		{"o nome que tem a palavra", []string{"A Queda de Tauron"}, "tauron", true},
		{"palavras coladas", []string{"A Queda de Tauron"}, "quedatauron", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Matches(tc.fields, tc.search); got != tc.want {
				t.Errorf("Matches(%q, %q) = %v, esperava %v", tc.fields, tc.search, got, tc.want)
			}
		})
	}
}

// A escada de pontuação, do nome inteiro ao typo.
func TestTheScoreFavorsTheWholeNameOverThePieceOfIt(t *testing.T) {
	stairs := []struct {
		name, term string
		want       int
	}{
		{"Abalado", "abalado", 100},
		{"Abalado", "abal", 80},
		{"Bola de Fogo", "fogo", 60},
		{"Bola de Fogo", "ogo", 40},
		{"Necromante", "ncromante", 20},
		{"Naja", "abal", 0},
	}
	for _, c := range stairs {
		if point := Score(c.name, c.term); point != c.want {
			t.Errorf("Score(%q, %q) = %d, esperado %d", c.name, c.term, point, c.want)
		}
	}
}
