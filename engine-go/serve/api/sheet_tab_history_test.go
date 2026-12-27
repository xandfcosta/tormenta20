package api

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	xhtml "golang.org/x/net/html"
)

// O HISTÓRICO DA ABA É DO SERVIDOR (ALE-637). A aba continua trocando só a cena, por morph; o endereço
// quem troca é a resposta (`sse.ReplaceURL`), e o cliente não escreve no histórico. O F5 abre a aba certa,
// e o voltar sai da ficha (decisão do dono).

// datastarTabGet é o `@get` que o toque numa aba manda, e o corpo da resposta.
func datastarTabGet(t *testing.T, f sceneFixture, path string) string {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+f.token(t, f.player))
	req.Header.Set("Datastar-Request", "true")
	rec := httptest.NewRecorder()
	f.s.WebRouter().ServeHTTP(rec, req)
	return html.UnescapeString(rec.Body.String())
}

func TestTheTabResponseReplacesTheAddress(t *testing.T) {
	f := newSceneFixture(t)
	body := datastarTabGet(t, f, fmt.Sprintf("/personagens/%d?tab=combat&datastar=%%7B%%7D", f.charID))
	want := fmt.Sprintf(`history.replaceState({}, "", "/personagens/%d?tab=combat")`, f.charID)
	if !strings.Contains(body, want) {
		t.Errorf("a resposta da aba não troca o endereço para a aba pedida; esperava %s", want)
	}
}

func TestTheTabInsideTheTableKeepsTheSessionAddress(t *testing.T) {
	f := newSceneFixture(t)
	body := datastarTabGet(t, f, fmt.Sprintf("/personagens/%d?tab=combat&embutida=1", f.charID))
	if strings.Contains(body, "replaceState") {
		t.Error("a ficha dentro da Mesa trocou o endereço, que é o da sessão")
	}
}

// O toque na aba pede só a CENA dela. Sem o `@get` o elo navegaria: a página inteira recarregaria, e o voltar passaria
// por cada aba em vez de sair da ficha.
func TestTheTabLinkAsksOnlyForTheScene(t *testing.T) {
	f := newSceneFixture(t)
	page, err := xhtml.Parse(strings.NewReader(spellScreen(t, f, f.charID)))
	if err != nil {
		t.Fatalf("ler a ficha: %v", err)
	}
	// As duas navegações de abas: a do desktop e a barra de baixo do celular.
	navigations := findAll(page, "aria-label", "Seções da ficha")
	if len(navigations) != 2 {
		t.Fatalf("a ficha desenhou %d navegações de abas, e são a do desktop e a do celular", len(navigations))
	}
	for _, navigation := range navigations {
		tabs := elementsWhere(navigation, func(n *xhtml.Node) bool { return n.Data == "a" })
		if len(tabs) < 5 {
			t.Fatalf("uma navegação da ficha tem %d abas, e a menor tem cinco", len(tabs))
		}
		for _, tab := range tabs {
			if !strings.Contains(attr(tab, "data-on:click"), "@get(el.href)") {
				t.Errorf("a aba %s não troca só a cena: o toque navega", attr(tab, "href"))
			}
		}
	}
}

// O "MAIS SEÇÕES" do celular troca só a cena, como as abas, e se fecha: o remendo preserva o diálogo aberto.
func TestTheMoreSectionsLinksSwitchLikeTheTabs(t *testing.T) {
	f := newSceneFixture(t)
	page, err := xhtml.Parse(strings.NewReader(spellScreen(t, f, f.charID)))
	if err != nil {
		t.Fatalf("ler a ficha: %v", err)
	}
	more := findNode(page, "id", "sheet-more")
	if more == nil {
		t.Fatal("a ficha não tem o Mais seções")
	}
	links := elementsWhere(more, func(n *xhtml.Node) bool { return n.Data == "a" })
	if len(links) == 0 {
		t.Fatal("o Mais seções não tem seção nenhuma")
	}
	for _, link := range links {
		gesture := attr(link, "data-on:click")
		if !strings.Contains(gesture, "@get(el.href)") {
			t.Errorf("%s navega em vez de trocar só a cena", attr(link, "href"))
		}
		if !strings.Contains(gesture, "close()") {
			t.Errorf("%s troca a cena e deixa o diálogo aberto por cima", attr(link, "href"))
		}
	}
}
