package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/serve/web/campaigns"
)

// Os guardas da cena de CAMPANHAS.
//
// O que se protege é o que o SERVIDOR decide: quem entra na lista, qual
// campanha aparece ao vivo, e que o cursor nasce numa que existe. O desenho é
// do e2e — ele mede contraste e o cursor andando, que são as coisas que só o
// navegador testemunha.

type cenaFixture struct {
	s     *Server
	owner int64
}

func novaCena(t *testing.T, admins ...string) cenaFixture {
	t.Helper()
	s := newTestServer(t, admins...)
	return cenaFixture{s: s, owner: seedUser(t, s, "mestre@t20.local")}
}

func (f cenaFixture) eu(t *testing.T) AuthUser {
	t.Helper()
	u, err := f.s.fixtureWrites().ActiveUserByID(context.Background(), f.owner)
	if err != nil {
		t.Fatalf("usuário: %v", err)
	}
	return f.s.accountRules().authUser(u)
}

// ── a lista ──────────────────────────────────────────────────────────────────

func (f cenaFixture) campanha(t *testing.T, name, synopsis string) int64 {
	t.Helper()
	id, err := f.s.campaignCommands().Open(context.Background(), f.owner, name, synopsis)
	if err != nil {
		t.Fatalf("abrir a campanha %q: %v", name, err)
	}
	return id
}

// A busca é do SERVIDOR nesta cena, e a regra é a mesma do `search.Matches`. Este
// guarda é a costura: que a cena de fato APLICA a regra, sobre o nome E a
// sinopse.
func TestTheSceneFiltersBySearchOverNameAndSynopsis(t *testing.T) {
	f := novaCena(t)
	f.campanha(t, "A Queda de Tauron", "")
	f.campanha(t, "Segredos de Wynlla", "Uma trama sobre a Tormenta")

	byName, err := campaigns.New(f.s.campaignsHost(), f.s.sessionAccess(), f.s.campaignCommands(), f.s.campaignReads()).LoadList(context.Background(), f.owner, f.s.ehAdmin(t, f.owner), "queda", "todas")
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if len(byName.Campaigns) != 1 || byName.Campaigns[0].Name != "A Queda de Tauron" {
		t.Errorf("busca por nome devolveu %d resultados", len(byName.Campaigns))
	}

	bySynopsis, err := campaigns.New(f.s.campaignsHost(), f.s.sessionAccess(), f.s.campaignCommands(), f.s.campaignReads()).LoadList(context.Background(), f.owner, f.s.ehAdmin(t, f.owner), "tormenta", "todas")
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if len(bySynopsis.Campaigns) != 1 || bySynopsis.Campaigns[0].Name != "Segredos de Wynlla" {
		t.Errorf("busca por sinopse devolveu %d resultados", len(bySynopsis.Campaigns))
	}
}

// Buscar e não achar nada é DIFERENTE de não ter campanha nenhuma: uma pede
// para limpar o filtro, a outra para criar a primeira.
func TestTheSceneTellsAnEmptyListFromASearchWithNoResult(t *testing.T) {
	empty := novaCena(t)
	nothing, err := campaigns.New(empty.s.campaignsHost(), empty.s.sessionAccess(), empty.s.campaignCommands(), empty.s.campaignReads()).LoadList(context.Background(), empty.eu(t).ID, empty.eu(t).IsAdmin, "", "todas")
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if nothing.HasAny || nothing.FilteredAll {
		t.Errorf("lista vazia: TemAlguma=%v FiltrouTudo=%v", nothing.HasAny, nothing.FilteredAll)
	}

	f := novaCena(t)
	f.campanha(t, "A Queda de Tauron", "")
	noResult, err := campaigns.New(f.s.campaignsHost(), f.s.sessionAccess(), f.s.campaignCommands(), f.s.campaignReads()).LoadList(context.Background(), f.owner, f.s.ehAdmin(t, f.owner), "zzzzz", "todas")
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if !noResult.HasAny || !noResult.FilteredAll {
		t.Errorf("busca sem resultado: TemAlguma=%v FiltrouTudo=%v", noResult.HasAny, noResult.FilteredAll)
	}
}

// ── a sessão viva ────────────────────────────────────────────────────────────

