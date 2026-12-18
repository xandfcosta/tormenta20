package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"t20engine/infra/db/sqlcgen"

	"github.com/starfederation/datastar-go/datastar"

	"t20engine/infra/config"
	"t20engine/infra/db"
	"t20engine/infra/httpio"
	"t20engine/serve/web/admin"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// OS BACKUPS ABERTOS PARA CONSULTA: o desenho e as duas travas que garantem que nada se grava estão em
// `docs/infra.md`. O que é só deste arquivo é o caminho não tomado do desvio: ele vai por COOKIE no mesmo
// endereço, e não por um prefixo de caminho, porque os links das cenas são absolutos — com um prefixo, o
// primeiro clique voltaria à produção.
type backupViews struct {
	live *Server
	mu   sync.Mutex
	open map[string]*backupView
}

// backupView é um backup aberto: o app sobre a cópia, e a pasta temporária dela.
//
// `inFlight` e `closed` são guardados pelo `mu` do registro. Fechar não apaga na hora: o Sair de um admin
// pode chegar com outro pedido ainda lendo a mesma cópia, e apagá-la daria 500 a esse pedido. A cópia
// some quando o último pedido que a usa termina (`release`).
type backupView struct {
	app      *Server
	router   http.Handler
	dir      string
	inFlight int
	closed   bool
}

// backupCookieName guarda o nome do backup aberto. Ele não dá nada sozinho: o desvio confere a cada pedido
// que quem o traz administra, e que o nome está na lista.
const backupCookieName = "t20_backup"

// backupCookie segue a política do cookie da sessão, pela mesma razão: o `Secure` é da configuração.
func backupCookie(cfg config.Config, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: backupCookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: cfg.CookieSecure, SameSite: http.SameSiteLaxMode,
	}
}

func newBackupViews(live *Server) *backupViews {
	return &backupViews{live: live, open: map[string]*backupView{}}
}

// acquire devolve o backup aberto para um pedido, abrindo-o na primeira vez; quem o pega o devolve com
// `release`. Só abre o que a lista do /admin tem: o nome chega de um cookie, e é a lista que impede um
// caminho para fora da pasta de backups.
func (v *backupViews) acquire(name string) (*backupView, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if view, found := v.open[name]; found {
		view.inFlight++
		return view, nil
	}
	var listed *backupDTO
	for _, b := range v.live.adminHost().listBackups() {
		if b.Name == name {
			listed = &b
			break
		}
	}
	if listed == nil {
		return nil, fmt.Errorf("%q: %w", name, admin.ErrBackupNotListed)
	}
	dir, err := os.MkdirTemp("", "t20-backup-")
	if err != nil {
		return nil, fmt.Errorf("criar a pasta da cópia de %q: %w", name, err)
	}
	database, err := db.OpenReadOnlyCopy(filepath.Join(v.live.cfg.BackupDir, name), dir)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	cfg := v.live.cfg
	cfg.DatabasePath = filepath.Join(dir, name)
	queries := sqlcgen.New(database)
	app := newServer(cfg, db.SamePool(database), queries, queries, v.live.catalogs, admin.BackupWhen(listed.CreatedAt))
	view := &backupView{app: app, router: app.WebRouter(), dir: dir, inFlight: 1}
	v.open[name] = view
	return view, nil
}

// release devolve o backup que um pedido pegou, e apaga a cópia se ela foi fechada enquanto ele a usava.
func (v *backupViews) release(view *backupView) {
	v.mu.Lock()
	view.inFlight--
	last := view.closed && view.inFlight == 0
	v.mu.Unlock()
	if last {
		view.dispose()
	}
}

// hasAccount confere que a conta de quem pede existe no backup.
func (view *backupView) hasAccount(ctx context.Context, userID int64) error {
	_, err := view.app.gestureTx.Queries(ctx).ActiveUserByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("conta %d: %w", userID, admin.ErrBackupWithoutYourAccount)
	}
	if err != nil {
		return fmt.Errorf("ler a conta %d no backup: %w", userID, err)
	}
	return nil
}

// close tira o backup da lista dos abertos e apaga a cópia — agora, ou quando o último pedido que a usa
// terminar. Os fluxos ao vivo do app do backup abortam na hora, como no encerramento do processo: eles são
// pedidos que não terminam sozinhos, e segurariam a cópia para sempre.
func (v *backupViews) close(name string) {
	v.mu.Lock()
	view, found := v.open[name]
	delete(v.open, name)
	idle := found && v.markClosed(view)
	v.mu.Unlock()
	if found {
		view.app.CloseLiveStreams()
	}
	if idle {
		view.dispose()
	}
}

// closeAll fecha todos, no encerramento do processo.
func (v *backupViews) closeAll() {
	v.mu.Lock()
	views := v.open
	v.open = map[string]*backupView{}
	var idle []*backupView
	for _, view := range views {
		if v.markClosed(view) {
			idle = append(idle, view)
		}
	}
	v.mu.Unlock()
	for _, view := range views {
		view.app.CloseLiveStreams()
	}
	for _, view := range idle {
		view.dispose()
	}
}

// markClosed marca o backup como fechado e diz se ninguém o usa. Chame com o `mu` preso.
func (v *backupViews) markClosed(view *backupView) bool {
	view.closed = true
	return view.inFlight == 0
}

func (view *backupView) dispose() {
	_ = view.app.pools.Close()
	_ = os.RemoveAll(view.dir)
}

// isOpen diz se o backup está aberto.
func (v *backupViews) isOpen(name string) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	_, found := v.open[name]
	return found
}

// route leva ao app do backup o pedido do admin que o abriu, e deixa o resto com a produção.
//
// O cookie sozinho não dá nada: quem pede tem de administrar, conferido no banco de PRODUÇÃO, que é onde o
// papel vale. Quem não administra segue na produção como se o cookie não existisse.
func (v *backupViews) route(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		opened, err := r.Cookie(backupCookieName)
		if err != nil || opened.Value == "" || servedByTheLiveApp(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		user, err := v.live.accountRules().sessionUser(r)
		if err != nil || !user.IsAdmin {
			next.ServeHTTP(w, r)
			return
		}
		view, err := v.acquire(opened.Value)
		if err == nil {
			defer v.release(view)
			err = view.hasAccount(r.Context(), user.ID)
		}
		if err != nil {
			v.live.log.Warn("backup: o cookie traz um backup que não abre", "backup", opened.Value, "err", err)
			http.SetCookie(w, backupCookie(v.live.cfg, "", -1))
			http.Redirect(w, r, "/admin", http.StatusSeeOther)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			refuseOnBackup(w, r)
			return
		}
		view.router.ServeHTTP(w, r)
	})
}

// servedByTheLiveApp são os caminhos que ficam na produção com um backup aberto: a administração, de onde
// se abre e se sai; o sair da conta; o modo de cor, que só grava cookie; e o que não depende de banco.
func servedByTheLiveApp(path string) bool {
	switch path {
	case "/admin", "/sair", routes.ColorMode, "/health", "/favicon.svg":
		return true
	}
	for _, prefix := range []string{"/admin/", "/static/", "/fonts/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// refuseOnBackup recusa o gesto que gravaria. No Datastar, o aviso entra na faixa do backup, que existe em
// toda página sobre ele; fora dele, é um 403 com a mesma frase.
func refuseOnBackup(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Datastar-Request") != "true" {
		httpio.WriteError(w, http.StatusForbidden, "Isto é um backup: o gesto não foi gravado.")
		return
	}
	sse := datastar.NewSSE(w, r)
	_ = sse.PatchElementTempl(ui.BackupRefusal())
}
