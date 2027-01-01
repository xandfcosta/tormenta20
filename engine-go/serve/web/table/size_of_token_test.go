package table

import (
	"testing"

	"t20engine/domain/board"
)

// A peça que nasceu só com um lado ganha o tamanho mais comum dele: num quadrado cabem três, e o comum é o Médio.
func TestThePieceWithoutASizeHasTheCommonOneOfItsSide(t *testing.T) {
	for side, want := range map[int]string{1: "Médio", 2: "Grande", 3: "Enorme", 6: "Colossal"} {
		if got := sizeNameOfToken(&board.BoardToken{Footprint: side}); got != want {
			t.Errorf("a peça de lado %d saiu %s, e o esperado é %s", side, got, want)
		}
	}
	if got := sizeNameOfToken(&board.BoardToken{Footprint: 1, Size: "Pequeno"}); got != "Pequeno" {
		t.Errorf("o tamanho gravado virou %s", got)
	}
}
