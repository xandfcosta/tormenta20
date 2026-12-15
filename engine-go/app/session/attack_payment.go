package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// A PROPOSTA PAGA AO NASCER, e o cancelamento do mestre devolve (decisão do dono).
//
// Por que não no ✓: até lá o jogador podia gastar a mesma ação numa postura e o mesmo PM
// no Sortudo. O ✓ e o "errou" recusavam por falta de ação, sobrando só o cancelamento, e
// o impulso saía de graça com o poço em zero. Paga na proposta, a postura que não couber
// é recusada na hora dela, e a resposta do mestre nunca falha por um gesto posterior.

// ProposeAttack guarda o ataque rolado, e a ação e o impulso saem na mesma transação.
// Ninguém perde PV aqui.
func (st *Store) ProposeAttack(ctx context.Context, sessionID int64, attack live.PendingAttack) (*live.SessionRuntimeState, error) {
	var moved *int64
	clone, err := st.recordWithTheSheet(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(inGesture context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.ProposeAttack(d.draft, attack)); err != nil {
				return nil, err
			}
			paid, err := st.paysForTheProposal(inGesture, d, attack)
			if err != nil {
				return nil, err
			}
			if err := d.take(live.PayForAttack(d.draft, paid)); err != nil {
				return nil, err
			}
			moved = paid.CharacterID
			return d.facts, st.stampTheSheet(inGesture, moved)
		})
	if err != nil {
		return nil, err
	}
	st.wakeTheSheet(ctx, moved)
	return clone, nil
}

// RerollAttack troca o dado da proposta pelo do "rolar de novo" (p226), e o PM dele sai na
// mesma transação. Trocados em dois passos, dois toques com PM para um só listariam dois.
func (st *Store) RerollAttack(ctx context.Context, sessionID int64, attack live.PendingAttack) (*live.SessionRuntimeState, error) {
	var moved *int64
	clone, err := st.recordWithTheSheet(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(inGesture context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.ReplaceAttackRoll(d.draft, attack)); err != nil {
				return nil, err
			}
			moved = attackerCharacterOf(d.draft)
			// O RECIBO É O DA MESA, e a proposta de antes desta regra não tem nenhum: o PM deste rolar de novo
			// abre um.
			paid := live.AttackPaid{CharacterID: moved}
			if open := s.PendingAttack.Paid; open != nil {
				paid = *open
			}
			reroll := attack.Rerolls[len(attack.Rerolls)-1]
			spent, err := st.spendsOnTheAttack(inGesture, d, &paid, attack.AttackerEntryID, reroll.PM)
			if err != nil {
				return nil, err
			}
			if spent {
				if err := d.take(live.PayForAttack(d.draft, paid)); err != nil {
					return nil, err
				}
			}
			return d.facts, st.stampTheSheet(inGesture, moved)
		})
	if err != nil {
		return nil, err
	}
	st.wakeTheSheet(ctx, moved)
	return clone, nil
}

// paysForTheProposal cobra a ação, de quem ataca SE ele está na vez, e o PM do impulso, decidindo na cópia do
// gesto, e devolve o recibo do que saiu.
func (st *Store) paysForTheProposal(ctx context.Context, d *draftDecisions, attack live.PendingAttack) (live.AttackPaid, error) {
	s := d.draft
	paid := live.AttackPaid{CharacterID: attackerCharacterOf(s), Round: s.Round}
	if s.Scene != nil {
		paid.Scene = s.Scene.Number
	}
	if err := takesTheEnchantBoostOfTheRound(d, attack); err != nil {
		return paid, err
	}
	switch {
	case attack.FollowUpOf != nil:
		if err := d.take(live.TakeFollowUp(d.draft, attack)); err != nil {
			return paid, err
		}
	case attack.ExtraOf != "":
		if err := d.take(live.TakeExtraStrike(d.draft, attack)); err != nil {
			return paid, err
		}
	case d.draft.CountsRounds() && live.AttackerOnTurn(d.draft, attack):
		before := *d.draft.Scene
		if err := chargeStrike(d, attack); err != nil {
			return paid, err
		}
		after := d.draft.Scene
		paid.Standard = before.StandardLeft && !after.StandardLeft
		paid.Movement = before.MovementLeft && !after.MovementLeft
		paid.ExtraMovement = before.ExtraMovementLeft && !after.ExtraMovementLeft
	}
	if _, err := st.spendsOnTheAttack(ctx, d, &paid, attack.AttackerEntryID, attack.BoostPM); err != nil {
		return paid, err
	}
	return paid, st.losesTheBoostHitPoints(ctx, d, &paid, attack)
}

