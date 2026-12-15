package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/board"

	"golang.org/x/net/html"
)

// tokenGesture é o que a peça manda ao ser tocada (`down`) e ao ser solta (`up`).
type tokenGesture struct{ down, up string }

// tokenGestures devolve, por rótulo de peça, o que o `pointerdown` e o `pointerup` dela mandam.
//
// É a marcação que o mestre recebe: QUEM a peça avisa ao ser solta é decidido no Go (`dropToken`), e
// o navegador só executa a expressão que vier. O gesto de ponteiro de verdade — e o remendo trocando
// os ouvintes quando a vez passa — continua no `board.spec.ts`.
func tokenGestures(t *testing.T, f sceneFixture) map[string]tokenGesture {
	t.Helper()
	doc := parsedPage(t, f.requests(t, f.gm, http.MethodGet, f.tableUrl(), ""))
	gestures := map[string]tokenGesture{}
	for _, token := range elementsWhere(doc, func(n *html.Node) bool {
		return n.Data == "button" && strings.Contains(" "+attr(n, "class")+" ", " board-token ")
	}) {
		label := attr(token, "aria-label")
		if strings.Contains(attr(token, "class"), "board-token-on-turn") {
			label = "na vez"
		}
		gestures[label] = tokenGesture{down: attr(token, "data-on:pointerdown"), up: attr(token, "data-on:pointerup__window")}
	}
	return gestures
}

// landsAlone responde se soltar a peça a pousa na hora, sozinha: o `grupo/mover` com o id DELA entre
// aspas, e nenhuma parada. O do grupo marcado (`marked_tokens: $marked_tokens`) vem em toda peça do
// mestre, então procurar só a rota daria verde com o pouso da peça sozinha apagado.
func landsAlone(drop string) bool {
	return strings.Contains(drop, "/grupo/mover', {payload: {delta: {x: dx, y: dy}, marked_tokens: '") &&
		!strings.Contains(drop, "/parada")
}

// O mestre arrasta qualquer peça; só a da VEZ propõe parada, porque é o turno dela que o
// deslocamento gasta. A peça fora da vez pousa na hora, pelo `grupo/mover` com ela só. E MARCADA
// VENCE, inclusive na da vez: o arrasto de uma peça marcada leva o grupo.
func TestOnlyTheTokenOnTurnProposesAStopWhenTheGmDrags(t *testing.T) {
	f := newSceneFixture(t)
	entryID := f.tracker(t)
	f.seedOpenBoard(t, "stone")
	for _, token := range []board.BoardToken{
		{ID: "p", Label: "Arcanista", X: 2, Y: 2, EntryID: &entryID},
		{ID: "q", Label: "Barril", X: 5, Y: 2},
	} {
		if _, err := f.s.tableHost().Boards().AddToken(context.Background(), f.sessionID, defaultTab, token); err != nil {
			t.Fatalf("pôr a peça %s: %v", token.ID, err)
		}
	}

	// FORA DA INICIATIVA não há vez nem custo: as duas pousam direto.
	outside := tokenGestures(t, f)
	if len(outside) != 2 {
		t.Fatalf("a cena desenhou %d peças com gesto, want 2: %v", len(outside), outside)
	}
	for label, gesture := range outside {
		if !landsAlone(gesture.up) {
			t.Errorf("fora da iniciativa, soltar %q devia mover direto, e manda: %s", label, gesture.up)
		}
	}

	for _, path := range []string{"/cena/iniciar/acao", "/iniciativa/proxima-vez"} {
		if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+path, ""); rec.Code != http.StatusOK {
			t.Fatalf("%s respondeu %d", path, rec.Code)
		}
	}
	inCombat := tokenGestures(t, f)
	onTurn, ok := inCombat["na vez"]
	if !ok {
		t.Fatalf("ninguém acendeu na vez depois do proxima-vez: %v", inCombat)
	}
	if !strings.Contains(onTurn.up, "/parada") {
		t.Errorf("soltar a peça da vez não propõe parada: %s", onTurn.up)
	}
	for label, other := range inCombat {
		if label != "na vez" && !landsAlone(other.up) {
			t.Errorf("a peça fora da vez (%q) devia pousar direto, e manda: %s", label, other.up)
		}
	}

	// MARCADA VENCE: o `pointerdown` pergunta pela marca ANTES de começar o arrasto da peça, e o
	// `pointerup` atende o arrasto do grupo com as marcadas.
	// A peça ganha um id próprio ao entrar no mapa, então a ordem se lê pelo `else`: o ramo do grupo
	// vem primeiro, e o da peça sozinha só quando ela não está marcada.
	party := strings.Index(onTurn.down, "$dragging = 'grupo'")
	alone := strings.Index(onTurn.down, "} else { $dragging = '")
	if !strings.HasPrefix(onTurn.down, "if ((',' + $marked_tokens + ',').includes(") || party < 0 || alone < party {
		t.Errorf("tocar na peça da vez não dá preferência à marca: %s", onTurn.down)
	}
	if !strings.Contains(onTurn.up, "marked_tokens: $marked_tokens") {
		t.Errorf("soltar a peça da vez não atende o grupo marcado: %s", onTurn.up)
	}
}
