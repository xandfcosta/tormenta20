package api

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// O LEITOR DE HTML dos testes do pacote: um percurso só, e as consultas que os testes fazem com nome.
//
// As consultas ficam com nome, e não viram predicado escrito em cada chamador, porque `findNode` é chamado
// em quase todo arquivo de cena: o nome é o que se lê no teste. O que não se repete é o PERCURSO, que antes
// existia numa cópia por arquivo. Leitor de DOMÍNIO (a fila, o diálogo do item) mora no arquivo do assunto.

// walkNodes visita `n` e os descendentes na ordem do documento, até `visit` devolver false.
func walkNodes(n *html.Node, visit func(*html.Node) bool) bool {
	if n == nil {
		return true
	}
	if !visit(n) {
		return false
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if !walkNodes(c, visit) {
			return false
		}
	}
	return true
}

// elementsWhere devolve todo elemento que satisfaz `match`, na ordem do documento.
func elementsWhere(n *html.Node, match func(*html.Node) bool) []*html.Node {
	found := []*html.Node{}
	walkNodes(n, func(node *html.Node) bool {
		if node.Type == html.ElementNode && match(node) {
			found = append(found, node)
		}
		return true
	})
	return found
}

// firstWhere devolve o primeiro elemento que satisfaz `match`, ou nil.
func firstWhere(n *html.Node, match func(*html.Node) bool) *html.Node {
	var found *html.Node
	walkNodes(n, func(node *html.Node) bool {
		if node.Type == html.ElementNode && match(node) {
			found = node
			return false
		}
		return true
	})
	return found
}

// parsedPage lê a resposta como documento, e reprova se ela não veio 200.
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

func attr(n *html.Node, name string) string {
	for _, a := range n.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == key })
}

// findNode acha o primeiro elemento com o atributo igual ao valor.
func findNode(n *html.Node, key, value string) *html.Node {
	return firstWhere(n, func(node *html.Node) bool { return attr(node, key) == value })
}

// findAll devolve todo elemento com o atributo igual ao valor.
func findAll(n *html.Node, key, value string) []*html.Node {
	return elementsWhere(n, func(node *html.Node) bool { return attr(node, key) == value })
}

// nodesWithClassToken são os elementos sob `n` que têm `token` entre as classes — por TOKEN, porque a
// linha é `ds-row ds-step-row` e casar a string inteira deixaria de ver a variante.
func nodesWithClassToken(n *html.Node, token string) []*html.Node {
	return elementsWhere(n, func(node *html.Node) bool {
		return slices.Contains(strings.Fields(attr(node, "class")), token)
	})
}

// findNodeWithText acha o primeiro nó de uma classe que contém o texto.
func findNodeWithText(n *html.Node, token, text string) *html.Node {
	for _, node := range nodesWithClassToken(n, token) {
		if strings.Contains(textOf(node), text) {
			return node
		}
	}
	return nil
}

func dialogsIn(n *html.Node) []*html.Node {
	return elementsWhere(n, func(node *html.Node) bool { return node.Data == "dialog" })
}

func alertsIn(n *html.Node) []*html.Node {
	return elementsWhere(n, func(node *html.Node) bool { return attr(node, "role") == "alert" })
}

func firstElementChild(n *html.Node) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			return c
		}
	}
	return nil
}

// textOf é o texto de `n` e dos descendentes, colado como está no HTML.
func textOf(n *html.Node) string {
	var b strings.Builder
	walkNodes(n, func(node *html.Node) bool {
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
		}
		return true
	})
	return b.String()
}

// spacedText é o texto do nó com o espaço achatado, como a tela o mostra.
func spacedText(n *html.Node) string {
	return strings.Join(strings.Fields(textOf(n)), " ")
}
