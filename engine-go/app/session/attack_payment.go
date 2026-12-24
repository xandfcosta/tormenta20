package session

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
)

// A PROPOSTA PAGA AO NASCER, e o cancelamento do mestre devolve (decisão do dono).
//
// Por que não no ✓: até lá o jogador podia gastar a mesma ação numa postura e o mesmo PM
// no Sortudo. O ✓ e o "errou" recusavam por falta de ação, sobrando só o cancelamento, e
// o impulso saía de graça com o poço em zero. Paga na proposta, a postura que não couber
// é recusada na hora dela, e a resposta do mestre nunca falha por um gesto posterior.

// ProposeAttack guarda o ataque rolado, e a ação e o impulso saem no mesmo commit.
// Ninguém perde PV aqui.
func (st *Store) ProposeAttack(ctx context.Context, sessionID int64, attack live.PendingAttack) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.ProposeAttack(d.draft, attack)); err != nil {
				return nil, err
			}
			paid, err := paysForTheProposal(ctx, d, sheets, attack)
			if err != nil {
				return nil, err
			}
			if err := d.take(live.PayForAttack(d.draft, paid)); err != nil {
				return nil, err
			}
			touchesTheAttacker(sheets, paid.CharacterID)
			return d.facts, nil
		})
}

// RerollAttack troca o dado da proposta pelo do "rolar de novo" (p226), e o PM dele sai no mesmo commit. Trocados em
// dois passos, dois toques com PM para um só listariam dois.
func (st *Store) RerollAttack(ctx context.Context, sessionID int64, attack live.PendingAttack) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.ReplaceAttackRoll(d.draft, attack)); err != nil {
				return nil, err
			}
			attacker := attackerCharacterOf(d.draft)
			// O RECIBO É O DA MESA, e a proposta de antes desta regra não tem nenhum: o PM deste rolar de novo
			// abre um.
			paid := live.AttackPaid{CharacterID: attacker}
			if open := s.PendingAttack.Paid; open != nil {
				paid = *open
			}
			reroll := attack.Rerolls[len(attack.Rerolls)-1]
			spent, err := spendsOnTheAttack(ctx, sheets, &paid, reroll.PM)
			if err != nil {
				return nil, err
			}
			if spent {
				if err := d.take(live.PayForAttack(d.draft, paid)); err != nil {
					return nil, err
				}
			}
			touchesTheAttacker(sheets, attacker)
			return d.facts, nil
		})
}

// paysForTheProposal cobra a ação, de quem ataca SE ele está na vez, e o PM do impulso, decidindo na cópia do
// gesto, e devolve o recibo do que saiu.
func paysForTheProposal(
	ctx context.Context, d *draftDecisions, sheets *character.OpenSheets, attack live.PendingAttack,
) (live.AttackPaid, error) {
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
	if _, err := spendsOnTheAttack(ctx, sheets, &paid, attack.BoostPM); err != nil {
		return paid, err
	}
	return paid, losesTheBoostHitPoints(ctx, sheets, &paid, attack.BoostHitPoints)
}

// losesTheBoostHitPoints tira de quem ataca o PV que o gasto cobra — o 1d8 da Tumular, "você perde 1d8
// pontos de vida" (p336) —, pela ordem de toda perda: os temporários saem primeiro (p106), e quem chega a 0
// cai (p236). O recibo de onde cada ponto saiu fica na proposta, para o cancelamento devolver.
func losesTheBoostHitPoints(ctx context.Context, sheets *character.OpenSheets, paid *live.AttackPaid, hitPoints int) error {
	if hitPoints <= 0 || paid.CharacterID == nil {
		return nil
	}
	decision, dto, err := sheets.Sheet(ctx, *paid.CharacterID)
	if err != nil {
		return fmt.Errorf("tirar o PV do gasto do golpe: %w", err)
	}
	receipt, err := decision.LoseHitPointsKeepingReceipt(&dto, hitPoints)
	if err != nil {
		return fmt.Errorf("tirar o PV do gasto do golpe: %w", err)
	}
	paid.HitPoints, err = writtenReceipt(receipt)
	return err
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
		return d.take(TurnSpending(d.draft, engine.ActionMovement))
	}
	if !attack.FullAction {
		return d.take(TurnSpending(d.draft, engine.StrikeAction(attack.Charge)))
	}
	if err := d.take(TurnSpending(d.draft, engine.ActionFull)); err != nil {
		return fmt.Errorf("o Disparo Rápido gasta a ação completa, e ela já não cabe nesta vez: desligue-o para atirar com a ação padrão: %w", err)
	}
	return nil
}

