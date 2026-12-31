package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/board"
)

// O QUE A PEÇA CONTA DE QUEM ELA É: caída, morrendo, com condições, danificada. O que se afirma é o NOME acessível dela, que
// diz por extenso o que as marcas desenham.

// spokenPiece é o nome acessível da peça `label`, ou vazio quando ela não está no mapa.
func spokenPiece(t *testing.T, f sceneFixture, who int64, path, label string) string {
	t.Helper()
	page := f.requests(t, who, http.MethodGet, path, "")
	if page.Code != http.StatusOK {
		t.Fatalf("GET %s deu %d", path, page.Code)
	}
	for _, piece := range nodesWithClassToken(parsedPage(t, page), "board-token") {
		if name := attr(piece, "aria-label"); strings.HasPrefix(name, label+" em ") {
			return name
		}
	}
	return ""
}

// onTheMap põe no tabuleiro a peça de cada linha da fila, e as avulsas.
func onTheMap(t *testing.T, f sceneFixture, loose ...board.BoardToken) {
	t.Helper()
	f.seedOpenBoard(t, "stone")
	tokens := loose
	for i, entry := range stateOf(t, f.s.sessions, f.sessionID).Initiative {
		tokens = append(tokens, board.BoardToken{Label: entry.Label, Kind: entry.Type, X: i, Y: 1, Footprint: 1, EntryID: &entry.ID})
	}
	for _, token := range tokens {
		if _, err := f.s.tableHost().Boards().AddToken(context.Background(), f.sessionID, defaultTab, token); err != nil {
			t.Fatalf("pôr %q no mapa: %v", token.Label, err)
		}
	}
}

func (f sceneFixture) takesTheArcanistDown(t *testing.T) {
	t.Helper()
	pool := poolsOf(t, f.s, f.charID)
	if rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/vitais/pv/gasto/%d", f.charID, pool.HpMax), ""); rec.Code != http.StatusOK {
		t.Fatalf("derrubar o Arcanista deu %d", rec.Code)
	}
}

func TestThePieceTellsWhoIsDying(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	onTheMap(t, f)
	screens := map[string]struct {
		who  int64
		path string
	}{"mestre": {f.gm, f.tableUrl()}, "jogador": {f.player, f.tableUrl()}, "Tela da mesa": {f.gm, f.displayUrl()}}
	for screen, at := range screens {
		if name := spokenPiece(t, f, at.who, at.path, "Arcanista"); name == "" || strings.Contains(name, "morrendo") {
			t.Fatalf("[%s] antes do golpe a peça se chama %q: o caso mediria outra coisa", screen, name)
		}
	}
	f.takesTheArcanistDown(t)
	for screen, at := range screens {
		if name := spokenPiece(t, f, at.who, at.path, "Arcanista"); !strings.Contains(name, "morrendo") {
			t.Errorf("[%s] a peça de quem está morrendo se chama %q", screen, name)
		}
	}
}

// Escondido o PV, a peça não conta à mesa a gravidade que o número contaria.
func TestThePieceKeepsAHiddenPoolSecret(t *testing.T) {
	f := newSceneFixture(t)
	withAColleague(t, f)
	f.scene(t)
	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/iniciativa/por-no-mapa", ""); rec.Code != http.StatusOK {
		t.Fatalf("pôr o grupo na fila deu %d", rec.Code)
	}
	onTheMap(t, f)
	// O Ogro da bancada tem 12 de 130, com o PV escondido: o mestre o vê muito ferido, e a mesa não.
	if name := spokenPiece(t, f, f.gm, f.tableUrl(), "Ogro cansado"); !strings.Contains(name, "muito ferida") {
		t.Errorf("o mestre não vê que o Ogro, com 12 de 130 PV, está muito ferido: %q", name)
	}
	for screen, page := range map[string]string{
		"jogador":      spokenPiece(t, f, f.player, f.tableUrl(), "Ogro cansado"),
		"Tela da mesa": spokenPiece(t, f, f.gm, f.displayUrl(), "Ogro cansado"),
	} {
		if page == "" || strings.Contains(page, "ferida") {
			t.Errorf("[%s] a peça do Ogro, com o PV escondido, se chama %q", screen, page)
		}
	}
	if onLens(t, f); strings.Contains(spokenPiece(t, f, f.gm, f.tableUrl(), "Ogro cansado"), "ferida") {
		t.Error("com a lente, a peça do Ogro conta o PV que a mesa não vê")
	}
}

func TestThePieceShowsTheConditions(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	onTheMap(t, f)
	ogre := entryLabeled(t, stateOf(t, f.s.sessions, f.sessionID), "Ogro cansado")
	for _, condition := range []string{"caido", "em-chamas"} {
		if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/iniciativa/"+ogre+"/condicao/"+condition, ""); rec.Code != http.StatusOK {
			t.Fatalf("pôr %s no Ogro deu %d", condition, rec.Code)
		}
	}
	if rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/efeitos/condicao/abalado", f.charID), ""); rec.Code != http.StatusOK {
		t.Fatalf("abalar o Arcanista deu %d", rec.Code)
	}
	for screen, who := range map[string]int64{"mestre": f.gm, "jogador": f.player} {
		if name := spokenPiece(t, f, who, f.tableUrl(), "Ogro cansado"); !strings.Contains(name, "Caído") || !strings.Contains(name, "Em Chamas") {
			t.Errorf("[%s] a peça do Ogro caído e em chamas se chama %q", screen, name)
		}
		if name := spokenPiece(t, f, who, f.tableUrl(), "Arcanista"); !strings.Contains(name, "Abalado") {
			t.Errorf("[%s] a peça do Arcanista abalado se chama %q", screen, name)
		}
	}
}

// O estrago de um objeto só o mestre sabe, que é quem vê o PV dele; destruído, a mesa inteira vê.
func TestTheObjectTellsItsDamage(t *testing.T) {
	door := func(label string, hp int) board.BoardToken {
		return board.BoardToken{Label: label, Kind: "object", Footprint: 1, Y: 4, X: hp, Size: "Médio", Material: "madeira", HpMax: 20, HpCurrent: hp}
	}
	f := newSceneFixture(t)
	f.scene(t)
	onTheMap(t, f, door("Porta boa", 20), door("Porta rachada", 3), door("Porta caída", 0))
	for _, c := range []struct{ label, gm, player string }{
		{"Porta boa", "", ""}, {"Porta rachada", "danificado", ""}, {"Porta caída", "destruído", "destruído"},
	} {
		for screen, want := range map[int64]string{f.gm: c.gm, f.player: c.player} {
			name := spokenPiece(t, f, screen, f.tableUrl(), c.label)
			said := ""
			for _, word := range []string{"danificado", "destruído"} {
				if strings.Contains(name, word) {
					said = word
				}
			}
			if name == "" || said != want {
				t.Errorf("[mestre=%v] a peça %q se chama %q; o estrago que ela diz é %q", screen == f.gm, c.label, name, want)
			}
		}
	}
}
