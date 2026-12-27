package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

// Autorização pelo roteador DE VERDADE, com uma sessão assinada DE VERDADE.
//
// Os outros testes HTTP deste pacote montam o próprio roteador e injetam o
// usuário na mão, então o `requireAuth` nunca executa neles. Estes passam pelo
// `s.Router()`, com o middleware, a tabela de rotas e o handler no caminho: uma
// rota registrada fora do grupo protegido, ou um handler que esquece o ajudante
// de autorização, reprova aqui.

// authed emite um JWT de verdade para o usuário e manda o pedido como ele
// mandaria.
func authed(t *testing.T, s *Server, UserID int64, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	user, err := s.fixtureWrites().ActiveUserByID(context.Background(), UserID)
	if err != nil {
		t.Fatalf("usuário %d não existe: %v", UserID, err)
	}
	token, err := s.accountReads().SignSession(user)
	if err != nil {
		t.Fatalf("assinar token: %v", err)
	}
	return sendRaw(t, s, method, path, body, "Bearer "+token)
}

// anon manda o pedido sem credencial nenhuma.
func anon(t *testing.T, s *Server, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	return sendRaw(t, s, method, path, "", "")
}

func sendRaw(t *testing.T, s *Server, method, path, body, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	return rec
}

func TestRequireAuthRejectsMissingAndBrokenCredentials(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	campaign := seedCampaign(t, s, owner)
	path := "/campanhas/" + id64(campaign)

	t.Run("sem credencial nenhuma", func(t *testing.T) {
		if rec := anon(t, s, http.MethodGet, path); rec.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401 sem token, veio %d", rec.Code)
		}
	})

	t.Run("Bearer malformado", func(t *testing.T) {
		rec := sendRaw(t, s, http.MethodGet, path, "", "Bearer não-é-um-jwt")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401 com token inválido, veio %d", rec.Code)
		}
	})

	// A regra do `account_middleware.go` existe de propósito: um token que
	// sobrevive ao dono não pode autenticar.
	t.Run("JWT válido de usuário deletado", func(t *testing.T) {
		ghost := seedUser(t, s, "fantasma@t20.local")
		user, err := s.fixtureWrites().ActiveUserByID(context.Background(), ghost)
		if err != nil {
			t.Fatalf("carregar usuário: %v", err)
		}
		token, err := s.accountReads().SignSession(user)
		if err != nil {
			t.Fatalf("assinar: %v", err)
		}
		// Pelo apagar da administração, que marca a conta e não a tira do banco.
		admin := seedUser(t, s, "admin-do-fantasma@t20.local")
		if _, err := s.accountCommands().Delete(context.Background(), admin, ghost); err != nil {
			t.Fatalf("apagar a conta: %v", err)
		}

		rec := sendRaw(t, s, http.MethodGet, path, "", "Bearer "+token)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("esperado 401 para usuário deletado, veio %d (%s)", rec.Code, rec.Body.String())
		}
	})
}

// TODA rota da API JSON responde 401 sem credencial: a varredura é do roteador, para a rota nova registrada fora do
// `requireAuth` reprovar aqui. O `/health` é anônimo por desenho: quem bate nele é o CI e um monitor externo.
func TestProtectedRoutesRejectAnonymous(t *testing.T) {
	s := newTestServer(t)
	routes, ok := s.Router().(chi.Routes)
	if !ok {
		t.Fatalf("a API JSON deixou de ser um chi.Routes (%T): não há rota a percorrer", s.Router())
	}
	parameter := regexp.MustCompile(`\{[^}]+\}`)
	visited := 0
	err := chi.Walk(routes, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if route == "/health" {
			return nil
		}
		visited++
		if rec := anon(t, s, method, parameter.ReplaceAllString(route, "1")); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: esperado 401 anônimo, veio %d", method, route, rec.Code)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("percorrer a API JSON: %v", err)
	}
	if visited == 0 {
		t.Fatal("a varredura não achou rota protegida nenhuma: o caso não mediu nada")
	}
}

// A ÚNICA escrita de ficha que sobrou na API responde 403 para um estranho.
//
// A VARREDURA das escritas de ficha é o `TestNoSheetWriteAcceptsAStranger`, no
// roteador das cenas — mas ela filtra por `/personagens/{id}/` e não alcança esta
// rota, que atende em `/characters`. Uma rota só, então enumerar aqui não é
// remendo: é o conjunto inteiro.
func TestTheSurvivingCharacterWriteRejectsAStranger(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	stranger := seedUser(t, s, "estranho@t20.local")
	sheet := seedCharacter(t, s, owner, "Herói Alheio")

	rec := authed(t, s, stranger, http.MethodPatch, "/personagens/"+id64(sheet)+"/conditions",
		`{"activeConditions":["caido"]}`)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("um estranho recebeu %d ao mexer na ficha dos outros, esperado 403 (%s)",
			rec.Code, rec.Body.String())
	}
}

func id64(v int64) string {
	return strconv.FormatInt(v, 10)
}
