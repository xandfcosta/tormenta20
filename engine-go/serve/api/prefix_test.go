package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TUDO O QUE O PROCESSO ATENDE sai de um roteador só.
//
// Este caso era IMPOSSÍVEL de escrever antes: as quatro rotas abaixo moravam num
// roteador da biblioteca padrão montado no `cmd/api`, e nenhum teste deste
// pacote alcançava aquele mux — a raiz de composição do binário não tinha teste
// nenhum, que é o que permite uma rota sumir na montagem sem ninguém ver.
//
// Ele afirma ROTEAMENTO e não conteúdo: o que importa é o roteador conhecer o
// caminho. Por isso o alvo protegido é medido por "não é 404" — 401 é a resposta
// certa de uma rota que existe e exige sessão, e foi ela que provou o `Mount`
// do `/api` funcionando com o prefixo removido.
func TestTheProcessServesEverythingFromOneRouter(t *testing.T) {
	router := newTestServer(t).WebRouter()

	for _, tc := range []struct {
		target string
		want   int
		reason string
	}{
		{"/health", http.StatusOK, "o CI e um monitor externo perguntam na RAIZ"},
		{"/api/health", http.StatusOK, "a mesma saúde sob o prefixo da API"},
		{"/favicon.svg", http.StatusOK, "o layout pede o ícone por caminho absoluto"},
		{"/fonts/atkinson-hyperlegible-next.woff2", http.StatusOK, "a folha pede a fonte por caminho absoluto"},
		{"/static/app.css", http.StatusOK, "a folha e o bundle do Datastar são anônimos"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.target, nil))
		if rec.Code != tc.want {
			t.Errorf("%s respondeu %d, quero %d — %s", tc.target, rec.Code, tc.want, tc.reason)
		}
	}

	// A API sob `/api`, com o prefixo TIRADO pelo `Mount`: se ele não tirasse, o
	// handler receberia `/api/campanhas` e devolveria 404 em vez de 401.
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/campanhas", nil))
	if rec.Code == http.StatusNotFound {
		t.Error("/api/campanhas respondeu 404: o `Mount` não está tirando o prefixo, e a API inteira está fora do ar")
	}
}
