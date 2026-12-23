package api

import (
	"context"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// gestureSheets cumpre a `live.GestureSheets`: uma decisão por ficha tocada (`sheet.Decision`), refeita na primeira
// pergunta e gravada no fim. As regras são todas da ficha; aqui só se escolhe qual, e se traduz para o regime.
type gestureSheets struct {
	vitals sheetVitals
	opened map[int64]*sheet.Decision
}

// OpenSheets abre as fichas de um gesto da mesa.
func (v sheetVitals) OpenSheets() live.GestureSheets {
	return &gestureSheets{vitals: v, opened: map[int64]*sheet.Decision{}}
}

// decisionOf é a decisão aberta sobre a ficha, com o que os passos anteriores já decidiram nela.
func (g *gestureSheets) decisionOf(ctx context.Context, charID int64) (*sheet.Decision, error) {
	if decision, found := g.opened[charID]; found {
		return decision, nil
	}
	decision, _, err := sheet.DecideOnSheet(ctx, g.vitals.gestureTx.Queries(ctx), g.vitals.catalogs(), charID)
	if err != nil {
		return nil, fmt.Errorf("abrir a ficha %d no gesto da mesa: %w", charID, err)
	}
	g.opened[charID] = decision
	return decision, nil
}

// sheetOf é a decisão e o agregado da ficha como ela está no gesto. O agregado se remonta a cada pergunta, porque o
// efeito que o passo anterior derrubou pode mudar o máximo de PV e de PM.
func (g *gestureSheets) sheetOf(ctx context.Context, charID int64) (*sheet.Decision, sheet.CharacterDTO, error) {
	decision, err := g.decisionOf(ctx, charID)
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	dto, err := decision.Sheet()
	return decision, dto, err
}

func (g *gestureSheets) ExpireTurnEffects(ctx context.Context, charID int64) error {
	return g.expire(ctx, charID, engine.TurnScope(), engine.SwitchEndsTurn)
}

func (g *gestureSheets) ExpireOwnTurnEffects(ctx context.Context, charID int64) error {
	return g.expire(ctx, charID, engine.OwnTurnScope(), engine.SwitchEndsOwnTurn)
}

// expire derruba os efeitos desta duração e desliga os interruptores de poder geral que acabam no mesmo momento
// (p233).
func (g *gestureSheets) expire(ctx context.Context, charID int64, scope, switchEnd string) error {
	decision, err := g.decisionOf(ctx, charID)
	if err != nil {
		return err
	}
	if err := decision.ExpireEffects(scope); err != nil {
		return err
	}
	return decision.ExpireConditionals(g.vitals.catalogs(), switchEnd)
}

// SustainedOf lista os efeitos que esta ficha sustenta (`sheet.EffectDTO.Sustaining`), do mais antigo para o mais
// novo. A magia só aplicada aqui é paga por quem a conjurou.
func (g *gestureSheets) SustainedOf(ctx context.Context, charID int64) ([]live.SustainedEffect, error) {
	_, dto, err := g.sheetOf(ctx, charID)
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

func (g *gestureSheets) EndSustained(ctx context.Context, charID int64, catalogID string) error {
	decision, err := g.decisionOf(ctx, charID)
	if err != nil {
		return err
	}
	return decision.EndEffectsOf(catalogID)
}

func (g *gestureSheets) PoolOf(ctx context.Context, charID int64) (live.VitalPool, error) {
	_, dto, err := g.sheetOf(ctx, charID)
	if err != nil {
		return live.VitalPool{}, err
	}
	return live.VitalPool{
		HpMax: dto.HpMax, HpCurrent: dto.HpCurrent, MpMax: dto.MpMax, MpCurrent: dto.MpCurrent,
		TempMp: int64(dto.TempMp()),
	}, nil
}

func (g *gestureSheets) SpendMana(ctx context.Context, charID int64, amount int) (*int64, *int64, error) {
	decision, dto, err := g.sheetOf(ctx, charID)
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
func (g *gestureSheets) GainsFirstTurnMovement(ctx context.Context, charID int64) (bool, error) {
	_, dto, err := g.sheetOf(ctx, charID)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(sheet.OwnedPowers(dto), func(p sheet.OwnedPower) bool {
		return p.ID == "reflexos-de-combate"
	}), nil
}

func (g *gestureSheets) ConditionsOf(ctx context.Context, charID int64) ([]string, error) {
	_, dto, err := g.sheetOf(ctx, charID)
	return dto.ActiveConditions, err
}

// Record grava as fichas em ordem de id, para dois gestos que tocam as mesmas gravarem na mesma ordem, e avisa só a
// que mudou.
func (g *gestureSheets) Record(ctx context.Context) error {
	ids := make([]int64, 0, len(g.opened))
	for id := range g.opened {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		decision := g.opened[id]
		if !decision.Changes() {
			continue
		}
		if err := sheet.RecordDecision(ctx, g.vitals.gestureTx.Queries(ctx), decision); err != nil {
			return err
		}
		g.vitals.touch(ctx, id)
	}
	return nil
}
