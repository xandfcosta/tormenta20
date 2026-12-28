package master

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// O NOME DO ITEM ABRE O LIVRO NA PÁGINA dele, em todo catálogo.
//
// O resumo do cartão não é o texto do livro, e o selo "p289 ↗" que abre o livro é um
// alvo pequeno no canto. O nome é o que o olho e o dedo procuram — e ele leva ao MESMO
// lugar que o selo, porque dois endereços para o mesmo verbete divergem no primeiro
// ajuste de um deles.
//
// A varredura é por `collectionCatalogs`, então o catálogo que entrar amanhã já nasce
// medido. Cartão sem selo (o catálogo não sabe a página) não tem para onde levar, e
// fica de fora da conta.
func TestEveryCatalogCardNameOpensTheBookAtItsPage(t *testing.T) {
	for _, catalog := range collectionCatalogs {
		aba := catalog.Stop
		doc, err := html.Parse(strings.NewReader(pedeNaCenaComLivro(t, "/mestre/"+aba.Slug).Body.String()))
		if err != nil {
			t.Fatalf("o HTML de %s não se lê: %v", aba.Slug, err)
		}
		measured := 0
		for _, card := range nodesWithClass(doc, "ds-entry-card") {
			seal := firstAnchorIn(firstWithClass(card, "ds-entry-page"))
			if seal == "" {
				continue
			}
			measured++
			name := firstWithClass(card, "ds-entry-title")
			if got := firstAnchorIn(name); got != seal {
				t.Errorf("%s: o nome %q leva a %q, e o selo da página a %q — o nome tem de abrir o livro onde o selo abre",
					aba.Label, textoDe(name), got, seal)
			}
		}
		// O DENOMINADOR: sem ele, uma aba cujos cartões perderam o selo passaria calada.
		if measured == 0 {
			t.Errorf("%s: nenhum cartão com o selo da página — a varredura não mediu nada", aba.Label)
		}
	}

	// O CONTROLE pelo outro lado da porta: sem o PDF servido, o nome é texto, e não um
	// elo para um livro que não existe.
	doc, err := html.Parse(strings.NewReader(pedeNaCena(t, "/mestre/poderes").Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	cards := nodesWithClass(doc, "ds-entry-card")
	if len(cards) == 0 {
		t.Fatal("sem livro, a aba de Poderes não desenhou cartão nenhum")
	}
	if got := firstAnchorIn(firstWithClass(cards[0], "ds-entry-title")); got != "" {
		t.Errorf("sem LIVRO_PDF o nome do poder virou elo para %q", got)
	}
	// E a página continua ESCRITA: o mestre com o livro de papel usa o número.
	without := pedeNaCena(t, "/mestre/condicoes").Body.String()
	if strings.Contains(without, "/livro/ler") || !strings.Contains(without, "p394") {
		t.Error("sem LIVRO_PDF, a aba das Condições tem de escrever a página (p394) e não linkar o livro")
	}
}

// nodesWithClass são os elementos que têm `class` como uma das classes.
func nodesWithClass(n *html.Node, class string) []*html.Node {
	var found []*html.Node
	percorre(n, func(x *html.Node) {
		if x.Type == html.ElementNode && hasClass(x, class) {
			found = append(found, x)
		}
	})
	return found
}

func firstWithClass(n *html.Node, class string) *html.Node {
	if all := nodesWithClass(n, class); len(all) > 0 {
		return all[0]
	}
	return nil
}

func hasClass(n *html.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" {
			for _, c := range strings.Fields(a.Val) {
				if c == class {
					return true
				}
			}
		}
	}
	return false
}

// firstAnchorIn é o `href` do primeiro `<a>` dentro do nó, ou vazio.
func firstAnchorIn(n *html.Node) string {
	if n == nil {
		return ""
	}
	if n.Type == html.ElementNode && n.Data == "a" {
		for _, a := range n.Attr {
			if a.Key == "href" {
				return a.Val
			}
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if href := firstAnchorIn(c); href != "" {
			return href
		}
	}
	return ""
}