// spendsOnTheAttack cobra PM de quem ataca, guarda o recibo em `paid` e diz se cobrou.
func spendsOnTheAttack(ctx context.Context, sheets *character.OpenSheets, paid *live.AttackPaid, pm int) (bool, error) {
	if pm <= 0 || paid.CharacterID == nil {
		return false, nil
	}
	receipt, err := chargesMana(ctx, sheets, *paid.CharacterID, pm, "o golpe")
	if err != nil {
		return false, err
	}
	written, err := writtenReceipt(receipt)
	if err != nil {
		return false, err
	}
	// O recibo pode ter vindo da mesa: o `append` não escreve no vetor dela.
	paid.Mana = append(slices.Clone(paid.Mana), written)
	return true, nil
}

// writtenReceipt é o recibo como a proposta o guarda: as poças são da ficha, e o `domain/live` não as conhece. Quem o
// lê de volta é o `givesBack`.
func writtenReceipt(receipt sheet.PoolReceipt) (json.RawMessage, error) {
	written, err := json.Marshal(receipt)
	if err != nil {
		return nil, fmt.Errorf("escrever o recibo %+v: %w", receipt, err)
	}
	return written, nil
}

// givesBack desfaz o gasto do recibo guardado, com o `undo` da ficha dele.
func givesBack(written json.RawMessage, undo func(sheet.PoolReceipt) error) error {
	var receipt sheet.PoolReceipt
	if err := json.Unmarshal(written, &receipt); err != nil {
		return fmt.Errorf("ler o recibo %q: %w", written, err)
	}
	return undo(receipt)
}

// CancelAttack descarta o provisório sem ferir ninguém, e o que ele pagou volta. O golpe que sai da mesa sem resposta
// não aconteceu: a ação, o PM, o PV e a dose voltam. O ataque encerrado (o erro, a manobra decidida) já aconteceu, e
// fechar a leitura dele não devolve nada.
func (st *Store) CancelAttack(ctx context.Context, sessionID int64, who live.Attacker) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, events.AttackSettled{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.CancelAttack(d.draft, who)); err != nil {
				return nil, err
			}
			open := s.PendingAttack
			if open.Settled() {
				return d.facts, nil
			}
			if err := d.take(live.GiveTheTurnBack(d.draft, *open)); err != nil {
				return nil, err
			}
			if err := d.take(live.GiveOncePerRoundBack(d.draft, open.AttackerEntryID, open.BoostPowerID)); err != nil {
				return nil, err
			}
			return d.facts, givesTheSheetBack(ctx, s, sheets)
		})
}

// givesTheSheetBack desfaz o que o golpe em aberto pagou NA FICHA: a dose, o PM e o PV, cada um pelo recibo — o que
// saiu da poça temporária volta para ela, e não ao poço, onde viraria ponto que não expira. A FICHA APAGADA não tem
// para onde receber, e isso não prende o golpe na mesa.
func givesTheSheetBack(ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets) error {
	open := s.PendingAttack
	if open == nil || open.Settled() {
		return nil
	}
	who := attackerCharacterOf(s)
	if open.Paid != nil && open.Paid.CharacterID != nil {
		who = open.Paid.CharacterID
	}
	if who == nil {
		return nil
	}
	if gone, err := sheets.IsGone(ctx, *who); err != nil || gone {
		return err
	}
	attacker, err := sheets.Decision(ctx, *who)
	if err != nil {
		return err
	}
	if dose := open.Dose; dose != nil && dose.Spent {
		if err := attacker.ReturnDose(dose.ItemID, dose.CatalogID); err != nil {
			return fmt.Errorf("devolver a dose do golpe cancelado: %w", err)
		}
	}
	touchesTheAttacker(sheets, who)
	if open.Paid == nil {
		return nil
	}
	for _, receipt := range open.Paid.Mana {
		if err := givesBack(receipt, attacker.GiveManaBack); err != nil {
			return fmt.Errorf("devolver o PM do golpe cancelado: %w", err)
		}
	}
	if len(open.Paid.HitPoints) == 0 {
		return nil
	}
	if err := givesBack(open.Paid.HitPoints, attacker.GiveHitPointsBack); err != nil {
		return fmt.Errorf("devolver o PV do golpe cancelado: %w", err)
	}
	return nil
}

// attackerCharacterOf é a ficha de quem propôs o golpe em aberto, pela linha da fila, ou nil.
func attackerCharacterOf(s *live.SessionRuntimeState) *int64 {
	return characterBehind(s, s.PendingAttack.AttackerEntryID)
}

// characterBehind é a ficha atrás da linha da fila, ou nil: o NPC, e a linha que não está mais nela.
func characterBehind(s *live.SessionRuntimeState, entryID string) *int64 {
	at := live.FindEntryIndex(s, entryID)
	if at < 0 {
		return nil
	}
	return s.Initiative[at].CharacterID
}

// touchesTheAttacker manda redesenhar a ficha de quem ataca: a proposta muda o que as Ações dela mostram, mesmo a que
// não custou nada a ela.
func touchesTheAttacker(sheets *character.OpenSheets, characterID *int64) {
	if characterID != nil {
		sheets.Touch(*characterID)
	}
}
