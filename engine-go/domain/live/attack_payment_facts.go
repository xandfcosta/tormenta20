package live

import (
	"errors"
	"fmt"
	"slices"
)

// OS FATOS DO QUE O GOLPE PAGA E DEVOLVE (decisão do dono: a proposta paga ao nascer, e o cancelamento do mestre
// devolve). Um por decisão: o ataque extra e a manobra em seguida gastos na vez, o rolar de novo, o recibo do que
// a proposta pagou, o cancelamento, e o que ele devolve. A ação gasta e devolvida é o `TurnActionsSpent`, os
// vitais são o `EntryVitalsSet`, e a vez da rodada do encanto é o `OncePerRoundUsed` — os fatos de sempre.

// ExtraStrikeTaken é o ataque extra gasto na vez, com a pata dele quando há (p137): a contagem é pela fonte.
type ExtraStrikeTaken struct {
	Entries []string `json:"entries"`
}

func (ExtraStrikeTaken) FactKind() string { return "extra-strike-taken" }

func (f ExtraStrikeTaken) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o ataque extra", func(scene *Scene) error {
		scene.ExtraStrikesUsed = append(slices.Clone(scene.ExtraStrikesUsed), f.Entries...)
		return nil
	})
}

// TakeExtraStrike confere o ataque extra na vez e o conta. Ele não gasta ação.
//
// Fato: `ExtraStrikeTaken`.
func TakeExtraStrike(st *SessionRuntimeState, attack PendingAttack) ([]SessionFact, error) {
	if !st.CountsRounds() || st.Scene.ExtraStrikeEntry == "" || st.Scene.ExtraStrikeEntry != attack.AttackerEntryID ||
		!AttackerOnTurn(st, attack) {
		return nil, fmt.Errorf("o ataque com %s vem depois de agredir nesta vez, e da resposta do mestre", attack.Weapon)
	}
	scene := st.Scene
	if attack.ExtraIsStyle {
		if scene.ExtraStyle != attack.ExtraOf {
			return nil, fmt.Errorf("o ataque adicional com %s pede o estilo ligado antes de agredir (p125), porque o -2 vale nos dois", attack.Weapon)
		}
		if sameWeapon := scene.ExtraStyleItem == attack.StyleItem; sameWeapon == attack.ExtraOtherWeapon {
			if attack.ExtraOtherWeapon {
				return nil, fmt.Errorf("o ataque adicional é um com cada arma (p125), e %s acabou de atacar: use a outra arma", attack.Weapon)
			}
			return nil, fmt.Errorf("o disparo adicional é com a mesma arma do primeiro (p125), e ele não foi com %s", attack.Weapon)
		}
	} else if scene.ExtraStrikeBarred == attack.ExtraOf {
		return nil, fmt.Errorf("o ataque extra com %s pede que o golpe tenha sido com outra arma", attack.Weapon)
	}
	if attack.ExtraNeedsUnarmed && !scene.ExtraOpenedUnarmed {
		return nil, fmt.Errorf("o Golpe Relâmpago vem depois de agredir com um ataque desarmado (p76), e o golpe desta vez foi armado")
	}
	if timesIn(scene.ExtraStrikesUsed, attack.ExtraOf) >= attack.ExtraLimit {
		return nil, fmt.Errorf("o ataque extra com %s é uma vez por rodada", attack.Weapon)
	}
	// A PATA entra na mesma lista, numa entrada só dela: a contagem pela fonte continua exata, e as Ações leem as
	// duas do mesmo sinal.
	if attack.ExtraLimb != "" && timesIn(scene.ExtraStrikesUsed, attack.ExtraLimb) >= attack.ExtraLimbLimit {
		return nil, fmt.Errorf("o ataque extra das patas é um com cada uma (p137), e %s já atacou nesta rodada", attack.Weapon)
	}
	taken := ExtraStrikeTaken{Entries: []string{attack.ExtraOf}}
	if attack.ExtraLimb != "" {
		taken.Entries = append(taken.Entries, attack.ExtraLimb)
	}
	return []SessionFact{taken}, nil
}

