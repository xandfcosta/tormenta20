package sheetui

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DA ABA MAGIAS.
//
// Nenhum deles decide nem grava: aprender, esquecer, memorizar e conjurar são
// casos de uso do `character.Commands`, pelo `sheetUseCase`. O que mora aqui é
// de onde sai cada valor — a magia vem do caminho, e os aprimoramentos vêm dos
// sinais do diálogo.

func learnSpell(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	_, err := s.commands.LearnSpell(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "magia"))
	return err
}

func forgetSpell(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ForgetSpell(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "magia"))
}

func toggleMemorized(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ToggleMemorized(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "magia"))
}

// castSpellFromSheet conjura, com os aprimoramentos do diálogo (`character.Commands.Cast`).
func castSpellFromSheet(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	catalyst, err := signals.catalystItem()
	if err != nil {
		return err
	}
	return s.commands.Cast(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "magia"),
		sheet.CastPicks{
			Augments: signals.augments(), PowerAugments: signals.powerAugments(),
			Variety: signals.SpellVariety, Partners: signals.spellPartners(), CatalystItem: catalyst,
		}, signals.spellHandTotals())
}
