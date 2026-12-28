package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"t20engine/app/accounts"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/secret"

	"golang.org/x/crypto/bcrypt"

	"t20engine/infra/db/sqlcgen"
)

// Os guardas da PORTA.
//
// O que vale proteger aqui não é o desenho: é que a tela nova obedece às mesmas
// recusas que a API obedece, e que a senha não vira estado de cliente. Guarda de
// aparência não entra — o e2e mede contraste, e classe de CSS ninguém prometeu.

type doorFixture struct {
	s        *Server
	email    string
	password string
}

func newDoor(t *testing.T, admins ...string) doorFixture {
	t.Helper()
	s := newTestServer(t, admins...)
	f := doorFixture{s: s, email: "jogadora@t20.local", password: "senha-de-verdade"}
	hash, err := bcrypt.GenerateFromPassword([]byte(f.password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if _, err := s.fixtureWrites().CreateUser(context.Background(), sqlcgen.CreateUserParams{
		Email: f.email, Passwordhash: string(hash), Createdat: dbvalue.NowISO(), Updatedat: dbvalue.NowISO(),
	}); err != nil {
		t.Fatalf("semear conta: %v", err)
	}
	return f
}

// bate manda um pedido pelo WebRouter. `form` nil = GET.
func (f doorFixture) bate(t *testing.T, path string, form url.Values, cookie string) *httptest.ResponseRecorder {
	t.Helper()
	method, body := http.MethodGet, ""
	if form != nil {
		method, body = http.MethodPost, form.Encode()
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: f.s.cfg.CookieName, Value: cookie})
	}
	rec := httptest.NewRecorder()
	f.s.WebRouter().ServeHTTP(rec, req)
	return rec
}

func (f doorFixture) sessao(t *testing.T) string {
	t.Helper()
	user, err := f.s.fixtureWrites().ActiveUserByEmail(context.Background(), f.email)
	if err != nil {
		t.Fatalf("conta sumiu: %v", err)
	}
	tok, err := f.s.accountReads().SignSession(user)
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	return tok
}

func hasSessionCookie(f doorFixture, rec *httptest.ResponseRecorder) bool {
	for _, c := range rec.Result().Cookies() {
		if c.Name == f.s.cfg.CookieName && c.Value != "" {
			return true
		}
	}
	return false
}

// ── entrar ───────────────────────────────────────────────────────────────────

// A recusa é a metade que importa: uma porta que devolve 200 e uma tela sem
// aviso deixa o jogador achando que entrou.
//
// OS GUARDAS DA PORTA FICAM NO HOSPEDEIRO. Estes casos montam um `api.Server` de
// VERDADE e dirigem o roteador de verdade, que é a faixa que pega defeito de
// composição. Um pacote de cena que os hospedasse teria de importar o `api`, que
// importa a cena de volta para montar rota: ciclo.
//
// As FRASES são escritas à mão, e não importadas das constantes da cena. Elas
// são inalcançáveis daqui, e isso é uma sorte: importar o valor de quem está
// sendo testado faz o teste andar junto com o defeito.
func TestTheDoorRefusesAWrongPasswordWithoutOpeningASession(t *testing.T) {
	f := newDoor(t)
	rec := f.bate(t, "/entrar", url.Values{
		"email": {f.email}, "senha": {"não é essa"},
	}, "")

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, queria 401 — uma recusa que responde 200 mente para tudo o que não é navegador", rec.Code)
	}
	if hasSessionCookie(f, rec) {
		t.Fatal("a senha errada abriu SESSÃO")
	}
	if !strings.Contains(rec.Body.String(), "E-mail ou senha incorretos.") {
		t.Error("a tela voltou sem dizer o que houve")
	}
}

// E-mail que não existe e senha errada respondem a MESMA coisa: distinguir os
// dois entrega a quem sonda a lista de quem tem conta na mesa.
func TestTheDoorDoesNotTellAMissingAccountFromAWrongPassword(t *testing.T) {
	f := newDoor(t)
	nonexistent := f.bate(t, "/entrar", url.Values{
		"email": {"ninguem@t20.local"}, "senha": {"seja o que for"},
	}, "")
	wrong := f.bate(t, "/entrar", url.Values{
		"email": {f.email}, "senha": {"não é essa"},
	}, "")

	if nonexistent.Code != wrong.Code {
		t.Errorf("status diferentes (%d vs %d) — dá para enumerar contas", nonexistent.Code, wrong.Code)
	}
	if !strings.Contains(nonexistent.Body.String(), "E-mail ou senha incorretos.") {
		t.Error("a conta inexistente recebeu outra frase")
	}
}

