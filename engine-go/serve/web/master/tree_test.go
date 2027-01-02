package master

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"t20engine/serve/web/ui"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// A ÁRVORE QUE O NAVEGADOR MONTA, e não a string que o servidor escreveu.
//
// A marcação é STRING montada no servidor, e não há compilador olhando: o
// `templ` confere se as tags fecham, não o modelo de conteúdo delas. O parser do
// navegador conserta o aninhamento inválido em silêncio, e ninguém escreve nada
// em lugar nenhum — foi assim que 24 parágrafos vazios atravessaram compilador,
// typecheck e guarda de contraste.
//
// A barreira se constrói com o `x/net/html`, que implementa o MESMO algoritmo de
// correção do navegador: se a árvore que ele monta não é a que o template
// descreve, o navegador também vai discordar.
//
// Ele mede o RESULTADO de qualquer cena, e não um componente.

// renderedScenes são as cenas que este guarda visita: a página inteira de cada parada do trilho do mestre, e as
// duas que só têm o que medir com conteúdo dentro.
func renderedScenes(t *testing.T) map[string]string {
	t.Helper()
	outside := map[string]string{}
	for _, stop := range railStops {
		outside[stop.Slug] = pedeNaCena(t, "/mestre/"+stop.Slug).Body.String()
	}
	builds := func(name string, render func() (string, error)) {
		html, err := render()
		if err != nil {
			t.Fatalf("renderizar %s: %v", name, err)
		}
		outside[name] = html
	}

	ctx := context.Background()
	builds("encontros, com linha", func() (string, error) {
		v := loadEncounters(3, 4, []encounterRow{{ID: "ogro", Count: 2}}, "ogro")
		return ui.RenderFragment(ctx, encountersScene(v))
	})
	builds("improviso, com histórico", func() (string, error) {
		v := loadImprov(improvView{
			Rooms: 14,
			Rolls: tableRolls{ruinTable.Signal: {{Roll: 4, Text: "Vazia"}, {Roll: 2, Text: "Vazia"}}},
		})
		return ui.RenderFragment(ctx, improvScene(v))
	})
	return outside
}

// O sinal é o PARÁGRAFO VAZIO: quando o parser encontra conteúdo de fluxo
// dentro de um `<p>`, ele fecha o parágrafo antes do intruso e o hoista — e
// sobra uma casca sem texto que o template nunca pediu. Um `<p>` deliberadamente
// vazio não existe em nenhuma cena da casa; se um dia existir, ele terá de
// ganhar uma exceção nomeada aqui, e essa conversa é melhor que o silêncio.
//
// Provado VERMELHO pondo um `<h4>` dentro de um `<p>`: acusou o bestiário com 24
// parágrafos vazios. Vale também para o `<p>` que tinha texto antes do cabeçalho: o `</p>` que sobra abre um
// parágrafo vazio, pela norma do HTML.
func TestTheBrowserDoesNotHaveToFixTheMarkup(t *testing.T) {
	scenes := renderedScenes(t)
	if len(scenes) == 0 {
		t.Fatal("nenhuma cena foi montada: o guarda não visitaria nada e o verde não valeria")
	}
	for name, marking := range scenes {
		t.Run(name, func(t *testing.T) {
			root, err := html.Parse(strings.NewReader(marking))
			if err != nil {
				t.Fatalf("o parser recusou a marcação: %v", err)
			}
			empty := parágrafosVazios(root)
			if len(empty) > 0 {
				t.Errorf("%d parágrafo(s) vazio(s) na árvore de %s — o navegador CONSERTOU "+
					"aninhamento inválido, expulsando conteúdo de fluxo de dentro de um `<p>` "+
					"e deixando a casca para trás. A classe do parágrafo não alcança mais o "+
					"conteúdo, e nenhum guarda de contraste vê isso porque casca vazia não "+
					"tem texto para medir.", len(empty), name)
			}
		})
	}
}

func parágrafosVazios(root *html.Node) []*html.Node {
	var outside []*html.Node
	percorre(root, func(n *html.Node) {
		if n.Type == html.ElementNode && n.DataAtom == atom.P && textoDe(n) == "" && n.FirstChild == nil {
			outside = append(outside, n)
		}
	})
	return outside
}

func percorre(n *html.Node, f func(*html.Node)) {
	f(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		percorre(c, f)
	}
}

func textoDe(n *html.Node) string {
	var b bytes.Buffer
	percorre(n, func(x *html.Node) {
		if x.Type == html.TextNode {
			b.WriteString(x.Data)
		}
	})
	return strings.TrimSpace(b.String())
}