// A consulta única substitui uma fan-out de N+1, e o que ela tem de acertar é
// ATRIBUIR a sessão à campanha certa: trocar duas faz o "Continuar" levar para a
// mesa errada.
func TestALiveSessionGoesToTheRightCampaign(t *testing.T) {
	f := novaCena(t)
	stop := f.campanha(t, "A Queda de Tauron", "")
	scrolling := f.campanha(t, "Segredos de Wynlla", "")
	f.campanha(t, "O Chamado", "")

	stoppedSession := seedSession(t, f.s, stop)
	liveSession := seedSession(t, f.s, scrolling)
	_ = stoppedSession
	if _, err := f.s.fixtureWrites().StartSessionFresh(context.Background(), sqlcgen.StartSessionFreshParams{
		UpdatedAt: dbvalue.NowISO(), ID: liveSession,
	}); err != nil {
		t.Fatalf("iniciar: %v", err)
	}

	v, err := campaigns.New(f.s.campaignsHost(), f.s.sessionAccess(), f.s.campaignCommands(), f.s.campaignReads()).LoadList(context.Background(), f.owner, f.s.ehAdmin(t, f.owner), "", "todas")
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if len(v.Campaigns) != 3 {
		t.Fatalf("a lista trouxe %d campanhas, queria as 3: sem elas o laço abaixo não mede nada", len(v.Campaigns))
	}
	for _, c := range v.Campaigns {
		wantLive := c.ID == scrolling
		if c.Live != wantLive {
			t.Errorf("%q: AoVivo=%v, queria %v", c.Name, c.Live, wantLive)
		}
		if c.Live && c.SessionID != liveSession {
			t.Errorf("%q aponta para a sessão %d, queria %d", c.Name, c.SessionID, liveSession)
		}
	}
}

// ── o filtro de papel ────────────────────────────────────────────────────────

// Um valor de papel que não existe — vindo de uma URL editada à mão — vira
// "todas". Esconder a lista inteira por causa de um parâmetro estranho é a
// tela mentindo sobre o que a pessoa tem.
func TestAnInvalidRoleInTheUrlDoesNotHideTheList(t *testing.T) {
	f := novaCena(t)
	f.campanha(t, "A Queda de Tauron", "")

	for _, role := range []string{"", "mestre", "GM", "'; drop table"} {
		v, err := campaigns.New(f.s.campaignsHost(), f.s.sessionAccess(), f.s.campaignCommands(), f.s.campaignReads()).LoadList(context.Background(), f.owner, f.s.ehAdmin(t, f.owner), "", role)
		if err != nil {
			t.Fatalf("carregar: %v", err)
		}
		if v.Role != "todas" || len(v.Campaigns) != 1 {
			t.Errorf("papel %q virou %q com %d campanhas", role, v.Role, len(v.Campaigns))
		}
	}
}

func TestTheRoleFilterSeparatesRunningFromPlaying(t *testing.T) {
	f := novaCena(t)
	runs := f.campanha(t, "A Queda de Tauron", "")
	plays := seedCampanha(t, f.s, seedUser(t, f.s, "outro-mestre@t20.local"), "Segredos de Wynlla")
	hero := seedCharacter(t, f.s, f.owner, "Thalen")
	if err := f.s.campaignCommands().Seat(context.Background(), f.owner, plays, hero, inviteOf(t, f.s, plays)); err != nil {
		t.Fatalf("sentar na mesa do outro mestre: %v", err)
	}

	mastering, err := campaigns.New(f.s.campaignsHost(), f.s.sessionAccess(), f.s.campaignCommands(), f.s.campaignReads()).LoadList(context.Background(), f.owner, f.s.ehAdmin(t, f.owner), "", "gm")
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if len(mastering.Campaigns) != 1 || mastering.Campaigns[0].ID != runs {
		t.Errorf("mestrando devolveu %+v, queria só a mesa que ele mestra (%d)", mastering.Campaigns, runs)
	}

	playing, err := campaigns.New(f.s.campaignsHost(), f.s.sessionAccess(), f.s.campaignCommands(), f.s.campaignReads()).LoadList(context.Background(), f.owner, f.s.ehAdmin(t, f.owner), "", "player")
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if len(playing.Campaigns) != 1 || playing.Campaigns[0].ID != plays {
		t.Errorf("jogando devolveu %+v, queria só a mesa em que ele joga (%d)", playing.Campaigns, plays)
	}
}

// ── a rota ───────────────────────────────────────────────────────────────────

