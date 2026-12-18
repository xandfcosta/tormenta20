package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"t20engine/infra/db/dbvalue"
	"t20engine/serve/web/routes"

	"golang.org/x/net/html"

	"t20engine/infra/db/sqlcgen"
)

// Os guardas do HUB.
//
// O que vale proteger aqui não é o desenho — o e2e mede contraste e o teclado,
// que são as coisas que só o navegador testemunha. É o que o servidor DECIDE:
// quem vê o quê, qual sessão o "Continuar" retoma, e que sair não é um GET.

func hubFixture(t *testing.T, admins ...string) (*Server, int64) {
	t.Helper()
	s := newTestServer(t, admins...)
	owner := seedUser(t, s, "mestre@t20.local")
	return s, owner
}

// pedeHub manda um pedido pelo WebRouter com a sessão de `userID`.
func pedeHub(t *testing.T, s *Server, userID int64, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	user, err := s.fixtureWrites().ActiveUserByID(context.Background(), userID)
	if err != nil {
		t.Fatalf("usuário: %v", err)
	}
	tok, err := s.accountReads().SignSession(user)
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	req := httptest.NewRequest(method, path, nil)
	req.AddCookie(&http.Cookie{Name: s.cfg.CookieName, Value: tok})
	rec := httptest.NewRecorder()
	s.WebRouter().ServeHTTP(rec, req)
	return rec
}

