package sheetui

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"t20engine/app/character"
	"t20engine/domain/book"
	"t20engine/infra/db/sqlcgen"
)

// OS COMANDOS DA ABA PODERES.
//
// Usar um poder e entrar numa postura são as duas escritas que a mesa faz nesta
// aba; encerrar mora nos Efeitos, onde a postura em curso aparece.

// usePower gasta um uso de um poder instantâneo (`character.Commands.UsePower`).
//
// OS DEGRAUS SÓ VALEM NO PODER QUE OS VENDE: o sinal é o mesmo do diálogo de
// postura, e um valor que sobrou dele não pode virar recusa num poder sem
// degrau.
func usePower(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	id := chi.URLParam(r, "poder")
	steps := 0
	if spec := book.ActivationOf(id, ""); spec != nil && spec.Scaling != nil && signals.PowerSteps != nil {
		steps = int(*signals.PowerSteps)
	}
	return s.commands.UsePower(r.Context(), s.caller(r), row.ID, id, character.UseChoice{
		Steps: steps, Doubled: signals.PreyFavored != nil && *signals.PreyFavored,
		OnAlly: signals.PowerOnAlly != nil && *signals.PowerOnAlly,
		HPTold: theDieFromTheTable(signals.PowerHPTotal),
	})
}

// receiveTheIncome soma ao dinheiro a renda do poder; a conta e a posse são do caso de uso.
func receiveTheIncome(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ReceiveTheIncome(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "poder"))
}

// enterStance entra numa postura, com os DEGRAUS que o diálogo escolheu (`character.Commands.EnterStance`). Os
// degraus vêm por sinal porque são o estado de um seletor na tela.
func enterStance(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	steps := 0
	if signals.PowerSteps != nil {
		steps = int(*signals.PowerSteps)
	}
	return s.commands.EnterStance(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "poder"), steps)
}

// ── AS ESCOLHAS, e a validação que virou fronteira ───────────────────────────

// pickPower escolhe um poder eletivo.
//
// O comando manda o PODER e não a lista inteira, pela razão de sempre: mandar a
// lista perde para o clique repetido e para a segunda aba aberta. Quem decide o
// estado final é o servidor, que sabe o que está gravado.
func pickPower(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickClassPower(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "poder"))
}

// pickPowerOption faz a escolha que um poder pede.
func pickPowerOption(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickPowerOption(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "poder"), pathParam(r, "opcao"))
}

// pickRaceAbility liga ou desliga uma opção da escolha de uma habilidade de
// raça — a Deformidade, o Vanguardista.
func pickRaceAbility(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickRaceAbility(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "habilidade"), pathParam(r, "opcao"))
}

// pickOriginBenefit liga ou desliga um benefício da origem.
func pickOriginBenefit(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickOriginBenefit(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "beneficio"))
}

// pickOriginPower grava o poder que um benefício marcado da origem deixa escolher ("um poder
// de combate a sua escolha", p91). Quem confere o tipo e o benefício é o `sheet.WithChoicesValid`.
func pickOriginPower(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickOriginPower(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "beneficio"), chi.URLParam(r, "poder"))
}

// pickRaceVariant escolhe a variante de uma habilidade de raça.
//
// Ela é EXCLUSIVA dentro da habilidade: escolher "resistência a fogo" tira
// "resistência a frio", porque o qareen tem uma resistência e não seis.
func pickRaceVariant(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickRaceVariant(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "variante"))
}

// pickClassChoice grava o caminho de uma classe.
func pickClassChoice(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	choice, value := chi.URLParam(r, "escolha"), chi.URLParam(r, "valor")
	if choice != "caminho" {
		return fmt.Errorf("%q não é uma escolha de classe", choice)
	}
	class, err := url.PathUnescape(chi.URLParam(r, "classe"))
	if err != nil {
		return fmt.Errorf("a classe %q não é um nome", chi.URLParam(r, "classe"))
	}
	return s.commands.PickClassPath(r.Context(), s.caller(r), row.ID, class, value)
}

// pickRaceAttributes grava a distribuição de atributo da raça.
//
// Os atributos vêm por SINAL porque são uma lista — três chaves de uma vez — e
// um caminho com três pedaços daria uma rota por combinação.
func pickRaceAttributes(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	return s.commands.DistributeRaceAttributes(r.Context(), s.caller(r), row.ID, signals.RaceAttributes)
}

// pickRaceAscendencia grava a metade escolhida de uma raça de ascendência.
func pickRaceAscendencia(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.PickAncestry(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "ascendencia"))
}
