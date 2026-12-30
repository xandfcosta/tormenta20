package api

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"t20engine/domain/board"
)

// A faixa de turnos mostra o mesmo rosto da peça: a mesma criatura não tem duas caras na tela.
func TestTheTurnStripShowsTheCharacterPicture(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	setsThePicture(t, f, f.player, f.charID, pictureNamed(t, "arcanista"))
	f.posts(t, f.gm, f.tableUrl()+"/iniciativa/proxima-vez", "{}")
	onStrip := regexp.MustCompile(`class="ds-turn-piece"[^>]*>\s*<img class="ds-face" src="/imagens/`)
	for name, who := range map[string]int64{"mestre": f.gm, "jogador": f.player} {
		if page := f.requests(t, who, http.MethodGet, f.tableUrl(), "").Body.String(); !onStrip.MatchString(page) {
			t.Errorf("a faixa de turnos do %s não mostra a imagem do personagem", name)
		}
	}
}

// A peça do personagem mostra a imagem da ficha dele, e a escondida não a entrega ao jogador nem pelo endereço.
func TestTheTokenShowsTheCharacterPictureAndTheHiddenOneDoesNotLeakIt(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		f := newSceneFixture(t)
		f.scene(t)
		f.seedOpenBoard(t, "stone")
		setsThePicture(t, f, f.player, f.charID, pictureNamed(t, "arcanista"))
		entry := entryLabeled(t, stateOf(t, f.s.sessions, f.sessionID), "Arcanista")
		for _, token := range []board.BoardToken{
			{Label: "Arcanista", Kind: "character", X: 1, Y: 1, Footprint: 1, EntryID: &entry, Hidden: hidden},
			{Label: "Vizinha", X: 3, Y: 3, Footprint: 1},
		} {
			if _, err := f.s.tableHost().Boards().AddToken(context.Background(), f.sessionID, defaultTab, token); err != nil {
				t.Fatalf("pôr %q: %v", token.Label, err)
			}
		}
		shows := func(who int64) bool {
			page := f.requests(t, who, http.MethodGet, f.tableUrl(), "").Body.String()
			if !strings.Contains(page, "Vizinha em") {
				t.Fatal("a Mesa veio sem o tabuleiro; a ausência da imagem não provaria nada")
			}
			return strings.Contains(page, `class="board-face" src="/imagens/`)
		}
		if !shows(f.gm) {
			t.Errorf("escondida=%v: a peça não mostra ao mestre a imagem do personagem", hidden)
		}
		if shows(f.player) == hidden {
			t.Errorf("escondida=%v: a imagem na peça do jogador está ao contrário", hidden)
		}
	}
}
