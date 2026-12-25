package table

import (
	"slices"
	"testing"

	"t20engine/domain/board"
	"t20engine/domain/live"
)

// A peça desenhada depois fica por cima. A grande que entrou no mapa por último cobria a pequena, que ficava sem como
// tocar: as maiores vão primeiro, e entre iguais vale a ordem de entrada.
func TestTheBiggerPieceIsDrawnUnderTheSmaller(t *testing.T) {
	b := &board.BoardState{ID: "mapa", Tokens: []board.BoardToken{
		{ID: "ana", Label: "Ana", Footprint: 1}, {ID: "ogro", Label: "Ogro", Footprint: 2},
		{ID: "bia", Label: "Bia"}, {ID: "dragao", Label: "Dragão", Footprint: 3},
	}}
	for scene, view := range map[string]BoardView{
		"mesa":     boardViewOf(b, &live.SessionRuntimeState{}, nil, "", board.Mover{Role: "gm"}, nil, 1, 2),
		"rascunho": draftBoardOf(b, 1, 3),
	} {
		drawn := []string{}
		for _, p := range view.Tokens {
			drawn = append(drawn, p.ID)
		}
		if want := []string{"dragao", "ogro", "ana", "bia"}; !slices.Equal(drawn, want) {
			t.Errorf("[%s] as peças são desenhadas na ordem %v; da maior para a menor é %v", scene, drawn, want)
		}
	}
}