// timesIn é quantas vezes a entrada aparece nos extras da vez.
func timesIn(used []string, entry string) int {
	times := 0
	for _, each := range used {
		if each == entry {
			times++
		}
	}
	return times
}

// AttackerOnTurn diz se quem ataca é a linha da vez em curso.
func AttackerOnTurn(st *SessionRuntimeState, attack PendingAttack) bool {
	onTurn := st.EntryOnTurn()
	return onTurn != nil && onTurn.ID == attack.AttackerEntryID
}

// FollowUpTaken é a manobra em seguida aberta, gasta pelo gesto que a fez.
type FollowUpTaken struct{}

func (FollowUpTaken) FactKind() string { return "follow-up-taken" }

func (FollowUpTaken) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "a manobra em seguida", func(scene *Scene) error {
		if scene.FollowUpOpen == nil {
			return errors.New("não há manobra em seguida aberta para gastar")
		}
		scene.FollowUpOpen = nil
		return nil
	})
}

// TakeFollowUp confere a manobra em seguida aberta e a gasta. Ela não gasta ação.
//
// Fato: `FollowUpTaken`.
func TakeFollowUp(st *SessionRuntimeState, attack PendingAttack) ([]SessionFact, error) {
	taken := attack.FollowUpOf
	if !st.CountsRounds() || !AttackerOnTurn(st, attack) {
		return nil, fmt.Errorf("%s: a manobra em seguida é na vez de quem a abriu", taken.Name)
	}
	open := st.Scene.FollowUpOpen
	if open == nil || open.EntryID != attack.AttackerEntryID || open.PowerID != taken.PowerID {
		return nil, fmt.Errorf("%s: a manobra em seguida vem %s, nesta vez", taken.Name, taken.When)
	}
	if open.TargetID != attack.TargetEntryID {
		return nil, fmt.Errorf("%s: a manobra em seguida é contra o mesmo alvo do gesto que a abriu", taken.Name)
	}
	return []SessionFact{FollowUpTaken{}}, nil
}

// AttackPaidFor é o recibo do que o golpe na mesa pagou até aqui — a ação, o PM do impulso e dos "rolar de novo",
// o PV da Tumular —, inteiro: é ele que o cancelamento lê para devolver.
type AttackPaidFor struct {
	Paid AttackPaid `json:"paid"`
}

func (AttackPaidFor) FactKind() string { return "attack-paid" }

func (f AttackPaidFor) applyTo(st *SessionRuntimeState) error {
	return changedAttack(st, "o recibo do golpe", func(attack *PendingAttack) error {
		paid := f.Paid
		attack.Paid = &paid
		return nil
	})
}

// PayForAttack decide o recibo do golpe na mesa.
//
// Fato: `AttackPaidFor`.
func PayForAttack(st *SessionRuntimeState, paid AttackPaid) ([]SessionFact, error) {
	if st.PendingAttack == nil {
		return nil, errors.New("o recibo é de um golpe na mesa, e não há nenhum")
	}
	return []SessionFact{AttackPaidFor{Paid: paid}}, nil
}

// AttackRerolled é o golpe com o dado do "rolar de novo" (p226). O recibo fica o da mesa, e o PM deste rolar de
// novo entra nele pelo `AttackPaidFor` que vem depois.
type AttackRerolled struct {
	Attack PendingAttack `json:"attack"`
}

func (AttackRerolled) FactKind() string { return "attack-rerolled" }

func (f AttackRerolled) applyTo(st *SessionRuntimeState) error {
	open := st.PendingAttack
	if open == nil {
		return errors.New("o rolar de novo é de um golpe na mesa, e não há nenhum")
	}
	if open.Ruling != "" {
		return fmt.Errorf("o golpe já foi decidido (%s), e rolar de novo vale antes", open.Ruling)
	}
	attack := f.Attack
	attack.Paid = open.Paid
	st.PendingAttack = &attack
	return nil
}

// AttackCancelled é o golpe que saiu da mesa sem ferir ninguém: o cancelamento do mestre antes da resposta, ou
// quem atacou fechando o golpe encerrado. O que ele devolve vem nos fatos seguintes.
type AttackCancelled struct{}

