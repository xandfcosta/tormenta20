package sheetui

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// mountsThePartner monta o parceiro da chave, na folha do poder que o dá. É ação de movimento (p261), perguntada
// ao turno antes e cobrada depois, como a Forma Selvagem: a montaria ainda pode ser recusada pelo tamanho.
func mountsThePartner(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	dto, err := s.deps.LoadCharacter(r.Context(), row)
	if err != nil {
		return err
	}
	if err := s.deps.ActionFitsOnTurn(r.Context(), row.ID, engine.ActionMovement); err != nil {
		return err
	}
	if err := s.plays.Mount(r.Context(), row, dto, chi.URLParam(r, "parceiro")); err != nil {
		return err
	}
	return s.deps.SpendActionOnTurn(r.Context(), row.ID, engine.ActionMovement)
}

// dismounts desmonta, na aba Efeitos, onde a montaria em vigor aparece. Também é ação de movimento (p261).
func dismounts(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	if err := s.deps.ActionFitsOnTurn(r.Context(), row.ID, engine.ActionMovement); err != nil {
		return err
	}
	if err := s.plays.Dismount(r.Context(), row); err != nil {
		return err
	}
	return s.deps.SpendActionOnTurn(r.Context(), row.ID, engine.ActionMovement)
}
