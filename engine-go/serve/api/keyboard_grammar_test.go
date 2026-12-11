package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// TODA CENA DO REGISTRO DECLARA A GRAMÁTICA DE TECLADO DA CASA.
//
// O `scene.js` carrega o driver de teclado em toda página, e o defeito é a cena que não declara nenhuma
// `data-nav-region`: o motor no ar sem nada para dirigir. Região SEM item focável é pior que região
// nenhuma: o driver entra nela e o foco some.
//
// O terreno é o REGISTRO de aparência (`serve/web/appearance_scenes.json`), que um guarda da `convention`
// mantém completo — então a cena que nascer amanhã entra aqui sem ninguém escrever linha. Sobre a semente,
// porque os endereços do registro apontam para ela (o e2e roda sobre o mesmo `seed.sql`).
//
// O que este guarda NÃO mede é a ÁREA: o driver só dirige região que tem caixa, e uma região escondida por
// CSS passa aqui. Isto morava no e2e por essa razão, e desceu por decisão do dono — onze navegações
// custavam ~8 s para perguntar, quase sempre, uma coisa que o HTML responde.

// scenesWithoutKeyboardGrammar é a CATRACA: cenas que ainda não declaram região. Ela só encolhe — a cena
// que passar a declarar reprova até sair daqui, para a lista não guardar dívida que já foi paga.
var scenesWithoutKeyboardGrammar = map[string]string{
	"door":     "a porta (entrar e criar conta) é um formulário só",
	"reader":   "o leitor depende do PDF do livro, que a suíte não tem",
	"sheetui":  "a ficha navega pela barra de seções",
	"specimen": "o mostruário do sistema de desenho",
	"table":    "a Mesa navega pela barra de superfícies",
}

// focusableInRegion é o que o driver conta como item, o mesmo seletor do `scene-nav.ts`.
func focusableInRegion(n *html.Node) bool {
	if n.Type != html.ElementNode {
		return false
	}
	switch {
	case n.Data == "a" && hasAttr(n, "href"),
		n.Data == "button" && !hasAttr(n, "disabled"),
		hasAttr(n, "tabindex") && attr(n, "tabindex") != "-1",
		hasAttr(n, "data-nav-item"):
		return true
	}
	return false
}

func hasAttr(n *html.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Key == key })
}

// navRegions devolve cada região declarada, e quantos itens focáveis ela tem. Região dentro de um `hidden`
// não conta: o navegador não a desenha.
func navRegions(doc *html.Node) map[string]int {
	regions := map[string]int{}
	var walk func(n *html.Node, region string)
	walk = func(n *html.Node, region string) {
		if n.Type == html.ElementNode && hasAttr(n, "hidden") {
			return
		}
		if name := attr(n, "data-nav-region"); n.Type == html.ElementNode && name != "" {
			region = name
			regions[region] += 0
		} else if region != "" && focusableInRegion(n) {
			regions[region]++
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, region)
		}
	}
	walk(doc, "")
	return regions
}

func TestEverySceneDeclaresTheKeyboardGrammar(t *testing.T) {
	s := newTestServer(t, "mestre@t20.local")
	applySeedFile(t, s)

	raw, err := os.ReadFile("../web/appearance_scenes.json")
	if err != nil {
		t.Fatalf("ler o registro de cenas: %v", err)
	}
	var registry map[string]struct {
		Visits []struct{ Address, Session string } `json:"visits"`
	}
	if err := json.Unmarshal(raw, &registry); err != nil {
		t.Fatalf("o registro de cenas não é o JSON esperado ({cena: {visits: [{address, session}]}}): %v", err)
	}
	tokens := map[string]string{}
	for session, email := range map[string]string{"gm": "mestre@t20.local", "player": "jogador@t20.local"} {
		user, err := s.queries.GetUserByEmail(context.Background(), email)
		if err != nil {
			t.Fatalf("a semente não tem %s, a sessão %q do registro: %v", email, session, err)
		}
		if tokens[session], err = s.accountGate().SignSession(user); err != nil {
			t.Fatalf("assinar a sessão %q: %v", session, err)
		}
	}

	var failures []string
	measured := 0
	for scene, entry := range registry {
		_, exempt := scenesWithoutKeyboardGrammar[scene]
		for _, visit := range entry.Visits {
			req := httptest.NewRequest(http.MethodGet, visit.Address, nil)
			if token, ok := tokens[visit.Session]; ok {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			rec := httptest.NewRecorder()
			s.WebRouter().ServeHTTP(rec, req)
			doc, err := html.Parse(strings.NewReader(rec.Body.String()))
			if err != nil {
				t.Fatalf("o HTML de %s não se lê: %v", visit.Address, err)
			}
			regions := navRegions(doc)
			if exempt {
				if len(regions) > 0 {
					failures = append(failures, scene+" ("+visit.Address+") passou a declarar região: tire-a de scenesWithoutKeyboardGrammar")
				}
				continue
			}
			// O CONTROLE: a cena desenhou. Sem ele "não declara região" seria verdade sobre um 404 ou um
			// redirecionamento, e a mensagem mandaria procurar no arquivo errado.
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `data-slot="scene-shell"`) {
				failures = append(failures, scene+" ("+visit.Address+", sessão "+visit.Session+") não desenhou a cena: respondeu "+http.StatusText(rec.Code))
				continue
			}
			measured++
			if len(regions) == 0 {
				failures = append(failures, scene+" ("+visit.Address+") não declara nenhuma data-nav-region: o driver de teclado carrega e não tem o que dirigir")
			}
			for name, items := range regions {
				if items == 0 {
					failures = append(failures, scene+" ("+visit.Address+"): a região \""+name+"\" não tem item focável, e o foco some ao entrar nela")
				}
			}
		}
	}
	// O DENOMINADOR: registro trocado de formato ou semente que não chegou fazem a lista de falhas vazia.
	if measured < 10 {
		t.Fatalf("mediu %d visitas com cena desenhada, e são mais de dez: o registro ou a semente não chegaram", measured)
	}
	sort.Strings(failures)
	if len(failures) > 0 {
		t.Errorf("a gramática de teclado falha em %d visita(s):\n  %s", len(failures), strings.Join(failures, "\n  "))
	}
}
