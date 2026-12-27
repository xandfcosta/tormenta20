package api

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// A COMPOSIÇÃO DO BUSCADOR.
//
// Os casos da REGRA moram em `web/finder`, com as funções puras de
// ranqueamento. Este fica aqui porque precisa do servidor montado: a cena com
// sessão desenha a caixa, e a rota lê o termo do SINAL do Datastar. Que a porta
// não a desenha é do `TestTheDoorPutsNothingInADatastarSignal`.
//
// O endereço é escrito à mão. A constante dele é interna à cena e inalcançável
// daqui — o que é sorte, porque importar o valor de quem está sendo testado faz
// o teste andar junto com o defeito.
const finderAddress = "/buscador"

// O caminho que o navegador usa de verdade.
//
// Pelo SINAL e não por `?busca=`: é assim que o `@get` do Datastar manda o que
// foi digitado, e a URL é só o caminho de quem abre o endereço à mão. Um guarda
// que só medisse a URL passaria verde com o sinal quebrado.
func TestTheFinderRouteReadsTheSignal(t *testing.T) {
	s := newTestServer(t)
	eu := seedUser(t, s, "mestre@t20.local")

	if scene := pedeNoMestre(t, s, eu, "GET", "/mestre/bestiario", "").Body.String(); !strings.Contains(scene, `id="finder"`) {
		t.Error("a cena com sessão não desenha a caixa do buscador")
	}

	body := askTheFinder(t, s, eu, `{"finder":"abalado"}`)
	if !strings.Contains(body, "datastar-patch-elements") {
		t.Fatal("a rota não devolveu remendo nenhum — o resto do guarda mediria a resposta errada")
	}
	if !strings.Contains(body, "Abalado") {
		t.Error("o remendo não traz a condição buscada")
	}
	if !strings.Contains(body, `id="finder-found"`) {
		t.Error("o remendo não traz o id que ele substitui — o Datastar não teria onde aplicá-lo")
	}
}

func askTheFinder(t *testing.T, s *Server, userID int64, signals string) string {
	t.Helper()
	u, err := s.fixtureWrites().ActiveUserByID(t.Context(), userID)
	if err != nil {
		t.Fatalf("usuário: %v", err)
	}
	token, err := s.accountReads().SignSession(u)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, finderAddress+"?datastar="+url.QueryEscape(signals), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("datastar-request", "true")
	rec := httptest.NewRecorder()
	s.WebRouter().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("o buscador respondeu %d", rec.Code)
	}
	return rec.Body.String()
}
