package board

import "testing"

// A regra da LETRA do marcador.
//
// Ela mora no motor porque "qual letra está livre?" é pergunta sobre o ESTADO DO
// TABULEIRO: com o cliente escolhendo, duas telas nomeiam diferente.
//
// O que se prende é a ARMADILHA e não a tabela: que ela pula o que já foi usado
// (e não conta quantos existem) e o que acontece quando as 26 acabam.

func TestTheNextLetterSkipsTheUsedOnesInsteadOfCounting(t *testing.T) {
	// "A" livre porque o mapa está vazio — o CONTROLE de que a função responde
	// alguma coisa antes de eu afirmar o caso difícil.
	if got := NextMarkerLetter(nil); got != "A" {
		t.Fatalf("mapa vazio devolveu %q, esperado \"A\"", got)
	}

	// A ARMADILHA: dois marcadores no mapa, mas o "B" foi apagado. Contar daria
	// "C" e deixaria o "B" órfão para sempre; o certo é a primeira LIVRE.
	board := []BoardMarker{{Text: "A"}, {Text: "C"}}
	if got := NextMarkerLetter(board); got != "B" {
		t.Errorf("com A e C no mapa saiu %q, esperado \"B\" — a regra está contando em vez de procurar", got)
	}
}

func TestWithTheLettersSpentTheLabelGivesUp(t *testing.T) {
	var board []BoardMarker
	for letter := 'A'; letter <= 'Z'; letter++ {
		board = append(board, BoardMarker{Text: string(letter)})
	}
	// O CONTROLE: com 25 ainda há letra, senão "??" seria verdade sobre um laço
	// que nunca entra.
	if got := NextMarkerLetter(board[:25]); got != "Z" {
		t.Fatalf("com 25 usadas saiu %q, esperado \"Z\"", got)
	}
	if got := NextMarkerLetter(board); got != "??" {
		t.Errorf("com as 26 usadas saiu %q, esperado \"??\"", got)
	}
}