// losesTheBoostHitPoints tira de quem ataca o PV que o gasto cobra — o 1d8 da Tumular, "você perde 1d8
// pontos de vida" (p336) —, pela ordem de toda perda: os temporários saem primeiro (p106), e quem chega a 0
// cai (p236). O recibo de onde cada ponto saiu fica na proposta, para o cancelamento devolver.
func (st *Store) losesTheBoostHitPoints(ctx context.Context, d *draftDecisions, paid *live.AttackPaid, attack live.PendingAttack) error {
	if attack.BoostHitPoints <= 0 || paid.CharacterID == nil {
		return nil
	}
	hp, mp, receipt, err := st.sheet.LoseHitPointsKeepingReceipt(ctx, *paid.CharacterID, attack.BoostHitPoints)
	if err != nil {
		return fmt.Errorf("tirar o PV do gasto do golpe: %w", err)
	}
	paid.HitPoints = receipt
	entry := attack.AttackerEntryID
	return d.take(live.SetEntryVitals(d.draft, entry, hp, mp, hpFloorOf(d.draft, entry)))
}

// takesTheEnchantBoostOfTheRound confere e conta o gasto de 2 PM do encanto: "uma vez por rodada" (p335-336),
// recusado com a iniciativa correndo (decisão do dono). Fora dela não há rodada para contar. Ele vem antes
// da cobrança da ação, para o segundo golpe pago da vez ouvir a regra do encanto, e não "falta ação".
func takesTheEnchantBoostOfTheRound(d *draftDecisions, attack live.PendingAttack) error {
	if _, _, isEnchant := engine.EnchantBoostParts(attack.BoostPowerID); !isEnchant || !d.draft.CountsRounds() {
		return nil
	}
	if live.UsedOncePerRound(d.draft, attack.AttackerEntryID, attack.BoostPowerID) {
		return fmt.Errorf("o gasto de 2 PM do encanto de %s é uma vez por rodada (p335-336), e já foi feito nesta: ataque sem ele, ou espere a próxima vez", attack.Weapon)
	}
	return d.take(live.UseOncePerRound(d.draft, attack.AttackerEntryID, attack.BoostPowerID))
}

// chargeStrike cobra a ação do golpe. O Disparo Rápido é agredir com a ação completa (p125), e a
// recusa diz isso: quem já andou ainda pode atirar, desligando o interruptor.
func chargeStrike(d *draftDecisions, attack live.PendingAttack) error {
	// A MANOBRA DA MÃO de uma magia é comandada com a ação de movimento (p198).
	if attack.Hand {
		return d.take(turnSpending(d.draft, engine.ActionMovement))
	}
	if !attack.FullAction {
		return d.take(turnSpending(d.draft, engine.StrikeAction(attack.Charge)))
	}
	if err := d.take(turnSpending(d.draft, engine.ActionFull)); err != nil {
		return fmt.Errorf("o Disparo Rápido gasta a ação completa, e ela já não cabe nesta vez: desligue-o para atirar com a ação padrão: %w", err)
	}
	return nil
}

// spendsOnTheAttack cobra PM de quem ataca, espelha na fila e guarda o recibo em `paid`, e diz se cobrou. Ele
// confere sob a trava: o poço tem piso em zero, e sem isto o gasto que a ficha deixou de poder pagar sairia de
// graça.
func (st *Store) spendsOnTheAttack(ctx context.Context, d *draftDecisions, paid *live.AttackPaid, entry string, pm int) (bool, error) {
	if pm <= 0 || paid.CharacterID == nil {
		return false, nil
	}
	characterID := *paid.CharacterID
	pools, err := st.sheet.PoolsOf(ctx, []int64{characterID})
	if err != nil {
		return false, fmt.Errorf("ler o PM de quem ataca: %w", err)
	}
	if available := pools[characterID].ManaAvailable(); int64(pm) > available {
		return false, fmt.Errorf("o golpe pede %d PM, e sobram %d", pm, available)
	}
	hp, mp, receipt, err := st.sheet.SpendManaKeepingReceipt(ctx, characterID, pm)
	if err != nil {
		return false, fmt.Errorf("cobrar o PM do golpe: %w", err)
	}
	// O recibo pode ter vindo da mesa: o `append` não escreve no vetor dela.
	paid.Mana = append(slices.Clone(paid.Mana), receipt)
	return true, d.take(live.SetEntryVitals(d.draft, entry, hp, mp, hpFloorOf(d.draft, entry)))
}

