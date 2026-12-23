package api

import (
	"context"
	"encoding/json"
	"fmt"

	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// O QUE O GOLPE PAGA, DEVOLVE E DEIXA NA FICHA, pelas fichas abertas do gesto. A regra é do `domain/sheet`; aqui ela só
// se traduz para o regime, que guarda o recibo sem o abrir.

func (g gestureSheets) SpendMana(ctx context.Context, charID int64, amount int) (json.RawMessage, error) {
	decision, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return nil, err
	}
	_, receipt, err := decision.SpendMana(&dto, amount)
	if err != nil {
		return nil, err
	}
	return writtenReceipt(receipt)
}

func (g gestureSheets) GiveManaBack(ctx context.Context, charID int64, written json.RawMessage) error {
	return g.giveBack(ctx, charID, written, (*sheet.Decision).GiveManaBack)
}

func (g gestureSheets) LoseHitPoints(ctx context.Context, charID int64, amount int) (json.RawMessage, error) {
	decision, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return nil, err
	}
	receipt, err := decision.LoseHitPointsKeepingReceipt(&dto, amount)
	if err != nil {
		return nil, err
	}
	return writtenReceipt(receipt)
}

func (g gestureSheets) GiveHitPointsBack(ctx context.Context, charID int64, written json.RawMessage) error {
	return g.giveBack(ctx, charID, written, (*sheet.Decision).GiveHitPointsBack)
}

// giveBack lê o recibo que a mesa guardou e desfaz o gasto dele com `undo`.
func (g gestureSheets) giveBack(
	ctx context.Context, charID int64, written json.RawMessage, undo func(*sheet.Decision, sheet.PoolReceipt) error,
) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	var receipt sheet.PoolReceipt
	if err := json.Unmarshal(written, &receipt); err != nil {
		return fmt.Errorf("ler o recibo %q da ficha %d: %w", written, charID, err)
	}
	return undo(decision, receipt)
}

func writtenReceipt(receipt sheet.PoolReceipt) (json.RawMessage, error) {
	written, err := json.Marshal(receipt)
	if err != nil {
		return nil, fmt.Errorf("escrever o recibo %+v: %w", receipt, err)
	}
	return written, nil
}

func (g gestureSheets) SpendDose(ctx context.Context, charID, weaponID int64, catalogID string) (bool, error) {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return false, err
	}
	return decision.SpendDose(weaponID, catalogID)
}

func (g gestureSheets) ReturnDose(ctx context.Context, charID, weaponID int64, catalogID string) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	return decision.ReturnDose(weaponID, catalogID)
}

func (g gestureSheets) TurnConditionalOn(ctx context.Context, charID int64, key string) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	return decision.TurnConditionalOn(key)
}

func (g gestureSheets) RerollOfferOf(ctx context.Context, charID int64, skill, key string) (live.RerollOffer, error) {
	_, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return live.RerollOffer{}, err
	}
	offer, err := sheet.RerollOfferPaidBy(dto, sheet.RerollOffersFor(dto, skill), key, "um teste de "+skill)
	if err != nil {
		return live.RerollOffer{}, err
	}
	return live.RerollOffer{Name: offer.Name, PM: offer.PM, Bonus: offer.Bonus, NaturalFrom: offer.NaturalFrom}, nil
}

func (g gestureSheets) OwnsPower(ctx context.Context, charID int64, powerID string) (bool, error) {
	_, dto, err := g.Sheet(ctx, charID)
	return err == nil && sheet.OwnsPower(dto, powerID), err
}

func (g gestureSheets) OpenTheGuards(ctx context.Context, charID int64, charge string, impulsive bool) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	if err := decision.OpenTheGuard(charge); err != nil || !impulsive {
		return err
	}
	return decision.OpenTheImpulsiveGuard()
}

func (g gestureSheets) FireTriggers(ctx context.Context, charID int64, atProposal []string, triggers ...string) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	if err := decision.RaiseCumulatives(atProposal, triggers...); err != nil {
		return err
	}
	return decision.RecoverMana(triggers...)
}

func (g gestureSheets) StealMana(ctx context.Context, thief int64, victim *int64, dice int) error {
	robber, err := g.Decision(ctx, thief)
	if err != nil {
		return err
	}
	if err := robber.ReceiveStolenMana(dice); err != nil || victim == nil {
		return err
	}
	robbed, err := g.Decision(ctx, *victim)
	if err != nil {
		return err
	}
	return robbed.LoseStolenMana(dice)
}
