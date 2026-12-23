package sheetui

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"t20engine/infra/db/sqlcgen"
)

// mountsThePartner monta o parceiro da chave, na folha do poder que o dá (`character.Commands.Mount`).
func mountsThePartner(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.Mount(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "parceiro"))
}

// dismounts desmonta, na aba Efeitos (`character.Commands.Dismount`).
func dismounts(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.Dismount(r.Context(), s.caller(r), row.ID)
}
