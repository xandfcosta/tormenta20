package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"t20engine/serve/web/routes"
)

// backupBench é um servidor com um backup guardado: a campanha se chamava "Antes" quando o backup foi feito,
// e "Depois" agora.
type backupBench struct {
	s                *Server
	admin, player    int64
	campaign         int64
	backup           string
	adminTok, plrTok string
}

func newBackupBench(t *testing.T) backupBench {
	t.Helper()
	s := newTestServer(t, adminEmail)
	s.cfg.BackupDir = filepath.Join(t.TempDir(), "backups")
	t.Cleanup(s.CloseLiveStreams)
	adminID := seedUser(t, s, adminEmail)
	player := seedUser(t, s, "jogador@t20.local")
	campaign := seedCampaign(t, s, adminID)
	renameCampaign(t, s, campaign, "Antes")
	name, err := s.adminHost().backupDatabase(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("fazer o backup: %v", err)
	}
	renameCampaign(t, s, campaign, "Depois")
	fx := sceneFixture{s: s}
	return backupBench{s: s, admin: adminID, player: player, campaign: campaign, backup: name,
		adminTok: fx.token(t, adminID), plrTok: fx.token(t, player)}
}

// renameCampaign renomeia a campanha pelo comando do mestre.
func renameCampaign(t *testing.T, s *Server, id int64, name string) {
	t.Helper()
	if err := s.campaignCommands().Rename(context.Background(), masterOf(t, s, id), id, name, ""); err != nil {
		t.Fatalf("renomear a campanha %d para %q: %v", id, name, err)
	}
}

// ask manda um pedido com a sessão de quem pede e, se houver, o cookie do backup aberto.
func (b backupBench) ask(t *testing.T, token, backupCookie, method, path string, datastarRequest bool) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+token)
	if backupCookie != "" {
		req.AddCookie(&http.Cookie{Name: backupCookieName, Value: backupCookie})
	}
	if datastarRequest {
		req.Header.Set("Datastar-Request", "true")
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	b.s.WebRouter().ServeHTTP(rec, req)
	return rec
}

func (b backupBench) campaignPage() string { return "/campanhas/" + strconv.FormatInt(b.campaign, 10) }

// openedCookie é o cookie que o Abrir gravou, ou vazio.
func openedCookie(rec *httptest.ResponseRecorder) *http.Cookie {
	return cookieNamed(rec, backupCookieName)
}

// O admin abre o backup e passa a ler o APP INTEIRO sobre ele, com a faixa dizendo de quando; a produção
// continua igual para quem não abriu, e o /admin continua sendo o da produção.
func TestTheAdminReadsTheWholeAppOverTheBackupItOpened(t *testing.T) {
	b := newBackupBench(t)
	b.s.cfg.CookieSecure = true
	rec := b.ask(t, b.adminTok, "", http.MethodPost, "/admin/backup/"+b.backup+"/abrir", true)
	opened := openedCookie(rec)
	if opened == nil || opened.Value != b.backup || !opened.HttpOnly || !opened.Secure {
		t.Fatalf("o Abrir não gravou o cookie do backup (%d): %+v\n%s", rec.Code, opened, rec.Body.String())
	}

	page := b.ask(t, b.adminTok, opened.Value, http.MethodGet, b.campaignPage(), false)
	body := page.Body.String()
	if page.Code != http.StatusOK || !strings.Contains(body, "Antes") || strings.Contains(body, "Depois") {
		t.Errorf("com o backup aberto, a campanha não veio do backup (%d): quer \"Antes\" e não \"Depois\"", page.Code)
	}
	if !strings.Contains(body, "só leitura") || !strings.Contains(body, "ds-backup-strip") {
		t.Error("a página sobre o backup não tem a faixa que diz que aquilo é um backup")
	}

	if live := b.ask(t, b.adminTok, "", http.MethodGet, b.campaignPage(), false).Body.String(); !strings.Contains(live, "Depois") ||
		strings.Contains(live, "ds-backup-strip") {
		t.Error("sem o cookie, a campanha tinha de ser a da produção, sem faixa")
	}
	if panel := b.ask(t, b.adminTok, opened.Value, http.MethodGet, "/admin", false).Body.String(); strings.Contains(panel, "ds-backup-strip") {
		t.Error("o /admin com o backup aberto tem de ser o da produção, de onde se abre e se sai")
	}
}