// A PARTIDA: `/` com a sessão no cookie cai no Hub, que é página do servidor
// alcançada por desvio no mux, e o "Meus heróis" leva ao elenco, que desenha.
// O clique em si é um `<a>` comum; o que pode quebrar é o destino e as duas
// páginas, e é isso que se afirma.
func TestTheHubGreetsAndItsMenuLeadsToTheCast(t *testing.T) {
	s, owner := hubFixture(t)
	heading := regexp.MustCompile(`<h1[^>]*>([^<]*)</h1>`)

	hub := pedeHub(t, s, owner, http.MethodGet, "/")
	if hub.Code != http.StatusOK {
		t.Fatalf("o Hub respondeu %d", hub.Code)
	}
	if found := heading.FindStringSubmatch(hub.Body.String()); found == nil || !strings.HasPrefix(found[1], "Olá, ") {
		t.Errorf("o Hub não cumprimenta: o <h1> é %q", found)
	}
	doc, err := html.Parse(strings.NewReader(hub.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	cast := findNode(doc, "href", "/personagens")
	if cast == nil || !strings.Contains(textOf(cast), "Meus heróis") {
		t.Fatal("o menu do Hub não leva o \"Meus heróis\" a /personagens")
	}

	list := pedeHub(t, s, owner, http.MethodGet, "/personagens")
	if found := heading.FindStringSubmatch(list.Body.String()); found == nil || found[1] != "Personagens" {
		t.Errorf("o destino do menu não desenhou o elenco: o <h1> é %q", found)
	}
}

// ── "Continuar sessão" ───────────────────────────────────────────────────────

// O CARTÃO DA SESSÃO AO VIVO só existe com partida rolando — é o "Continue"
// de um jogo, e um cartão que leva a uma sessão encerrada é pior que nenhum. Ele
// diz QUAL é a mesa, pelo nome da campanha e pelo número da sessão (ALE-525).
func TestTheHubOnlyOffersResumeWithALiveSession(t *testing.T) {
	s, owner := hubFixture(t)
	campaign := seedCampaign(t, s, owner)
	session := seedSession(t, s, campaign)

	noLive := pedeHub(t, s, owner, http.MethodGet, "/").Body.String()
	if strings.Contains(noLive, "Voltar à mesa") {
		t.Error("ofereceu voltar à mesa sem sessão ativa")
	}

	if _, err := s.fixtureWrites().StartSessionFresh(context.Background(), sqlcgen.StartSessionFreshParams{
		UpdatedAt: dbvalue.NowISO(), ID: session,
	}); err != nil {
		t.Fatalf("iniciar sessão: %v", err)
	}

	withLive := pedeHub(t, s, owner, http.MethodGet, "/").Body.String()
	if !strings.Contains(withLive, "Voltar à mesa") {
		t.Fatal("não ofereceu voltar à mesa com sessão ativa")
	}
	// "Mesa" é o nome da campanha da semente, e a sessão é a 1.
	for _, want := range []string{">Mesa<", "Sessão 1 · ao vivo agora"} {
		if !strings.Contains(withLive, want) {
			t.Errorf("o cartão da sessão ao vivo não diz %q", want)
		}
	}
	if !strings.Contains(withLive, routes.Session(campaign, session)) {
		t.Errorf("o link não aponta para a sessão viva (%s)", routes.Session(campaign, session))
	}
}

func TestTheHubDrawsNoAdminEntriesForAPlayer(t *testing.T) {
	s, _ := hubFixture(t, "mestre@t20.local")
	player := seedUser(t, s, "jogadora@t20.local")

	body := pedeHub(t, s, player, http.MethodGet, "/").Body.String()
	for _, entry := range []string{"Convidar jogador", "Administração"} {
		if strings.Contains(body, entry) {
			t.Errorf("o Hub ofereceu %q para quem não administra", entry)
		}
	}
}

// O início mostra o link aberto a quem administra, e a mais ninguém: o endereço
// abre conta, e não pode viajar na página de um jogador.
func TestTheHubShowsTheOpenLinkOnlyToAnAdmin(t *testing.T) {
	s, owner := hubFixture(t, "mestre@t20.local")
	player := seedUser(t, s, "jogadora@t20.local")
	token := inviteFrom(t, s, owner)

	if !strings.Contains(pedeHub(t, s, owner, http.MethodGet, "/").Body.String(), token) {
		t.Error("o diálogo do início não mostra o link aberto")
	}
	if strings.Contains(pedeHub(t, s, player, http.MethodGet, "/").Body.String(), token) {
		t.Error("a página de um jogador carrega o link que abre conta")
	}
}

func TestTheHubRefusesAnInviteFromANonAdmin(t *testing.T) {
	s, _ := hubFixture(t, "mestre@t20.local")
	player := seedUser(t, s, "jogadora@t20.local")

	before, err := s.fixtureWrites().ListOpenAccountInvites(context.Background(), dbvalue.NowISO())
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	pedeHub(t, s, player, http.MethodPost, "/convites")
	after, err := s.fixtureWrites().ListOpenAccountInvites(context.Background(), dbvalue.NowISO())
	if err != nil {
		t.Fatalf("listar: %v", err)
	}
	if len(after) != len(before) {
		t.Error("um não-admin cunhou convite — a trava da tela não é a trava")
	}
}

func TestTheHubDrawsAdminEntriesForAnAdmin(t *testing.T) {
	s, owner := hubFixture(t, "mestre@t20.local")
	body := pedeHub(t, s, owner, http.MethodGet, "/").Body.String()
	for _, entry := range []string{"Convidar jogador", "Administração"} {
		if !strings.Contains(body, entry) {
			t.Errorf("o Hub escondeu %q de quem administra", entry)
		}
	}
}

// ── sair ─────────────────────────────────────────────────────────────────────

// Sair é POST, e isso é a regra de CSRF desta migração inteira. O cookie é
// `SameSite=Lax`, que NÃO viaja em POST cross-site — mas viaja em navegação de
// topo por GET. Um `<a href="/sair">` seria disparável por qualquer
// imagem de terceiro, e o jogador seria deslogado no meio da mesa.
func TestSignOutDoesNotAnswerGet(t *testing.T) {
	s, owner := hubFixture(t)
	rec := pedeHub(t, s, owner, http.MethodGet, "/sair")
	if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusNotFound {
		t.Errorf("GET /sair respondeu %d — ação com efeito não pode viver num GET", rec.Code)
	}
}

func TestSignOutClearsTheCookieAndGivesBackTheDoor(t *testing.T) {
	s, owner := hubFixture(t)
	rec := pedeHub(t, s, owner, http.MethodPost, "/sair")

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/entrar" {
		t.Fatalf("status %d para %q", rec.Code, rec.Header().Get("Location"))
	}
	var deleted bool
	for _, c := range rec.Result().Cookies() {
		if c.Name == s.cfg.CookieName && c.Value == "" && c.MaxAge < 0 {
			deleted = true
		}
	}
	if !deleted {
		t.Error("saiu sem apagar o cookie de sessão")
	}
}

// ── a página é PÁGINA, não API ───────────────────────────────────────────────

// O `requireAuth` responde um JSON 401, que é a resposta certa para quem chama
// a API e a errada para quem digitou uma URL — o jogador via
// `{"statusCode":401}` numa tela branca. E o destino tem de trazer o prefixo:
// o roteador é montado com `StripPrefix`, então quem lesse `URL.Path` mandaria
// o jogador de volta para `/campanhas/1/sessoes/4` e ele cairia num 404 depois de entrar.
func TestAnAnonymousPageGoesToTheDoorRememberingTheWholePath(t *testing.T) {
	s, _ := hubFixture(t)
	req := httptest.NewRequest(http.MethodGet, "/campanhas/1/sessoes/4", nil)
	rec := httptest.NewRecorder()
	s.WebRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, queria 303 — página não responde JSON 401 para o navegador", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/entrar?redirect=%2Fcampanhas%2F1%2Fsessoes%2F4" {
		t.Errorf("Location = %q — o caminho inteiro, com a query, precisa voltar depois do login", got)
	}
}

// ── a inicial do retrato ─────────────────────────────────────────────────────
