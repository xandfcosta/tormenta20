package sheetui

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"t20engine/infra/db/sqlcgen"
)

// passesThePartner passa o parceiro a outro personagem da campanha (`character.Commands.LendPartner`).
func passesThePartner(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	ally, err := strconv.ParseInt(chi.URLParam(r, "aliado"), 10, 64)
	if err != nil {
		return fmt.Errorf("o aliado %q não é um número", chi.URLParam(r, "aliado"))
	}
	return s.commands.LendPartner(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "parceiro"), ally)
}

// callsThePartnerBack traz de volta o parceiro passado (`character.Commands.CallPartnerBack`).
func callsThePartnerBack(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.CallPartnerBack(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "parceiro"))
}

// returnsTheBorrowed dispensa o parceiro que outro passou (`character.Commands.ReturnBorrowedPartner`).
func returnsTheBorrowed(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	loan, err := strconv.ParseInt(chi.URLParam(r, "emprestimo"), 10, 64)
	if err != nil {
		return fmt.Errorf("o empréstimo %q não é um número", chi.URLParam(r, "emprestimo"))
	}
	return s.commands.ReturnBorrowedPartner(r.Context(), s.caller(r), row.ID, loan)
}
