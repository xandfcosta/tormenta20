package sheetui

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DA ABA MAGIAS.
//
// Nenhum deles decide nem grava. Aprender, esquecer e memorizar são casos de
// uso do `character.Commands`, pelo `sheetUseCase`; o Conjurar ainda passa pelo
// `character.Plays`, porque cruza a vez da mesa. O que mora aqui é de onde sai
// cada valor — a magia vem do caminho, e os aprimoramentos vêm dos sinais do
// diálogo.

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

// castSpellFromSheet conjura, cobrando o PM.
//
// A ficha COMPUTADA atravessa porque a conta do custo precisa dela inteira — os
// aprimoramentos, o teto da p224 e as reduções saem do que o motor já montou, e
// recomputá-la dentro do caso de uso faria o mesmo trabalho duas vezes no mesmo
// pedido.
func castSpellFromSheet(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	spellID := chi.URLParam(r, "magia")
	if _, known := book.SpellByID(spellID); !known {
		return fmt.Errorf("a magia %q não existe no livro", spellID)
	}
	// A HORA É PERGUNTADA ANTES e a ação é cobrada DEPOIS. A execução da
	// conjuração — a da magia, a do aprimoramento escolhido, a da Acelerada ou a
	// do ritual, respondida pelo conjurador — diz o que ela custa do turno
	// (p233), e a conjuração ainda pode ser
	// recusada pelo grimório, pela memorização ou pelo PM — cobrar antes tiraria
	// a padrão de alguém por uma magia que nunca saiu.
	powerAugments := signals.powerAugments()
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		return err
	}
	caster := sheet.CasterOf(dto)
	ritual := caster.CastsAsRitual()
	cost := caster.Spell(spellID).Execution(signals.augments(), powerAugments)
	if err := s.deps.ActionFitsOnTurn(r.Context(), row.ID, cost); err != nil {
		if ritual {
			return fmt.Errorf("como ritual, a magia leva 1 hora (p131), e ela não cabe numa cena de ação: desligue o Celebrar Ritual para conjurá-la na vez")
		}
		return err
	}
	cast, err := s.plays.Cast(r.Context(), dto, spellID, signals.augments(), powerAugments, signals.spellHandTotals())
	if err != nil {
		return err
	}
	if err := s.deps.SpendActionOnTurn(r.Context(), row.ID, cost); err != nil {
		return err
	}
	return s.deps.PublishSpellCast(r.Context(), s.caller(r), row.ID, cast)
}
