package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"t20engine/domain/campaign"
)

// O QUE O NAVEGADOR FAZ SOZINHO a partir do HTML da crônica, da folha e da carta de convite: parar a
// digitação no teto, barrar o envio sem herói, voltar à seção pelo histórico, alternar sem recarregar. O
// comportamento é do navegador, e a especificação o garante; o que pode quebrar é o ATRIBUTO que o pede, e
// ele se lê no HTML. Por isso estes casos não abrem navegador.

func parsedPage(t *testing.T, rec *httptest.ResponseRecorder) *html.Node {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("a página respondeu %d", rec.Code)
	}
	doc, err := html.Parse(strings.NewReader(rec.Body.String()))
	if err != nil {
		t.Fatalf("o HTML não se lê: %v", err)
	}
	return doc
}

// elementsWhere devolve todo elemento que satisfaz `match`, na ordem do documento.
func elementsWhere(n *html.Node, match func(*html.Node) bool) []*html.Node {
	var found []*html.Node
	if n.Type == html.ElementNode && match(n) {
		found = append(found, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		found = append(found, elementsWhere(c, match)...)
	}
	return found
}

func TestTheDescriptionFieldStopsTypingAtTheCeiling(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	doc := parsedPage(t, pedeNaCronica(t, s, owner, http.MethodGet, "/campanhas/nova", ""))

	field := findNode(doc, "name", "description")
	if field == nil {
		t.Fatal("a folha nova não tem o campo da descrição")
	}
	if got, want := attr(field, "maxlength"), strconv.Itoa(campaign.MaxDescriptionLength); got != want {
		t.Errorf("o campo da descrição tem maxlength=%q, e o teto do servidor é %s: o navegador deixa digitar o que a gravação recusa", got, want)
	}
}

func TestTheJoinCardDoesNotSendWithoutAHero(t *testing.T) {
	s := newTestServer(t)
	visitor := seedUser(t, s, "visitante@t20.local")
	seedCharacter(t, s, visitor, "Yrla")
	doc := parsedPage(t, pedeNaCronica(t, s, visitor, http.MethodGet, "/campanhas/entrar", ""))

	heroes := elementsWhere(doc, func(n *html.Node) bool { return n.Data == "input" && attr(n, "name") == "characterId" })
	// O CONTROLE: a carta oferece o herói. Sem ele, "todo rádio é obrigatório" seria verdade sobre zero rádios.
	if len(heroes) == 0 {
		t.Fatal("a carta de convite não oferece o herói de quem visita")
	}
	for _, hero := range heroes {
		if !hasAttr(hero, "required") {
			t.Errorf("o herói %s não é obrigatório: o navegador deixa entrar na mesa sem escolher quem senta", attr(hero, "value"))
		}
	}
}

func TestTheCampaignSectionIsAnAddress(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	id := seedCampanha(t, s, owner, "Mesa", "")
	doc := parsedPage(t, pedeNaCronica(t, s, owner, http.MethodGet, fmt.Sprintf("/campanhas/%d?tab=membros", id), ""))

	current := elementsWhere(doc, func(n *html.Node) bool { return attr(n, "aria-current") == "page" })
	if len(current) != 1 || strings.TrimSpace(textOf(current[0])) != "Membros" {
		t.Errorf("o endereço ?tab=membros marcou %d seção(ões) como atual, e tinha de ser só Membros", len(current))
	}
	// A seção é um LINK, e não um botão que troca o miolo: é o que a põe no histórico e a faz sobreviver ao
	// link colado.
	want := fmt.Sprintf("/campanhas/%d?tab=sessoes", id)
	links := elementsWhere(doc, func(n *html.Node) bool {
		return n.Data == "a" && attr(n, "href") == want && strings.TrimSpace(textOf(n)) == "Sessões"
	})
	if len(links) == 0 {
		t.Errorf("a seção Sessões não é um link para %s", want)
	}
}

// O interruptor das regras opcionais é a única ação da crônica que não navega: o gesto responde um REMENDO com
// o interruptor no estado novo, e quem está lendo a lista não perde o lugar.
func TestTheRuleSwitchAnswersWithItselfPatched(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	id := seedCampanha(t, s, owner, "Mesa", "")
	route := fmt.Sprintf("/campanhas/%d/regras/carga", id)
	switchIn := func(rec *httptest.ResponseRecorder) *html.Node {
		t.Helper()
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
			t.Fatalf("o interruptor respondeu %q: o gesto navegou em vez de remendar", ct)
		}
		doc, err := html.Parse(strings.NewReader(frameMarkup(rec.Body.String())))
		if err != nil {
			t.Fatalf("o remendo não se lê: %v", err)
		}
		key := findNode(doc, "aria-label", "Limites de carga")
		if key == nil {
			t.Fatal("o remendo não trouxe o interruptor dos Limites de carga")
		}
		return key
	}

	if hasAttr(switchIn(pedeNaCronica(t, s, owner, http.MethodPost, route, "")), "checked") {
		t.Error("desligada, a regra voltou marcada no remendo")
	}
	if !hasAttr(switchIn(pedeNaCronica(t, s, owner, http.MethodPost, route, "")), "checked") {
		t.Error("religada, a regra voltou desmarcada no remendo")
	}
}
