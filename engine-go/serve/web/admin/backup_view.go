package admin

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/serve/web/ui"
)

// O ADMIN NAVEGA SOBRE UM BACKUP: o Abrir grava qual, num cookie só do navegador dele, e quem leva cada
// pedido ao app montado sobre o backup é o hospedeiro. Esta cena só abre e sai.

var (
	// ErrBackupNotListed é o nome que a lista de backups não tem.
	ErrBackupNotListed = errors.New("o backup não está na lista")
	// ErrBackupWithoutYourAccount é o backup de antes de a conta de quem pede existir.
	ErrBackupWithoutYourAccount = errors.New("a conta de quem pede não existe no backup")
)

// handleOpenBackup abre o backup e leva o admin ao Hub dele.
//
// O cookie sai ANTES do `NewSSE`, que manda os cabeçalhos: depois dele, um `SetCookie` some sem erro.
func (s Scene) handleOpenBackup(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "arquivo")
	opened, err := s.deps.OpenBackup(r.Context(), name, s.deps.CurrentUserID(r))
	if err != nil {
		sse := datastar.NewSSE(w, r)
		_ = sse.MarshalAndPatchSignals(ui.SignalPatch{}.Text("error", openBackupRefusal(name, err)))
		return
	}
	http.SetCookie(w, opened)
	_ = datastar.NewSSE(w, r).Redirect("/")
}

// openBackupRefusal diz por que o backup não abriu, com o nome dele.
func openBackupRefusal(name string, err error) string {
	switch {
	case errors.Is(err, ErrBackupNotListed):
		return "O backup " + name + " não está na lista."
	case errors.Is(err, ErrBackupWithoutYourAccount):
		return "A sua conta não existe neste backup: ele é de antes de ela ser criada."
	}
	return "Não consegui abrir o backup " + name + ": " + err.Error()
}

// handleLeaveBackup fecha o backup e volta à administração.
//
// É GET porque o Sair é link na faixa de toda página, e o que ele muda é só o cookie de quem clicou e uma
// cópia temporária: nada do banco.
func (s Scene) handleLeaveBackup(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, s.deps.LeaveBackup(r))
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

// openBackupAction é o gesto do Abrir de um backup. O nome vem do disco, então ele entra escapado no caminho
// e sem aspa simples, que fecharia a string do Datastar.
func openBackupAction(name string) string {
	return "@post('/admin/backup/" + strings.ReplaceAll(url.PathEscape(name), "'", "%27") + "/abrir')"
}
