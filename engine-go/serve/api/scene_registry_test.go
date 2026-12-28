package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"t20engine/serve/web"
	"t20engine/serve/web/sheetui"
)

// registryPage é uma visita do registro de aparência já respondida pelo roteador, sobre a semente.
type registryPage struct {
	scene string
	visit web.AppearanceVisit
	rec   *httptest.ResponseRecorder
	doc   *html.Node
}

// drewTheScene diz se a visita desenhou a cena. É o CONTROLE dos guardas que varrem o registro: sem ele, "a
// cena não tem X" seria verdade sobre um 404 ou um redirecionamento, e a mensagem mandaria procurar no
// arquivo errado.
func (p registryPage) drewTheScene() bool {
	return p.rec.Code == http.StatusOK && strings.Contains(p.rec.Body.String(), `data-slot="scene-shell"`)
}

// renderTheRegistry abre cada visita do registro (`serve/web/appearance_scenes.json`) com a sessão que ela
// pede, sobre a semente — os endereços do registro apontam para ela, como no e2e. O registro é mantido
// completo por um guarda da `convention`, então a cena que nascer amanhã entra nos guardas que usam isto
// sem ninguém escrever linha.
func renderTheRegistry(t *testing.T) []registryPage {
	t.Helper()
	s := newTestServer(t, "mestre@t20.local")
	applySeedFile(t, s)
	registry, err := web.AppearanceScenes()
	if err != nil {
		t.Fatal(err)
	}
	tokens := map[string]string{}
	for session, email := range map[string]string{"gm": "mestre@t20.local", "player": "jogador@t20.local"} {
		user, err := s.fixtureWrites().ActiveUserByEmail(context.Background(), email)
		if err != nil {
			t.Fatalf("a semente não tem %s, a sessão %q do registro: %v", email, session, err)
		}
		if tokens[session], err = s.accountReads().SignSession(user); err != nil {
			t.Fatalf("assinar a sessão %q: %v", session, err)
		}
	}
	var pages []registryPage
	for scene, entry := range registry {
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
			pages = append(pages, registryPage{scene: scene, visit: visit, rec: rec, doc: doc})
		}
	}
	return pages
}

// TODA SEÇÃO DA FICHA está no registro: quem mede contraste, largura e foco no navegador só abre o que está nele, e
// a seção que nascesse sem visita ficaria sem medida nenhuma.
func TestEverySheetSectionIsInTheSceneRegistry(t *testing.T) {
	registry, err := web.AppearanceScenes()
	if err != nil {
		t.Fatal(err)
	}
	visited := map[string]bool{}
	for _, visit := range registry["sheetui"].Visits {
		address, err := url.Parse(visit.Address)
		if err != nil {
			t.Fatalf("o registro tem um endereço que não se lê, %q: %v", visit.Address, err)
		}
		visited[address.Query().Get("tab")] = true
	}
	for _, section := range sheetui.Tabs() {
		if !visited[section.Value] {
			t.Errorf("a seção %s não está no registro: acrescente \"/personagens/1?tab=%s\" a "+
				"serve/web/appearance_scenes.json", section.Label, section.Value)
		}
	}
}
