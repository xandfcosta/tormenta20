package session

import (
	"context"

	"t20engine/domain/live"
	"t20engine/infra/events"
)

// AS MUTAÇÕES DO ATAQUE PROPOSTO (ALE-364).
//
// Elas moram fora do `store.go` porque têm outra razão para mudar: o resto do
// store é a fila e os vitais, e isto é o ciclo propor-confirmar-cancelar de um
// gesto de combate. O que as junta a ele é o mesmo estado de sessão, e não o
// mesmo assunto. O pagamento da proposta mora em `attack_payment.go`.

// RecordRoll guarda uma rolagem que a mesa só informa — o teste (p220-221), o disparo do encanto ou a magia
// conjurada (ver GLOSSARY, **rolagem informada**) — no lugar da última do mesmo tipo.
//
// Ele mora neste arquivo e não num irmão porque é a MESMA pergunta que as
// mutações do ataque respondem — "o que a mesa acabou de rolar?" —, e a
// diferença é que este não tem ciclo: não há propor, confirmar nem cancelar.
//
// O EVENTO é o do ataque rolado, e isso é deliberado: o que ele diz à mesa é
// "alguém rolou um dado, redesenhe", e inventar um segundo evento para a mesma
// frase faria todo ouvinte assinar os dois.
//
// O disparo que COBRA (a vez, a ação e o PM) não passa por aqui, e sim pelo `FireBlast`, que grava na mesma
// transação da cobrança.
func (st *Store) RecordRoll(
	ctx context.Context, sessionID int64, roll live.InformedRoll,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.RecordRoll(s, roll) })
}

// RecordRollAcross põe a mesma rolagem informada em cada sessão de `sessionIDs`, numa transação só. Quem rola pela
// ficha aparece em toda sessão em curso das campanhas dele, e uma campanha pode ter mais de uma: gravada uma por
// vez, a recusa da segunda deixaria a rolagem na primeira (tudo-ou-nada, ADR 0002).
//
//	err := st.RecordRollAcross(ctx, []int64{4, 9}, live.SkillTestRoll{Who: "Kael", Skill: "Percepção", Total: 17})
func (st *Store) RecordRollAcross(ctx context.Context, sessionIDs []int64, roll live.InformedRoll) error {
	if len(sessionIDs) == 0 {
		return nil
	}
	return st.gestureTx.Do(ctx, "pôr a rolagem nas sessões", func(ctx context.Context) error {
		for _, sessionID := range sessionIDs {
			if _, err := st.RecordRoll(ctx, sessionID, roll); err != nil {
				return err
			}
		}
		return nil
	})
}

// CommitAttack aplica o dano do provisório, o tira da mesa e dá a cada lado o que o golpe encerrado deixa, tudo no
// mesmo commit: o golpe sem o dano, ou o dano sem a guarda aberta, seriam metades de um gesto.
//
// Quando há FICHA atrás da linha, o dano sai dela, drenando o PV temporário; no NPC, a linha é o registro.
//
// O ALVO-PEÇA tem o PV no TABULEIRO: `damagePiece` decide o que o mapa grava ao lado, chamado só quando o golpe foi numa
// peça.
//
// A CONDIÇÃO DA MANOBRA NÃO POUSA AQUI, e a ausência é a regra: o sistema INFORMA, o mestre DECIDE. O que o livro prevê
// chega à mesa no provisório (`ConditionOnAWin`), e o mestre marca a condição no gesto que já existe para isso.
//
//	after, err := sessions.CommitAttack(ctx, 9, gm, func(tokenID string, damage int) (session.Beside, error) { … })
func (st *Store) CommitAttack(
	ctx context.Context, sessionID int64, who live.Attacker,
	damagePiece func(tokenID string, damage int) (Beside, error),
) (*live.SessionRuntimeState, error) {
	return st.DecideWith(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, Beside, error) {
			attack, err := live.AttackToCommit(s, who)
			if err != nil {
				return nil, nil, err
			}
			sheets := st.sheets.OpenSheets()
			d := draftOf(s)
			dropped, err := damagesTheTarget(ctx, d, sheets, attack)
			if err != nil {
				return nil, nil, err
			}
			if err := d.takeWithWhatItOpens(live.ClearCommittedAttack(d.draft, who)); err != nil {
				return nil, nil, err
			}
			if err := leavesAfterTheStrike(ctx, d, sheets, attack, dropped); err != nil {
				return nil, nil, err
			}
			if attack.TargetTokenID == "" || attack.Damage <= 0 {
				return d.facts, sheets.Record, nil
			}
			recordPiece, err := damagePiece(attack.TargetTokenID, attack.Damage)
			if err != nil {
				return nil, nil, err
			}
			return d.facts, func(ctx context.Context) error {
				if err := recordPiece(ctx); err != nil {
					return err
				}
				return sheets.Record(ctx)
			}, nil
		})
}

// damagesTheTarget tira do alvo na fila o dano do golpe, e diz se ele CAIU A 0 com isso: "reduz um inimigo a 0 PV"
// (p42) é uma transição, e quem já estava a zero não caiu de novo.
//
// O NÃO LETAL VIAJA COM A PANCADA: a arma Piedosa (p336) derruba e não mata, e a parcela não passa do que o alvo de
// fato perdeu, porque a RD pode ter comido parte do dano.
func damagesTheTarget(
	ctx context.Context, d *draftDecisions, sheets live.GestureSheets, attack live.PendingAttack,
) (bool, error) {
	if attack.Damage <= 0 || attack.TargetTokenID != "" {
		return false, nil
	}
	before, err := hitPointsOf(ctx, d.draft, sheets, attack.TargetEntryID)
	if err != nil {
		return false, err
	}
	loss := live.PtrInt64(int64(-attack.Damage))
	if err := d.take(shiftsTheEntry(ctx, d.draft, sheets, attack.TargetEntryID, loss, nil,
		int64(min(attack.NonLethal, attack.Damage)))); err != nil {
		return false, err
	}
	after, err := hitPointsOf(ctx, d.draft, sheets, attack.TargetEntryID)
	if err != nil || before == nil || after == nil {
		return false, err
	}
	return *before > 0 && *after <= 0, nil
}