func TestTheDoorSignsInAndSendsToTheDestination(t *testing.T) {
	f := newDoor(t)
	rec := f.bate(t, "/entrar", url.Values{
		"email": {f.email}, "senha": {f.password}, "destino": {"/campanhas/7"},
	}, "")

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, queria 303 (Post/Redirect/Get: sem ele, recarregar reenvia o formulário)", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/campanhas/7" {
		t.Errorf("Location = %q, queria /campanhas/7", got)
	}
	if !hasSessionCookie(f, rec) {
		t.Error("entrou e não abriu sessão")
	}
}

// O LINK PARA A PORTA NÃO LEVA PARA OUTRO SITE: nem ao entrar, nem para quem já tinha sessão, nem pelo campo
// oculto que a tela devolve. Os textos que o navegador lê como outro site são medidos no `routes.LocalPath`.
func TestTheDoorNeverSendsToAnotherSite(t *testing.T) {
	f := newDoor(t)
	const outside = `/\outro.site`
	link := "/entrar?redirect=" + url.QueryEscape(outside)

	signedIn := f.bate(t, "/entrar", url.Values{"email": {f.email}, "senha": {f.password}, "destino": {outside}}, "")
	if got := signedIn.Header().Get("Location"); got != "/" {
		t.Errorf("entrar com destino %q levou a %q, queria /", outside, got)
	}
	if got := f.bate(t, link, nil, f.sessao(t)).Header().Get("Location"); got != "/" {
		t.Errorf("quem já tinha sessão foi levado a %q, queria /", got)
	}
	if body := f.bate(t, link, nil, "").Body.String(); !strings.Contains(body, `name="destino" value="/"`) {
		t.Errorf("a tela de entrar guardou no formulário o destino de fora %q", outside)
	}
}

func TestTheDoorSendsWhoAlreadyHasASessionAwayFromTheSignInScreen(t *testing.T) {
	f := newDoor(t)
	rec := f.bate(t, "/entrar", nil, f.sessao(t))
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, queria 303 — quem já entrou não vê a porta", rec.Code)
	}
}

// ── criar conta ──────────────────────────────────────────────────────────────

// A porta já é fechada no servidor (403); o que se prende aqui é a TELA não
// parecer um cadastro comum para quem não tem convite.
func TestTheDoorDoesNotOpenSignUpWithoutAnInvite(t *testing.T) {
	f := newDoor(t)
	rec := f.bate(t, "/criar-conta", nil, "")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/entrar" {
		t.Errorf("status %d para %q — sem convite a tela não abre", rec.Code, rec.Header().Get("Location"))
	}
}

