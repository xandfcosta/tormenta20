package table

import (
	"strings"
	"testing"

	"t20engine/domain/board"
)

// sameAddress é o endereço de um arquivo estático sem a versão dele.
func sameAddress(file string) string { return file }

// A cena guardada conta ao mestre o estrago das coisas, como a mesa contaria.
func TestTheDraftTellsWhichObjectIsDamaged(t *testing.T) {
	scene := &board.BoardState{Tokens: []board.BoardToken{
		{ID: "a", Label: "Porta", Kind: "object", Footprint: 1, Size: "Médio", Material: "madeira", HpMax: 20, HpCurrent: 3},
		{ID: "b", Label: "Barril", Kind: "object", Footprint: 1, Size: "Médio", Material: "madeira", HpMax: 20, HpCurrent: 20},
	}}
	drawn := draftBoardOf(scene, 1, 3, pieceFaces{asset: sameAddress})
	if name := tokenName(drawn.Tokens[0]); !strings.Contains(name, "danificado") {
		t.Errorf("a porta com 3 de 20 PV se chama %q no rascunho", name)
	}
	if name := tokenName(drawn.Tokens[1]); strings.Contains(name, "danificado") {
		t.Errorf("o barril inteiro se chama %q no rascunho", name)
	}
}
