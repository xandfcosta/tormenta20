package api

import (
	"net/http"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// sectionOf é o `<section id="…">` da página, do id ao fecho; vazio quando a página não o tem. Os pedidos não
// aninham `<section>`, e o primeiro fecho é o dele.
func sectionOf(page, id string) string {
	start := strings.Index(page, `<section id="`+id+`"`)
	if start < 0 {
		return ""
	}
	end := strings.Index(page[start:], "</section>")
	if end < 0 {
		return page[start:]
	}
	return page[start : start+end]
}

// requireGmRequest cobra que o cartão seja um PEDIDO das notificações (ver GLOSSARY, **pedido**): a chave que diz
// ao navegador que ele é novo. Que o aviso aparece e some é do navegador, e quem prova é o `gm-inbox.spec.ts`.
func requireGmRequest(t *testing.T, card, what string) {
	t.Helper()
	if card == "" {
		t.Fatalf("a página não tem o pedido %s", what)
	}
	if !strings.Contains(card, `data-request-key="`) || strings.Contains(card, `data-request-key=""`) {
		t.Errorf("o pedido %s não tem a chave que o distingue do anterior: o aviso dele não apareceria", what)
	}
}

// bellOf é o nome do sino na mesa do mestre, que diz quantos pedidos o esperam.
func bellOf(t *testing.T, page *html.Node) string {
	t.Helper()
	bell := findNode(page, "aria-controls", "gm-inbox")
	if bell == nil {
		t.Fatal("a linha do turno do mestre não tem o sino")
	}
	return attr(bell, "aria-label")
}

// O MOVIMENTO PROPOSTO é um pedido: ele mora nas notificações e não dentro do mapa, e o sino o conta até o mestre
// decidir. O jogador continua com o rascunho dele no mapa, e sem notificações.
func TestAProposedMoveWaitsInTheGmsInbox(t *testing.T) {
	f := newSceneFixture(t)
	tokenID := f.onBoard(t)
	gmPage := func() *html.Node { return parsedPage(t, f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "")) }

	if got := bellOf(t, gmPage()); got != "Notificações: nada esperando" {
		t.Fatalf("sem pedido nenhum o sino diz %q", got)
	}
	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/"+tokenID+"/parada", `{"from":{"X":2,"Y":0}}`)

	page := gmPage()
	if got := bellOf(t, page); got != "Notificações: 1 esperando" {
		t.Errorf("com um movimento proposto o sino diz %q", got)
	}
	inbox := findNode(page, "id", "gm-inbox")
	if inbox == nil {
		t.Fatal("a mesa do mestre não tem as notificações")
	}
	if move := findNode(inbox, "id", "table-move"); move == nil || attr(move, "data-request-key") == "" {
		t.Error("o movimento proposto não está nas notificações")
	}
	if findNode(findNode(page, "id", "table-board"), "id", "move-sheet") != nil {
		t.Error("o movimento proposto continua dentro do mapa do mestre: ele apareceria duas vezes")
	}

	player := parsedPage(t, f.requests(t, f.player, http.MethodGet, f.tableUrl(), ""))
	if findNode(player, "id", "gm-inbox") != nil {
		t.Error("a mesa do jogador tem as notificações, que são do mestre")
	}

	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/"+tokenID+"/confirmar", "")
	if got := bellOf(t, gmPage()); got != "Notificações: nada esperando" {
		t.Errorf("depois de confirmar o movimento o sino ainda diz %q", got)
	}
}