func TestTheDoorRefusesAnInvalidInviteInPortuguese(t *testing.T) {
	f := newDoor(t)
	rec := f.bate(t, "/criar-conta", url.Values{
		"convite": {"não-existe"}, "email": {"nova@t20.local"},
		"senha": {"uma senha boa"}, "confirmar": {"uma senha boa"},
	}, "")

	if rec.Code != http.StatusForbidden {
		t.Errorf("status = %d, queria 403", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Convite inválido ou expirado. Peça um link novo a quem administra a mesa.") {
		t.Error("a recusa do convite não chegou à tela")
	}
	// A frase do SENTINELA não é frase de tela: ela é o texto do erro que o
	// caso de uso devolve, e quem a desenha está repassando o `err.Error()` em
	// vez de escolher o aviso.
	if raw := accounts.ErrBadInvite.Error(); strings.Contains(body, raw) {
		t.Errorf("o texto cru do erro vazou para a tela: %q", raw)
	}
}

// O `confirmar` não existe no corpo JSON da API — ele é do formulário. Conferir
// no SERVIDOR e não só no `data-on:input` é o que mantém a proteção contra o
// typo com JavaScript desligado.
func TestTheDoorRefusesPasswordsThatDoNotMatchOnTheServer(t *testing.T) {
	f := newDoor(t, "dono@t20.local")
	rec := f.bate(t, "/criar-conta", url.Values{
		"convite": {"tanto-faz"}, "email": {"dono@t20.local"},
		"senha": {"uma senha boa"}, "confirmar": {"outra senha"},
	}, "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, queria 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "As senhas não conferem") {
		t.Error("o typo passou sem aviso")
	}
	if _, err := f.s.fixtureWrites().ActiveUserByEmail(context.Background(), "dono@t20.local"); err == nil {
		t.Fatal("criou a conta mesmo com as senhas diferentes")
	}
}

// A mensagem do validador é a que o jogador lê, e ela tem de estar em PORTUGUÊS:
// não há validação de cliente na frente dela para esconder o texto.
func TestTheDoorSaysValidationRefusalsInPortuguese(t *testing.T) {
	f := newDoor(t)
	rec := f.bate(t, "/entrar", url.Values{
		"email": {"isto-não-é-e-mail"}, "senha": {"x"},
	}, "")

	body := rec.Body.String()
	// A frase escrita À MÃO, e não a constante do `account`: importar o valor de
	// quem está sendo testado faz o teste andar junto com o defeito — trocar o
	// texto lá passaria aqui, e é justamente o texto que o jogador lê.
	const expected = "E-mail inválido"
	if !strings.Contains(body, expected) {
		t.Errorf("não achei %q na tela", expected)
	}
}

// ── redefinir senha ──────────────────────────────────────────────────────────

func (f doorFixture) seedResetLink(t *testing.T, validity time.Duration) string {
	t.Helper()
	user, err := f.s.fixtureWrites().ActiveUserByEmail(context.Background(), f.email)
	if err != nil {
		t.Fatalf("conta: %v", err)
	}
	now := time.Now()
	reset, err := f.s.fixtureWrites().CreatePasswordReset(context.Background(), sqlcgen.CreatePasswordResetParams{
		Token: seedToken(t), Userid: user.ID, Createdby: user.ID,
		Createdat: dbvalue.IsoAt(now), Expiresat: dbvalue.IsoAt(now.Add(validity)),
	})
	if err != nil {
		t.Fatalf("semear link: %v", err)
	}
	return reset.Token
}

// Perguntar pelo link ANTES de desenhar o formulário é o ponto da tela: falhar
// no envio com a senha já digitada duas vezes é pior.
func TestTheDoorShowsNoFormWithAnExpiredLink(t *testing.T) {
	f := newDoor(t)
	token := f.seedResetLink(t, -time.Hour)

	rec := f.bate(t, "/redefinir-senha?token="+token, nil, "")
	body := rec.Body.String()

	if !strings.Contains(body, "Este link não vale mais") || !strings.Contains(body, "Ele serve uma vez só e expira em 24 horas. Peça outro a quem administra a mesa.") {
		t.Error("o link vencido não disse que não vale mais")
	}
	if strings.Contains(body, `name="senha"`) {
		t.Error("desenhou o formulário para um link que não vale")
	}
}

func TestTheDoorChangesThePasswordAndSendsBackToSignIn(t *testing.T) {
	f := newDoor(t)
	token := f.seedResetLink(t, time.Hour)
	nova := "outra senha boa"

	rec := f.bate(t, "/redefinir-senha", url.Values{
		"token": {token}, "senha": {nova}, "confirmar": {nova},
	}, "")

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/entrar" {
		t.Fatalf("status %d para %q", rec.Code, rec.Header().Get("Location"))
	}
	// Sem cookie: um link de recuperação chega por um canal que ninguém
	// controla, e emitir sessão aqui o transformaria num login.
	if hasSessionCookie(f, rec) {
		t.Error("o link de redefinição abriu sessão")
	}
	if _, err := f.s.accountReads().Authenticate(context.Background(), f.email, nova); err != nil {
		t.Errorf("a senha nova não vale: %v", err)
	}
	// Uso único: o mesmo link de novo não vale mais.
	if _, err := f.s.accountReads().ResetOwner(context.Background(), token); err == nil {
		t.Error("o link continua utilizável depois de gasto")
	}
}

// ── a senha não vira estado de cliente ───────────────────────────────────────

// O guarda que justifica a decisão de projeto desta superfície: um sinal é
// estado do cliente e o Datastar o serializa em toda requisição seguinte, então
// uma senha em `data-bind` viajaria de novo a cada pedido da página.
func TestTheDoorPutsNothingInADatastarSignal(t *testing.T) {
	f := newDoor(t)
	reset := "/redefinir-senha?token=" + f.seedResetLink(t, time.Hour)
	for _, path := range []string{"/entrar", "/criar-conta?convite=x", reset} {
		body := f.bate(t, path, nil, "").Body.String()
		// O CONTROLE: é a senha que não pode viajar, então a página tem de ter o campo dela. A redefinição só o
		// desenha com um link que vale.
		if !strings.Contains(body, `name="senha"`) {
			t.Errorf("%s não desenhou o campo de senha: o caso não mediu nada", path)
		}
		for _, forbidden := range []string{"data-bind", "data-signals", "data-init"} {
			if strings.Contains(body, forbidden) {
				t.Errorf("%s trouxe %q — a porta não pode ter estado de cliente", path, forbidden)
			}
		}
	}
}

// seedToken sorteia um token para a bancada pelo MESMO caminho que a produção
// usa. Um literal aqui seria um dado que o código sob teste não sabe produzir —
// e é assim que um fixture esconde o defeito de quem o produz.
func seedToken(t *testing.T) string {
	t.Helper()
	token, err := secret.Token()
	if err != nil {
		t.Fatalf("sortear o token da bancada: %v", err)
	}
	return token
}
