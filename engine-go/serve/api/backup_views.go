package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/starfederation/datastar-go/datastar"

	"t20engine/infra/db"
	"t20engine/infra/httpio"
	"t20engine/serve/web/admin"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// OS BACKUPS ABERTOS PARA CONSULTA. O admin escolhe um na lista do /admin, e cada pedido dele passa a ser
// atendido por um app INTEIRO montado sobre uma cópia do backup — o mesmo `newServer`, com a memória da
// Mesa, os tabuleiros e o barramento dele, isolados da produção.
//
// Um app por backup, e não um banco trocado por pedido no app de produção: o estado em memória (a fila, a
// presença, o tabuleiro) pertence ao servidor, e trocar só o banco misturaria a Mesa do backup com a de
// agora. E o desvio é por cookie no mesmo endereço, e não por um prefixo de caminho, porque os links das
// cenas são absolutos: com um prefixo, o primeiro clique voltaria à produção.
//
// O QUE GARANTE QUE NADA SE GRAVA são duas travas, e nenhuma depende de tela: o desvio recusa todo pedido
// que não é leitura antes de qualquer cena (`refuseOnBackup`), e o banco da cópia é somente leitura
// (`db.OpenReadOnlyCopy`). A recusa no desvio também fecha a porta que o banco não fecharia: um login sobre
// o backup conferiria a senha antiga e emitiria um JWT que vale na produção, porque a chave é a mesma.
type backupViews struct {
	live *Server
	mu   sync.Mutex
	open map[string]*backupView
}

// backupView é um backup aberto: o app sobre a cópia, e a pasta temporária dela.
type backupView struct {
	app    *Server
	router http.Handler
	db     *sql.DB
	dir    string
}

func newBackupViews(live *Server) *backupViews {
	return &backupViews{live: live, open: map[string]*backupView{}}
}

// viewOf devolve o backup aberto, abrindo-o na primeira vez. Só abre o que a lista do /admin tem: o nome
// chega de um cookie, e é a lista que impede um caminho para fora da pasta de backups.
func (v *backupViews) viewOf(name string) (*backupView, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if view, found := v.open[name]; found {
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
	app := newServer(cfg, database, v.live.catalogs, admin.BackupWhen(listed.CreatedAt))
	view := &backupView{app: app, router: app.WebRouter(), db: database, dir: dir}
	v.open[name] = view
	return view, nil
}

// hasAccount confere que a conta de quem pede existe no backup.
func (view *backupView) hasAccount(ctx context.Context, userID int64) error {
	if _, err := view.app.queries.GetUserByID(ctx, userID); err != nil {
		return fmt.Errorf("conta %d: %w", userID, admin.ErrBackupWithoutYourAccount)
	}
	return nil
}

// close fecha o backup aberto e apaga a cópia. Os fluxos ao vivo do app do backup abortam antes, como no
// encerramento do processo, senão a Mesa aberta sobre ele seguraria a conexão.
func (v *backupViews) close(name string) {
	v.mu.Lock()
	view, found := v.open[name]
	delete(v.open, name)
	v.mu.Unlock()
	if found {
		view.shut()
	}
}

// closeAll fecha todos, no encerramento do processo.
func (v *backupViews) closeAll() {
	v.mu.Lock()
	views := v.open
	v.open = map[string]*backupView{}
	v.mu.Unlock()
	for _, view := range views {
		view.shut()
	}
}

func (view *backupView) shut() {
	view.app.CloseLiveStreams()
	_ = view.db.Close()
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
		opened, err := r.Cookie(admin.BackupCookie)
		if err != nil || opened.Value == "" || servedByTheLiveApp(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		user, err := v.live.accountRules().sessionUser(r)
		if err != nil || !user.IsAdmin {
			next.ServeHTTP(w, r)
			return
		}
		view, err := v.viewOf(opened.Value)
		if err == nil {
			err = view.hasAccount(r.Context(), user.ID)
		}
		if err != nil {
			v.live.log.Warn("backup: o cookie traz um backup que não abre", "backup", opened.Value, "err", err)
			admin.ForgetBackup(w)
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