func (AttackCancelled) FactKind() string { return "attack-cancelled" }

func (AttackCancelled) applyTo(st *SessionRuntimeState) error {
	if st.PendingAttack == nil {
		return errors.New("não há golpe na mesa para cancelar")
	}
	st.PendingAttack = nil
	return nil
}

// ExtraStrikeGivenBack é o ataque extra que o cancelamento devolveu à vez: ele não aconteceu.
type ExtraStrikeGivenBack struct {
	Entries []string `json:"entries"`
}

func (ExtraStrikeGivenBack) FactKind() string { return "extra-strike-given-back" }

func (f ExtraStrikeGivenBack) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o ataque extra devolvido", func(scene *Scene) error {
		used := slices.Clone(scene.ExtraStrikesUsed)
		for _, entry := range f.Entries {
			at := slices.Index(used, entry)
			if at < 0 {
				return fmt.Errorf("o ataque extra %q não foi gasto nesta vez", entry)
			}
			used = slices.Delete(used, at, at+1)
		}
		scene.ExtraStrikesUsed = used
		return nil
	})
}

// GiveTheTurnBack decide o que o golpe cancelado devolve à vez: o ataque extra, a manobra em seguida e as ações.
// Só ao turno de onde elas saíram: na vez de outra pessoa, ou na rodada seguinte, seriam uma ação a mais que
// ninguém pagou.
//
// Fato: `ExtraStrikeGivenBack`, `FollowUpOpened`, `TurnActionsSpent`.
func GiveTheTurnBack(st *SessionRuntimeState, open PendingAttack) ([]SessionFact, error) {
	if !PaidInThisTurn(st, open) {
		return nil, nil
	}
	var back []SessionFact
	var extras []string
	for _, entry := range []string{open.ExtraOf, open.ExtraLimb} {
		if entry != "" && slices.Contains(st.Scene.ExtraStrikesUsed, entry) {
			extras = append(extras, entry)
		}
	}
	if len(extras) > 0 {
		back = append(back, ExtraStrikeGivenBack{Entries: extras})
	}
	if taken := open.FollowUpOf; taken != nil {
		back = append(back, FollowUpOpened{Open: OpenFollowUp{FollowUp: *taken, EntryID: open.AttackerEntryID, TargetID: open.TargetEntryID}})
	}
	scene, paid := st.Scene, open.Paid
	actions, err := SpendTurnActions(st, scene.StandardLeft || paid.Standard, scene.MovementLeft || paid.Movement,
		scene.ExtraMovementLeft || paid.ExtraMovement)
	if err != nil {
		return nil, err
	}
	return append(back, actions...), nil
}

// OncePerRoundGivenBack é o gasto de uma vez por rodada que o golpe cancelado devolveu: ele não aconteceu.
type OncePerRoundGivenBack struct {
	EntryID string `json:"entryId"`
	Key     string `json:"key"`
}

func (OncePerRoundGivenBack) FactKind() string { return "once-per-round-given-back" }

func (f OncePerRoundGivenBack) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o gasto de uma vez por rodada devolvido", func(scene *Scene) error {
		at := slices.Index(scene.OncePerRoundUsed, f.EntryID+"|"+f.Key)
		if at < 0 {
			return fmt.Errorf("a linha %q não gastou %q nesta rodada", f.EntryID, f.Key)
		}
		scene.OncePerRoundUsed = slices.Delete(slices.Clone(scene.OncePerRoundUsed), at, at+1)
		return nil
	})
}

// GiveOncePerRoundBack decide devolver o gasto `key` de uma vez por rodada da linha. O que não foi gasto não tem o
// que devolver.
//
// Fato: `OncePerRoundGivenBack`.
func GiveOncePerRoundBack(st *SessionRuntimeState, entryID, key string) ([]SessionFact, error) {
	if !UsedOncePerRound(st, entryID, key) {
		return nil, nil
	}
	return []SessionFact{OncePerRoundGivenBack{EntryID: entryID, Key: key}}, nil
}
