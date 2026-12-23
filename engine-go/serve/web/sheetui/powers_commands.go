package sheetui

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"t20engine/app/character"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// OS COMANDOS DA ABA PODERES.
//
// Usar um poder e entrar numa postura são as duas escritas que a mesa faz nesta
// aba; encerrar mora nos Efeitos, onde a postura em curso aparece.

// usePower gasta um uso de um poder instantâneo: cobra o PM, soma o contador e
// cobra do turno a ação que o poder pede — a Marca da Presa custa movimento
// (p50), pela mesma pergunta-antes-e-cobrança-depois do `enterStance`.
//
// OS DEGRAUS SÓ VALEM NO PODER QUE OS VENDE: o sinal é o mesmo do diálogo de
// postura, e um valor que sobrou dele não pode virar recusa num poder sem
// degrau.
func usePower(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	id := chi.URLParam(r, "poder")
	// A FICHA VEM ANTES DO PREÇO: a ação do poder é a de quem o usa, e um item empunhado a muda
	// (`book.ActivationHeld`).
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		return err
	}
	spec := book.ActivationOf(id, "")
	cost := engine.ActionFree
	steps := 0
	if spec != nil {
		cost = activationCost(*spec, dto)
	}
	if spec != nil && spec.Scaling != nil && signals.PowerSteps != nil {
		steps = int(*signals.PowerSteps)
	}
	if err := s.deps.ActionFitsOnTurn(r.Context(), row.ID, cost); err != nil {
		return err
	}
	givesMovement := spec != nil && spec.GivesMovement
	if givesMovement {
		if err := s.deps.MovementFitsOnTurn(r.Context(), row.ID); err != nil {
			return err
		}
	}
	choice := character.UseChoice{
		Steps: steps, Doubled: signals.PreyFavored != nil && *signals.PreyFavored,
		OnAlly: signals.PowerOnAlly != nil && *signals.PowerOnAlly,
		HPTold: theDieFromTheTable(signals.PowerHPTotal),
	}
	hpPaid, err := s.plays.UsePower(r.Context(), row, dto, id, choice)
	if err != nil {
		return err
	}
	// O PV QUE O USO CUSTOU vai à faixa da mesa, como o dado da magia.
	if hpPaid != nil {
		if err := s.deps.PublishSpellCast(r.Context(), s.caller(r), row.ID, *hpPaid); err != nil {
			return err
		}
	}
	if err := s.deps.SpendActionOnTurn(r.Context(), row.ID, cost); err != nil || !givesMovement {
		return err
	}
	return s.deps.GiveMovementOnTurn(r.Context(), row.ID)
}

// receiveTheIncome soma ao dinheiro a renda do poder; a conta e a posse são do caso de uso.
func receiveTheIncome(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ReceiveTheIncome(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "poder"))
}

// enterStance entra numa postura, com os DEGRAUS que o diálogo escolheu.
//
// Os degraus vêm por sinal porque são o estado de um seletor na tela; o resto do
// gesto — a decisão, o PM, o registro do pagamento e os condicionais — é do
// caso de uso, numa transação (ver o `app/character/stance.go`).
func enterStance(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	powerID := chi.URLParam(r, "poder")
	// ASSUMIR UMA POSTURA CUSTA DO TURNO, e quanto é da postura: livre na Fúria
	// (p40), padrão na Inspiração (p44), MOVIMENTO nas Posturas de Combate
	// (p54). Até as Posturas chegarem, as duas que existiam eram livre e
	// padrão, e a padrão nunca foi cobrada — o custo passou despercebido
	// porque a livre não cobra nada.
	//
	// A HORA É PERGUNTADA ANTES e a ação é cobrada DEPOIS, pela razão que a
	// conjuração já tem escrita: entrar ainda pode ser recusado pelo PM ou
	// pelos degraus, e cobrar antes tiraria o movimento de alguém por uma
	// postura que não subiu.
	dto, err := s.deps.LoadRebuilt(r.Context(), row)
	if err != nil {
		return err
	}
	cost := stanceActionCost(powerID, dto)
	if err := s.deps.ActionFitsOnTurn(r.Context(), row.ID, cost); err != nil {
		return err
	}
	steps := 0
	if signals.PowerSteps != nil {
		steps = int(*signals.PowerSteps)
	}
	if err := s.plays.EnterStance(r.Context(), row, dto, powerID, steps); err != nil {
		return err
	}
	return s.deps.SpendActionOnTurn(r.Context(), row.ID, cost)
}

// stanceActionCost é o que ASSUMIR aquela postura custa do turno a esta ficha.
//
// Postura desconhecida cai em LIVRE, que não cobra nada: quem recusa a postura
// que não existe é o `EnterStance`, com a frase dele, e recusar aqui daria
// duas mensagens para o mesmo não.
func stanceActionCost(powerID string, dto sheet.CharacterDTO) engine.ActionCost {
	stance, found := book.StancesFromCatalog()[powerID]
	if !found {
		return engine.ActionFree
	}
	spec := book.ActivationOf(stance.ID, "")
	if spec == nil {
		return engine.ActionFree
	}
	return activationCost(*spec, dto)
}

// activationCost é a ação que o poder custa a esta ficha, com o que os itens empunhados mudam nela
// (o Alaúde Élfico, p158). Ação vazia é LIVRE.
func activationCost(spec book.Activation, dto sheet.CharacterDTO) engine.ActionCost {
	held, _ := book.ActivationHeld(spec, dto.WieldedCatalogIDs())
	if held.Action == "" {
		return engine.ActionFree
	}
	return engine.ActionCost(held.Action)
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