// O gesto que gravaria é recusado ANTES de chegar a qualquer tela, com o aviso na faixa, e nada se grava —
// nem no backup, nem na produção.
func TestAGestureOverTheBackupIsRefusedAndNothingIsWritten(t *testing.T) {
	b := newBackupBench(t)
	edit := b.campaignPage() + "/editar"
	rec := b.ask(t, b.adminTok, b.backup, http.MethodPost, edit, true)
	if !strings.Contains(rec.Body.String(), "backup-refusal") || !strings.Contains(rec.Body.String(), "não foi gravado") {
		t.Errorf("o gesto sobre o backup não voltou com o aviso na faixa (%d): %s", rec.Code, rec.Body.String())
	}
	if plain := b.ask(t, b.adminTok, b.backup, http.MethodPost, edit, false); plain.Code != http.StatusForbidden {
		t.Errorf("fora do Datastar, o gesto sobre o backup deu %d; want 403", plain.Code)
	}
	var name string
	if err := b.s.pools.Writes.QueryRow(`SELECT name FROM campaigns WHERE id = ?`, b.campaign).Scan(&name); err != nil || name != "Depois" {
		t.Errorf("a produção mudou: a campanha se chama %q (%v)", name, err)
	}
	if got := usersInDatabase(t, filepath.Join(b.s.cfg.BackupDir, b.backup)); got != 2 {
		t.Errorf("o backup tem %d contas; o arquivo guardado não podia ter mudado", got)
	}
}

// O cookie não dá nada a quem não administra: o jogador que o tiver continua na produção.
func TestTheBackupCookieGivesNothingToWhoIsNotAdmin(t *testing.T) {
	b := newBackupBench(t)
	if rec := b.ask(t, b.adminTok, "", http.MethodPost, "/admin/backup/"+b.backup+"/abrir", true); openedCookie(rec) == nil {
		t.Fatal("o admin não abriu o backup")
	}
	if body := b.ask(t, b.plrTok, b.backup, http.MethodGet, "/", false).Body.String(); strings.Contains(body, "ds-backup-strip") {
		t.Error("o jogador com o cookie do backup caiu no backup")
	}
}

