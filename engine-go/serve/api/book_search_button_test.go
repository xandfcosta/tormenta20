package api

import (
	"net/http"
	"sort"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TODA BARRA DO TOPO ABRE A BUSCA DO LIVRO.
//
// O ⌃K não existe no celular: sem o botão, quem joga pelo telefone não tem como chegar ao buscador. O botão
// mora na barra da casca densa e nas barras de outra forma que as cenas desenham — por isso a varredura é pelo
// REGISTRO de aparência, e não pela lista de barras que alguém lembrou de escrever.
//
// A barra é a PRIMEIRA `<header>` da página. O botão se reconhece pelo nome acessível, que é o que o leitor
// de tela diz e o que o e2e procura.

// scenesWithoutBookSearch é a CATRACA: cenas sem o botão, cada uma com o porquê. Ela só encolhe.
var scenesWithoutBookSearch = map[string]string{
	"door":   "a porta não tem sessão, e o buscador não existe nela",
	"reader": "o leitor depende do PDF do livro, que a suíte não tem",
}

const bookSearchLabel = "Buscar no livro"

// isBookSearchButton reconhece a lupa pelo nome acessível.
func isBookSearchButton(n *html.Node) bool {
	return n.Data == "button" && attr(n, "aria-label") == bookSearchLabel
}

func TestEverySceneTopBarOpensTheBookSearch(t *testing.T) {
	var failures []string
	measured := 0
	for _, page := range renderTheRegistry(t) {
		scene, visit := page.scene, page.visit
		where := scene + " (" + visit.Address + ", sessão " + visit.Session + ")"
		if _, exempt := scenesWithoutBookSearch[scene]; exempt {
			if firstWhere(page.doc, isBookSearchButton) != nil {
				failures = append(failures, where+" passou a ter o botão da busca do livro: tire-a de scenesWithoutBookSearch")
			}
			continue
		}
		if !page.drewTheScene() {
			failures = append(failures, where+" não desenhou a cena: respondeu "+http.StatusText(page.rec.Code))
			continue
		}
		measured++
		if findNode(page.doc, "id", "finder") == nil {
			failures = append(failures, where+" não tem o buscador (#finder) que o botão abre")
		}
		// A barra do topo é a primeira `<header>` da página.
		bar := firstWhere(page.doc, func(n *html.Node) bool { return n.Data == "header" })
		switch {
		case bar == nil:
			failures = append(failures, where+" não tem barra do topo (<header>) onde pôr o botão da busca do livro")
		case firstWhere(bar, isBookSearchButton) == nil:
			failures = append(failures, where+": a barra do topo não tem o botão \""+bookSearchLabel+"\"; ponha o ui.BookSearchButton nela")
		}
	}
	// O DENOMINADOR: registro trocado de formato ou semente que não chegou fazem a lista de falhas vazia.
	if measured < 10 {
		t.Fatalf("mediu %d visitas com cena desenhada, e são mais de dez: o registro ou a semente não chegaram", measured)
	}
	sort.Strings(failures)
	if len(failures) > 0 {
		t.Errorf("a busca do livro falta em %d visita(s):\n  %s", len(failures), strings.Join(failures, "\n  "))
	}
}