// A carga fria devolve a PÁGINA; o pedido do Datastar devolve o REMENDO. Uma
// rota só serve os dois, e quem distingue é o cabeçalho que o cliente põe.
func TestTheSceneAnswersPageOrPatchDependingOnWhoAsks(t *testing.T) {
	f := novaCena(t)
	f.campanha(t, "A Queda de Tauron", "")
	tok, err := f.s.accountReads().SignSession(sqlcgen.User{ID: f.owner, Email: "mestre@t20.local"})
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	asks := func(datastar bool) string {
		req := httptest.NewRequest(http.MethodGet, "/campanhas", nil)
		req.AddCookie(&http.Cookie{Name: f.s.cfg.CookieName, Value: tok})
		if datastar {
			req.Header.Set("datastar-request", "true")
		}
		rec := httptest.NewRecorder()
		f.s.WebRouter().ServeHTTP(rec, req)
		return rec.Body.String()
	}

	page := asks(false)
	if !strings.Contains(page, "<!doctype html>") && !strings.Contains(page, "<!DOCTYPE html>") {
		t.Error("a carga fria não devolveu o documento inteiro")
	}
	patch := asks(true)
	if strings.Contains(patch, "<html") {
		t.Error("o pedido do Datastar recebeu a página inteira — o remendo viraria um documento dentro do outro")
	}
	if !strings.Contains(patch, "campaigns-scene") {
		t.Error("o remendo não trouxe o id que o morph casa")
	}
}

// A BUSCA PELO FIO: o campo manda o sinal `search` no `?datastar=` de um GET,
// e o remendo que volta é a lista já filtrada. O `LoadList` acima prende a
// regra; este prende que a rota lê o SINAL (e não só o `?busca=` da carga fria)
// e que o "não achei" sai escrito na tela.
func TestTheSearchSignalFiltersTheDrawnList(t *testing.T) {
	f := novaCena(t)
	f.campanha(t, "A Queda de Tauron", "")
	f.campanha(t, "Segredos de Wynlla", "")
	tok, err := f.s.accountReads().SignSession(sqlcgen.User{ID: f.owner, Email: "mestre@t20.local"})
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	searches := func(term string) string {
		req := httptest.NewRequest(http.MethodGet,
			"/campanhas?datastar="+url.QueryEscape(`{"search":"`+term+`"}`), nil)
		req.AddCookie(&http.Cookie{Name: f.s.cfg.CookieName, Value: tok})
		req.Header.Set("datastar-request", "true")
		rec := httptest.NewRecorder()
		f.s.WebRouter().ServeHTTP(rec, req)
		return rec.Body.String()
	}

	found := searches("queda")
	if !strings.Contains(found, "A Queda de Tauron") {
		t.Errorf("a busca por \"queda\" perdeu a campanha que casa:\n%s", found)
	}
	if strings.Contains(found, "Segredos de Wynlla") {
		t.Error("a busca por \"queda\" deixou na lista a campanha que não casa")
	}
	if nothing := searches("zzzzz"); !strings.Contains(nothing, "Nenhuma campanha casa com") {
		t.Errorf("a busca sem resultado não diz que nada casou:\n%s", nothing)
	}
}

// O CARTÃO DA LISTA diz o que a campanha tem e, AO VIVO, qual sessão (ALE-526):
// a contagem de heróis e sessões no singular certo, e "Sessão N ao vivo agora"
// no lugar dela quando há partida rolando.
func TestTheCampaignCardSaysWhatItHasAndWhichSessionIsLive(t *testing.T) {
	f := novaCena(t)
	quiet := f.campanha(t, "A Queda de Tauron", "")
	live := f.campanha(t, "Segredos de Wynlla", "")
	seedSession(t, f.s, quiet)
	running := seedSession(t, f.s, live)
	if _, err := f.s.fixtureWrites().StartSessionFresh(context.Background(), sqlcgen.StartSessionFreshParams{
		UpdatedAt: dbvalue.NowISO(), ID: running,
	}); err != nil {
		t.Fatalf("iniciar: %v", err)
	}
	tok, err := f.s.accountReads().SignSession(sqlcgen.User{ID: f.owner, Email: "mestre@t20.local"})
	if err != nil {
		t.Fatalf("assinar: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/campanhas", nil)
	req.AddCookie(&http.Cookie{Name: f.s.cfg.CookieName, Value: tok})
	rec := httptest.NewRecorder()
	f.s.WebRouter().ServeHTTP(rec, req)
	page := rec.Body.String()

	// A semente das sessões é a número 1, e nenhuma das duas tem herói.
	if !strings.Contains(page, "Mestrando · 0 heróis · 1 sessão") {
		t.Error("o cartão parado não diz o papel e a contagem no singular certo")
	}
	if !strings.Contains(page, "Sessão 1 ao vivo agora") {
		t.Error("o cartão ao vivo não diz qual sessão está rolando")
	}
}
