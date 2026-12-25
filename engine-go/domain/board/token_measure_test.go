package board

import "testing"

// A peça que já estava no mapa antes de ela ler o tamanho não perde o que o mestre pôs: a primeira medida só anota o da
// ficha.
func TestThePieceOfBeforeKeepsTheSizeTheGMGaveIt(t *testing.T) {
	b := &BoardState{Tokens: []BoardToken{{ID: "a", Size: "Enorme", Footprint: 3}, {ID: "b", Footprint: 1}}}
	big := TokenMeasure{Squares: 6, Size: "Grande"}
	SetMeasures(b, map[string]TokenMeasure{"a": big, "b": big})
	if got := b.Tokens[0].Footprint; got != 3 {
		t.Errorf("a peça que o mestre fez Enorme passou a %d×%d na primeira medida", got, got)
	}
	if got := b.Tokens[1].Footprint; got != 2 {
		t.Errorf("a peça sem tamanho ficou %d×%d; a ficha diz Grande", got, got)
	}
}
