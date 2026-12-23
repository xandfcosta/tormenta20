package api

import (
	"context"
	"fmt"
	"slices"

	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// gestureSheets cumpre a `live.GestureSheets` sobre as fichas abertas do gesto (`character.OpenSheets`). As regras são
// todas da ficha; aqui só se escolhe qual, e se traduz para o regime.
type gestureSheets struct {
	*character.OpenSheets
	catalogs *engine.Catalogs
}

// OpenSheets abre as fichas de um gesto da mesa.
func (v sheetVitals) OpenSheets() live.GestureSheets {
	catalogs := v.catalogs()
	return gestureSheets{OpenSheets: character.NewOpenSheets(v.gestureTx, catalogs, v.touched), catalogs: catalogs}
}

func (g gestureSheets) ExpireTurnEffects(ctx context.Context, charID int64) error {
	return g.expire(ctx, charID, engine.TurnScope(), engine.SwitchEndsTurn)
}

func (g gestureSheets) ExpireOwnTurnEffects(ctx context.Context, charID int64) error {
	return g.expire(ctx, charID, engine.OwnTurnScope(), engine.SwitchEndsOwnTurn)
}

// expire derruba os efeitos desta duração e desliga os interruptores de poder geral que acabam no mesmo momento
// (p233).
func (g gestureSheets) expire(ctx context.Context, charID int64, scope, switchEnd string) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	if err := decision.ExpireEffects(scope); err != nil {
		return err
	}
	return decision.ExpireConditionals(g.catalogs, switchEnd)
}

// SustainedOf lista os efeitos que esta ficha sustenta (`sheet.EffectDTO.Sustaining`), do mais antigo para o mais
// novo. A magia só aplicada aqui é paga por quem a conjurou.
func (g gestureSheets) SustainedOf(ctx context.Context, charID int64) ([]live.SustainedEffect, error) {
	_, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return nil, err
	}
	var sustained []live.SustainedEffect
	for _, e := range dto.ActiveEffects {
		if e.Sustaining() {
			sustained = append(sustained, live.SustainedEffect{CatalogID: e.CatalogID, Label: spellLabel(e.CatalogID)})
		}
	}
	return sustained, nil
}

func (g gestureSheets) EndSustained(ctx context.Context, charID int64, catalogID string) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	return decision.EndEffectsOf(catalogID)
}

func (g gestureSheets) PoolOf(ctx context.Context, charID int64) (live.VitalPool, error) {
	_, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return live.VitalPool{}, err
	}
	return live.VitalPool{
		HpMax: dto.HpMax, HpCurrent: dto.HpCurrent, MpMax: dto.MpMax, MpCurrent: dto.MpCurrent,
		TempMp: int64(dto.TempMp()),
	}, nil
}

func (g gestureSheets) SpendMana(ctx context.Context, charID int64, amount int) (*int64, *int64, error) {
	decision, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	pools, _, err := decision.SpendMana(&dto, amount)
	if err != nil {
		return nil, nil, err
	}
	return &pools.HpCurrent, &pools.MpCurrent, nil
}

// GainsFirstTurnMovement pergunta ao acervo da ficha por Reflexos de Combate (p129).
func (g gestureSheets) GainsFirstTurnMovement(ctx context.Context, charID int64) (bool, error) {
	_, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(sheet.OwnedPowers(dto), func(p sheet.OwnedPower) bool {
		return p.ID == "reflexos-de-combate"
	}), nil
}

func (g gestureSheets) ConditionsOf(ctx context.Context, charID int64) ([]string, error) {
	_, dto, err := g.Sheet(ctx, charID)
	return dto.ActiveConditions, err
}

func (g gestureSheets) ShiftVitals(
	ctx context.Context, charID int64, hpDelta, mpDelta *int64, nonLethal int64,
) (*int64, *int64, error) {
	decision, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	pools, err := decision.ShiftVitals(&dto, hpDelta, mpDelta, nonLethal)
	if err != nil {
		return nil, nil, err
	}
	return &pools.HpCurrent, &pools.MpCurrent, nil
}

func (g gestureSheets) SetVitals(
	ctx context.Context, charID int64, hpCurrent, mpCurrent *int64,
) (*int64, *int64, error) {
	decision, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	pools, err := decision.ApplyToPools(&dto, func(pools sheet.Pools) (sheet.Pools, error) {
		pools.HpCurrent = live.DerefOr(hpCurrent, pools.HpCurrent)
		pools.MpCurrent = live.DerefOr(mpCurrent, pools.MpCurrent)
		return pools, nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &pools.HpCurrent, &pools.MpCurrent, nil
}

func (g gestureSheets) ConstitutionOf(ctx context.Context, charID int64) (int, error) {
	_, dto, err := g.Sheet(ctx, charID)
	if err != nil {
		return 0, err
	}
	computed, err := sheet.Compute(dto)
	if err != nil {
		return 0, err
	}
	attr, found := computed.Attributes["constitution"]
	if !found {
		return 0, fmt.Errorf("a ficha %d não computou Constituição", charID)
	}
	return attr.Total, nil
}

func (g gestureSheets) StabilizeBleeding(ctx context.Context, charID int64) error {
	decision, err := g.Decision(ctx, charID)
	if err != nil {
		return err
	}
	return decision.ChangeConditions(nil, []string{engine.ConditionBleeding})
}
