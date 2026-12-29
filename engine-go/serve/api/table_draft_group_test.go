package api

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"t20engine/domain/board"
)

// MONTAR UM GRUPO no rascunho: duplicar, colar e mover juntas as peças de uma emboscada.

// zombiesInTheDraft guarda um lugar com dois zumbis, em (1,1) e (3,1), e devolve o endereço do tabuleiro e os ids deles.
func (f sceneFixture) zombiesInTheDraft(t *testing.T) (place int64, base string, ids []string) {
	t.Helper()
	place = f.draftPlace(t, "Cripta de Thwor", "crypt")
	scene, err := f.s.campaignCommands().EditPlace(context.Background(), masterOf(t, f.s, f.campaignID), f.campaignID, place,
		func(b *board.BoardState) error {
			for _, x := range []int{1, 3} {
				token := board.BoardToken{Label: "Zumbi", Kind: "npc", X: x, Y: 1, Footprint: 1}
				if err := board.AddToken(b, token, f.s.tableHost().Boards().NewID); err != nil {
					return err
				}
			}
			return nil
		})
	if err != nil {
		t.Fatalf("semear os zumbis: %v", err)
	}
	return place, f.draftUrl(place) + "/tabuleiro", []string{scene.Tokens[0].ID, scene.Tokens[1].ID}
}

func TestPastingInTheDraftPutsAnotherWhereTheMasterLooks(t *testing.T) {
	f := newSceneFixture(t)
	place, base, ids := f.zombiesInTheDraft(t)

	f.posts(t, f.gm, base+"/colar", fmt.Sprintf(`{"from":{"x":9,"y":4},"area_token":%q,"area_board":"","area_mode":"peca"}`, ids[0]))

	tokens := f.draftScene(t, place).Tokens
	if len(tokens) != 3 {
		t.Fatalf("o rascunho ficou com %d peças depois de colar uma sobre duas", len(tokens))
	}
	if pasted := tokens[2]; pasted.X != 9 || pasted.Y != 4 {
		t.Errorf("a cópia pousou em (%d,%d), e o mestre olhava para (9,4)", pasted.X, pasted.Y)
	}
}

// A peça copiada pode ter saído do mapa antes de colar: a recusa diz isso, e nada muda.
func TestPastingAPieceThatLeftTheDraftIsRefused(t *testing.T) {
	f := newSceneFixture(t)
	place, base, _ := f.zombiesInTheDraft(t)

	response := f.posts(t, f.gm, base+"/colar", `{"from":{"x":9,"y":4},"area_token":"sumiu","area_board":"","area_mode":"peca"}`)

	if !strings.Contains(response, "não está mais") {
		t.Errorf("a recusa não diz que a peça saiu: %s", response)
	}
	if n := len(f.draftScene(t, place).Tokens); n != 2 {
		t.Errorf("a recusa deixou %d peças no rascunho, e eram duas", n)
	}
}

func TestTheLassoMarksAndMovesTheGroupInTheDraft(t *testing.T) {
	f := newSceneFixture(t)
	place, base, ids := f.zombiesInTheDraft(t)

	marked := f.posts(t, f.gm, base+"/marcar-area", `{"from":{"x":0,"y":0},"to":{"x":5,"y":3}}`)
	if want := ids[0] + "," + ids[1]; !strings.Contains(marked, want) {
		t.Fatalf("o laço não devolveu as duas peças (%s): %s", want, marked)
	}
	if strings.Contains(marked, "draft-board") {
		t.Error("marcar redesenhou o mapa, e trocaria a peça debaixo do dedo")
	}

	f.posts(t, f.gm, base+"/grupo/mover", fmt.Sprintf(`{"delta":{"x":2,"y":5},"marked_tokens":%q}`, strings.Join(ids, ",")))

	tokens := f.draftScene(t, place).Tokens
	if tokens[0].X != 3 || tokens[0].Y != 6 || tokens[1].X != 5 || tokens[1].Y != 6 {
		t.Errorf("o grupo foi para (%d,%d) e (%d,%d), e devia ir para (3,6) e (5,6)", tokens[0].X, tokens[0].Y, tokens[1].X, tokens[1].Y)
	}
}
