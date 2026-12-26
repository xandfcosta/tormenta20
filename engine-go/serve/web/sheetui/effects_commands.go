package sheetui

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DA ABA EFEITOS.
//
// Quase todos são casos de uso do `character.Commands`, que conferem quem pede, decidem, gravam e avisam a Mesa,
// e passam pelo `sheetUseCase`; aqui fica de onde sai cada valor. O dado da vez é a exceção: ele publica na mesa,
// e vai com as ações.

// toggleBookCondition liga ou desliga UMA condição do livro (p394-395). Ver `character.Commands.ToggleBookCondition`.
func toggleBookCondition(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ToggleBookCondition(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "cond"))
}

// applySpellBuff aplica o bônus de uma magia, na duração que a linha do escolhedor trouxe no endereço (vazia é a
// do verbete). Quem recusa a duração que a magia não tem é o caso de uso: o endereço se escreve à mão.
func applySpellBuff(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	query := r.URL.Query()
	_, err := s.commands.ApplySpellBuff(
		r.Context(), s.caller(r), row.ID, chi.URLParam(r, "magia"), query.Get("duracao"), query.Get("escolha"))
	return err
}

// endAppliedEffect encerra um efeito em curso.
func endAppliedEffect(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	id, err := strconv.ParseInt(chi.URLParam(r, "efeito"), 10, 64)
	if err != nil {
		return fmt.Errorf("o efeito %q não é um número", chi.URLParam(r, "efeito"))
	}
	return s.commands.EndAppliedEffect(r.Context(), s.caller(r), row.ID, id)
}

// dismissSpellPartner manda embora um parceiro da magia em vigor (`character.Commands.DismissPartner`).
func dismissSpellPartner(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	effectID, position, err := spellPartnerPlaceIn(r)
	if err != nil {
		return err
	}
	return s.commands.DismissPartner(r.Context(), s.caller(r), row.ID, effectID, position)
}

// helpsAnAlly e helpsTheCaster são quem o parceiro da magia passa a ajudar, no endereço do gesto.
const (
	helpsAnAlly    = "aliado"
	helpsTheCaster = "voce"
)

// sendSpellPartnerToHelp diz quem o parceiro da magia ajuda (`character.Commands.SetPartnerHelp`).
func sendSpellPartnerToHelp(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	effectID, position, err := spellPartnerPlaceIn(r)
	if err != nil {
		return err
	}
	who := chi.URLParam(r, "quem")
	if who != helpsAnAlly && who != helpsTheCaster {
		return fmt.Errorf("o parceiro ajuda %q ou %q, e veio %q", helpsAnAlly, helpsTheCaster, who)
	}
	return s.commands.SetPartnerHelp(r.Context(), s.caller(r), row.ID, effectID, position, who == helpsAnAlly)
}

// spellPartnerPlaceIn é o lugar do parceiro no endereço: a linha em vigor e a posição nela (`effectPartnerPlace`).
func spellPartnerPlaceIn(r *http.Request) (effectID, position int64, err error) {
	if effectID, err = strconv.ParseInt(chi.URLParam(r, "efeito"), 10, 64); err != nil {
		return 0, 0, fmt.Errorf("o efeito %q não é um número", chi.URLParam(r, "efeito"))
	}
	if position, err = strconv.ParseInt(chi.URLParam(r, "posicao"), 10, 64); err != nil {
		return 0, 0, fmt.Errorf("a posição do parceiro %q não é um número", chi.URLParam(r, "posicao"))
	}
	return effectID, position, nil
}

// rollTurnFromSheet rola o dado da vez da magia em vigor (`character.Commands.RollTurn`). A versão vem do
// endereço, que é o botão que quem joga apertou; o total da mão, dos sinais do diálogo, pelos mesmos campos da
// conjuração.
func rollTurnFromSheet(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	id, err := strconv.ParseInt(chi.URLParam(r, "efeito"), 10, 64)
	if err != nil {
		return fmt.Errorf("o efeito %q não é um número", chi.URLParam(r, "efeito"))
	}
	return s.commands.RollTurn(r.Context(), s.caller(r), row.ID, id, r.URL.Query().Get("versao"), signals.spellHandTotals())
}

// endStance encerra uma postura, com o que ela concedeu. Ver `character.Commands.EndStance`.
func endStance(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.EndStance(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "poder"))
}

// declares liga uma declaração pela flag: o gesto da Forma Ágil, que mora no card da Forma Selvagem e não
// num poder com Usar. Ver `character.Commands.Declare`.
func declares(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.Declare(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "flag"))
}

// endDeclaration desfaz o Usar de uma declaração — o Estilo de Duas Armas usado por engano. Usar é dos
// Poderes e das Ações; aqui só se desfaz.
func endDeclaration(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.EndDeclaration(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "flag"))
}

// toggleSituational liga ou desliga um condicional de contexto. Quem confere se a chave é uma que ESTA ficha
// oferece é o caso de uso — a tela esconder não basta.
func toggleSituational(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	key := ""
	if signals.Status != nil {
		key = *signals.Status
	}
	degrees := 0
	if signals.ConditionalDegrees != nil {
		degrees = *signals.ConditionalDegrees
	}
	return s.commands.ToggleSituational(r.Context(), s.caller(r), row.ID, key, degrees)
}

// setSituationalDegrees escolhe quantos degraus do poder estão pagos, e LIGA o
// situacional com eles (p53).
//
// Ele não alterna: escolher um degrau é dizer que o PM foi gasto, e alternar
// faria o seletor desligar o que ele acabou de escolher.
func setSituationalDegrees(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	key, degrees := "", 0
	if signals.Status != nil {
		key = *signals.Status
	}
	if signals.ConditionalDegrees != nil {
		degrees = *signals.ConditionalDegrees
	}
	return s.commands.SetSituationalDegrees(r.Context(), s.caller(r), row.ID, key, degrees)
}