// Só se abre o que está na lista do /admin, e só o backup em que a conta do admin existe: ele navega como
// ele mesmo, e a conta é achada no backup pelo id.
func TestOnlyAListedBackupWithTheAdminAccountOpens(t *testing.T) {
	b := newBackupBench(t)
	// Um banco DE VERDADE fora da pasta de backups, que abriria se o nome não passasse pela lista.
	outside, err := os.ReadFile(filepath.Join(b.s.cfg.BackupDir, b.backup))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(b.s.cfg.BackupDir, "..", "fora.db"), outside, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../fora.db", "nao-existe.db"} {
		rec := b.ask(t, b.adminTok, "", http.MethodPost, "/admin/backup/"+name+"/abrir", true)
		if openedCookie(rec) != nil {
			t.Errorf("o Abrir aceitou %q, que não está na lista de backups", name)
		}
		// O cookie que não abre volta para o /admin e é apagado, em vez de cair num app qualquer.
		rec = b.ask(t, b.adminTok, name, http.MethodGet, "/", false)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin" {
			t.Errorf("o cookie com %q deu %d para %q; want 303 para /admin", name, rec.Code, rec.Header().Get("Location"))
		}
		if cleared := openedCookie(rec); cleared == nil || cleared.MaxAge >= 0 {
			t.Errorf("o cookie com %q não foi apagado: %+v", name, cleared)
		}
	}

	// Um backup de antes de o admin existir.
	before := newTestServer(t, adminEmail)
	before.cfg.BackupDir = filepath.Join(t.TempDir(), "backups")
	t.Cleanup(before.CloseLiveStreams)
	seedUser(t, before, "jogador@t20.local")
	old, err := before.adminHost().backupDatabase(context.Background(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	adminID := seedUser(t, before, adminEmail)
	rec := sceneFixture{s: before}.requests(t, adminID, http.MethodPost, "/admin/backup/"+old+"/abrir", "")
	if openedCookie(rec) != nil || !strings.Contains(rec.Body.String(), "não existe neste backup") {
		t.Errorf("o backup sem a conta do admin abriu, ou a recusa não disse por quê: %s", rec.Body.String())
	}
}

// O Sair apaga o cookie e volta ao /admin, e a cópia aberta é fechada.
func TestLeavingTheBackupClearsTheCookieAndClosesTheCopy(t *testing.T) {
	b := newBackupBench(t)
	if rec := b.ask(t, b.adminTok, "", http.MethodPost, "/admin/backup/"+b.backup+"/abrir", true); openedCookie(rec) == nil {
		t.Fatal("o admin não abriu o backup")
	}
	if !b.s.backups.isOpen(b.backup) {
		t.Fatal("o Abrir não deixou a cópia aberta")
	}
	// Uma página lida pelo app do backup antes do Sair: o pedido dela tem de devolver a cópia ao terminar.
	if page := b.ask(t, b.adminTok, b.backup, http.MethodGet, b.campaignPage(), false); page.Code != http.StatusOK {
		t.Fatalf("a campanha sobre o backup deu %d", page.Code)
	}
	view, err := b.s.backups.acquire(b.backup)
	if err != nil {
		t.Fatal(err)
	}
	b.s.backups.release(view)
	rec := b.ask(t, b.adminTok, b.backup, http.MethodGet, "/admin/backup/sair", false)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin" {
		t.Errorf("o Sair deu %d para %q; want 303 para /admin", rec.Code, rec.Header().Get("Location"))
	}
	if cleared := openedCookie(rec); cleared == nil || cleared.MaxAge >= 0 {
		t.Errorf("o Sair não apagou o cookie do backup: %+v", cleared)
	}
	if b.s.backups.isOpen(b.backup) {
		t.Error("o Sair deixou a cópia do backup aberta")
	}
	if _, err := os.Stat(view.dir); !os.IsNotExist(err) {
		t.Errorf("o Sair deixou a cópia em %s (%v)", view.dir, err)
	}
}

// Sair da CONTA com um backup aberto acontece na produção, e esquece o backup junto: sem isso, entrar de novo
// no mesmo navegador cairia direto nele. O modo de cor também fica na produção, porque só grava cookie.
func TestSigningOutWithABackupOpenForgetsItAndTheColorModeStaysLive(t *testing.T) {
	b := newBackupBench(t)
	rec := b.ask(t, b.adminTok, b.backup, http.MethodPost, "/sair", false)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/entrar" {
		t.Fatalf("o sair da conta com o backup aberto deu %d para %q; want 303 para /entrar", rec.Code, rec.Header().Get("Location"))
	}
	for _, name := range []string{b.s.cfg.CookieName, backupCookieName} {
		if cleared := cookieNamed(rec, name); cleared == nil || cleared.MaxAge >= 0 {
			t.Errorf("o sair da conta não apagou o cookie %q: %+v", name, cleared)
		}
	}

	req := httptest.NewRequest(http.MethodPost, routes.ColorMode, strings.NewReader("modo=escuro"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+b.adminTok)
	req.AddCookie(&http.Cookie{Name: backupCookieName, Value: b.backup})
	mode := httptest.NewRecorder()
	b.s.WebRouter().ServeHTTP(mode, req)
	if mode.Code == http.StatusForbidden || len(mode.Result().Cookies()) == 0 {
		t.Errorf("o modo de cor com o backup aberto deu %d sem cookie; ele tinha de ficar na produção", mode.Code)
	}
}

func cookieNamed(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}