// RuleAttack guarda a decisão do mestre sobre o golpe. O acerto e o crítico pedem o dano e tiram a dose da arma: se
// ela já não estiver lá, o golpe segue sem dose, porque o acerto é do mestre e não depende dela.
//
// O ERRO É UM DESFECHO: ele encerra o golpe e deixa o que o ✓ deixaria, e a ação e o PM que a proposta pagou ficam
// pagos — agredir é ação padrão (p233), e errar não a devolve. O provisório do erro FICA, com a decisão, para o
// jogador ler "o mestre disse: errou"; o próximo ataque o substitui, e quem atacou pode tirá-lo da mesa.
func (st *Store) RuleAttack(
	ctx context.Context, sessionID int64, who live.Attacker, ruling string, toRoll *live.DamageToRoll,
) (*live.SessionRuntimeState, error) {
	if ruling == live.RulingMiss {
		return st.settlesByRuling(ctx, sessionID, func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.RuleAttack(s, who, ruling, nil)
		})
	}
	return st.decideWithSheets(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.RuleAttack(d.draft, who, ruling, toRoll)); err != nil {
				return nil, err
			}
			return d.facts, spendsTheDose(ctx, d, sheets)
		})
}

// spendsTheDose tira da arma a dose da Injeção Alquímica do golpe (p165), e são duas decisões do dono: ela sai quando
// o mestre diz que acertou, e volta se o ataque for cancelado depois disso.
func spendsTheDose(ctx context.Context, d *draftDecisions, sheets live.GestureSheets) error {
	dose, attacker := d.draft.PendingAttack.Dose, attackerCharacterOf(d.draft)
	if dose == nil {
		return nil
	}
	spent := false
	if attacker != nil {
		gone, err := sheets.IsGone(ctx, *attacker)
		if err != nil {
			return err
		}
		if !gone {
			if spent, err = sheets.SpendDose(ctx, *attacker, dose.ItemID, dose.CatalogID); err != nil {
				return err
			}
		}
	}
	return d.take(live.SpendAttackDose(d.draft, spent))
}

// RecordAttackDamage guarda o dano rolado depois da decisão. Ninguém perde PV
// aqui: o dano pousa no ✓ do mestre.
func (st *Store) RecordAttackDamage(
	ctx context.Context, sessionID int64, who live.Attacker, rolled live.PendingAttack,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.RecordAttackDamage(s, who, rolled)
		})
}

// ChooseDamageLine marca a linha do dano que quem atacou vai rolar (a Arma Improvisada, a Chave, p76).
func (st *Store) ChooseDamageLine(
	ctx context.Context, sessionID int64, who live.Attacker, line string,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.ChooseDamageLine(s, who, line)
		})
}

// RerollAttackDamage troca o dano rolado pelo rolado de novo (o Destruidor, p41, p65). Também não tira PV.
func (st *Store) RerollAttackDamage(
	ctx context.Context, sessionID int64, who live.Attacker, rerolled live.PendingAttack,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.RerollAttackDamage(s, who, rerolled)
		})
}

// RuleManeuver guarda o Sucesso ou a Falha da manobra e a encerra: ela não rola dano, e a decisão é o fim dela.
// A Falha mantém a ação gasta, como o erro do golpe. A manobra decidida FICA na mesa para quem a propôs ler a
// decisão (decisão do dono), como o erro do golpe: ela está encerrada (`Settled`), não trava o próximo ataque, e
// sai quando a vez muda ou quando quem a propôs a fecha. O ✕ do mestre é o cancelamento ANTES da decisão.
func (st *Store) RuleManeuver(ctx context.Context, sessionID int64, who live.Attacker, ruling string) (*live.SessionRuntimeState, error) {
	return st.settlesByRuling(ctx, sessionID, func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
		return live.RuleManeuver(s, who, ruling)
	})
}

// settlesByRuling é a decisão do mestre que encerra o golpe sem dano, o erro e a manobra: ela abre na vez o que tem de
// abrir e deixa em cada lado o que o ✓ deixaria.
func (st *Store) settlesByRuling(
	ctx context.Context, sessionID int64, rule func(*live.SessionRuntimeState) ([]live.SessionFact, error),
) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.takeWithWhatItOpens(rule(d.draft)); err != nil {
				return nil, err
			}
			return d.facts, leavesAfterTheStrike(ctx, d, sheets, *d.draft.PendingAttack, false)
		})
}

// takeWithWhatItOpens é o `take` do fato que encerra a decisão sobre o golpe — o erro, o Sucesso ou a Falha da manobra,
// o ✓ —, seguido do que essa decisão abre na vez (`live.WhatTheRulingOpens`). As três portas passam por aqui para
// nenhuma esquecer a segunda metade. O ✓ tira o golpe da mesa: o que ele abre se lê do golpe que estava lá.
func (d *draftDecisions) takeWithWhatItOpens(facts []live.SessionFact, err error) error {
	open := d.draft.PendingAttack
	if err := d.take(facts, err); err != nil {
		return err
	}
	if decided := d.draft.PendingAttack; decided != nil {
		open = decided
	}
	return d.take(live.WhatTheRulingOpens(d.draft, *open))
}