// CancelAttack descarta o provisório sem ferir ninguém, e o que ele pagou volta.
func (st *Store) CancelAttack(ctx context.Context, sessionID int64, who live.Attacker) (*live.SessionRuntimeState, error) {
	var moved *int64
	clone, err := st.recordWithTheSheet(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
		func(inGesture context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.CancelAttack(d.draft, who)); err != nil {
				return nil, err
			}
			var err error
			if moved, err = st.givesTheProposalBack(inGesture, d, s.PendingAttack); err != nil {
				return nil, err
			}
			return d.facts, nil
		})
	if err != nil {
		return nil, err
	}
	st.wakeTheSheet(ctx, moved)
	return clone, nil
}

// givesTheProposalBack desfaz o que a proposta pagou, decidindo na cópia do gesto, e devolve a ficha que mudou. O
// golpe que sai da mesa sem resposta não aconteceu: a ação, o PM e a dose voltam. O ataque encerrado (o erro, a
// manobra decidida) já aconteceu, e fechar a leitura dele não devolve nada.
func (st *Store) givesTheProposalBack(ctx context.Context, d *draftDecisions, open *live.PendingAttack) (*int64, error) {
	if open == nil || open.Settled() {
		return nil, nil
	}
	if err := d.take(live.GiveTheTurnBack(d.draft, *open)); err != nil {
		return nil, err
	}
	if err := d.take(live.GiveOncePerRoundBack(d.draft, open.AttackerEntryID, open.BoostPowerID)); err != nil {
		return nil, err
	}
	if err := st.returnsTheDose(ctx, open.Dose); err != nil {
		return nil, err
	}
	if err := st.givesTheManaBack(ctx, d, *open); err != nil {
		return nil, err
	}
	if err := st.givesTheHitPointsBack(ctx, d, *open); err != nil {
		return nil, err
	}
	if open.Paid == nil {
		return nil, nil
	}
	return open.Paid.CharacterID, st.stampTheSheet(ctx, open.Paid.CharacterID)
}

// givesTheHitPointsBack devolve o PV que o gasto tirou (a Tumular), pelo recibo: o que saiu da poça
// temporária volta para ela, e não ao PV comum, onde viraria ponto que não expira.
func (st *Store) givesTheHitPointsBack(ctx context.Context, d *draftDecisions, open live.PendingAttack) error {
	if open.Paid == nil || open.Paid.CharacterID == nil || len(open.Paid.HitPoints) == 0 {
		return nil
	}
	hp, mp, err := st.sheet.GiveHitPointsBack(ctx, *open.Paid.CharacterID, open.Paid.HitPoints)
	// A FICHA APAGADA não tem para onde receber, e isso não pode prender o golpe na mesa.
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("devolver o PV do golpe cancelado: %w", err)
	}
	if live.FindEntryIndex(d.draft, open.AttackerEntryID) < 0 {
		return nil
	}
	return d.take(live.SetEntryVitals(d.draft, open.AttackerEntryID, hp, mp, hpFloorOf(d.draft, open.AttackerEntryID)))
}

// givesTheManaBack desfaz cada recibo: o PM do impulso e dos "rolar de novo" volta de onde
// saiu, ao poço ou à poça temporária.
func (st *Store) givesTheManaBack(ctx context.Context, d *draftDecisions, open live.PendingAttack) error {
	if open.Paid == nil || open.Paid.CharacterID == nil {
		return nil
	}
	for _, receipt := range open.Paid.Mana {
		hp, mp, err := st.sheet.GiveManaBack(ctx, *open.Paid.CharacterID, receipt)
		// A FICHA APAGADA não tem para onde receber, e isso não pode prender o golpe na mesa.
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("devolver o PM do golpe cancelado: %w", err)
		}
		if live.FindEntryIndex(d.draft, open.AttackerEntryID) < 0 {
			continue
		}
		if err := d.take(live.SetEntryVitals(d.draft, open.AttackerEntryID, hp, mp, hpFloorOf(d.draft, open.AttackerEntryID))); err != nil {
			return err
		}
	}
	return nil
}
