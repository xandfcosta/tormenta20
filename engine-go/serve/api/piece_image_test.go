package api

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/board"
)

func newPiece(name, look, image string) string {
	return fmt.Sprintf(`{"from":{"x":2,"y":3},"new_token_name":%q,"new_token_size":"Médio","new_token_look":%q,"new_token_image":%q}`, name, look, image)
}

func pieceNamed(t *testing.T, b *board.BoardState, name string) board.BoardToken {
	t.Helper()
	for _, token := range b.Tokens {
		if token.Label == name {
			return token
		}
	}
	t.Fatalf("a peça %q não está no tabuleiro: %+v", name, b.Tokens)
	return board.BoardToken{}
}

func TestThePieceIsBornWithTheChosenSilhouette(t *testing.T) {
	f := newSceneFixture(t)
	for name, on := range f.mapSurfaces(t) {
		t.Run(name, func(t *testing.T) {
			f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece("Guardião", "npc", "ready:golem"))
			if image := pieceNamed(t, on.board(), "Guardião").Image; image == nil || image.ReadyID != "golem" {
				t.Fatalf("a peça nasceu com a imagem %+v", image)
			}
			if page := f.requests(t, f.gm, http.MethodGet, on.page, "").Body.String(); !strings.Contains(page, "/static/library/golem.svg?v=") {
				t.Error("a página não desenha a silhueta escolhida")
			}
			refused := f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece("Vulto", "npc", "ready:inventada"))
			if !strings.Contains(refused, "não está na biblioteca") || len(on.board().Tokens) != 1 {
				t.Errorf("a silhueta que não existe não foi recusada: %.300s", refused)
			}
		})
	}
}

// Quem não escolheu nada ganha a imagem pronta do nome, e o rebatizado fica com o monograma: a cara não conta quem ele é.
func TestThePieceShowsTheReadyPictureOfItsName(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["mesa"]
	f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece("Zumbi 2", "npc", ""))
	if page := f.requests(t, f.player, http.MethodGet, on.page, "").Body.String(); !strings.Contains(page, "/static/library/allen/zumbi.webp") {
		t.Error("o jogador não vê a figura do zumbi")
	}
}

func TestTheGmChangesThePieceImageAndTheGround(t *testing.T) {
	f := newSceneFixture(t)
	for name, on := range f.mapSurfaces(t) {
		t.Run(name, func(t *testing.T) {
			f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece("Ogro", "npc", ""))
			change := on.page + "/tabuleiro/pecas/" + pieceNamed(t, on.board(), "Ogro").ID + "/imagem"

			f.posts(t, f.gm, change, `{"image":"ready:troll"}`)
			if image := pieceNamed(t, on.board(), "Ogro").Image; image == nil || image.ReadyID != "troll" {
				t.Errorf("a peça ficou com %+v", image)
			}
			foreign := "picture:" + strings.Repeat("a", 64)
			if refused := f.posts(t, f.gm, change, `{"image":"`+foreign+`"}`); !strings.Contains(refused, "não está na sua conta") {
				t.Errorf("a imagem de outra conta foi aceita: %.300s", refused)
			}
			f.posts(t, f.gm, change, `{"image":""}`)
			if image := pieceNamed(t, on.board(), "Ogro").Image; image != nil {
				t.Errorf("a imagem tirada continua: %+v", image)
			}

			f.posts(t, f.gm, on.page+"/tabuleiro/chao", `{"ground":"grass"}`)
			page := f.requests(t, f.gm, http.MethodGet, on.page, "").Body.String()
			if on.board().Terrain != "grass" || !strings.Contains(page, `class="board-texture" style="background-image: url(/static/grounds/grass.webp?v=`) {
				t.Errorf("o chão ficou %q, e a página tem de mostrar a textura", on.board().Terrain)
			}

			for _, path := range []string{change, on.page + "/tabuleiro/chao"} {
				if answer := f.requests(t, f.player, http.MethodPost, path, `{}`); answer.Code != http.StatusForbidden {
					t.Errorf("o jogador mexeu em %s: %d", path, answer.Code)
				}
			}
		})
	}
}

func TestThePlayerSeesTheTexturedGround(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "grass")
	if page := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String(); !strings.Contains(page, "background-image: url(/static/grounds/grass.webp?v=") {
		t.Error("o jogador não vê a textura do chão")
	}
}
