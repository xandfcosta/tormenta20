package character

import (
	"context"

	"t20engine/domain/book"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// rollTheHPCost rola o custo em PV do Usar, ou confere o total que a mesa rolou na mão (o dado da mesa é de
// primeira classe), pronto para a faixa da mesa: "Homúnculo · forma guardiã", 1d6 (4). Nil na ativação sem custo
// em PV. Ele roda ANTES da transação, para o total impossível ser recusado antes de cobrar o PM.
func (p Plays) rollTheHPCost(spec book.Activation, told *int) (*SpellCast, error) {
	if spec.HPCost == nil {
		return nil, nil
	}
	var fromTheTable []int
	if told != nil {
		fromTheTable = []int{*told}
	}
	rolled, err := p.rollTheParts(spec.Name, []book.SpellRoll{{Dice: spec.HPCost.Dice, Note: "PV perdidos"}}, fromTheTable)
	if err != nil {
		return nil, err
	}
	return &SpellCast{Name: spec.Name, Kind: live.RollOfTheAction, Option: spec.HPCost.Buys, Parts: rolled}, nil
}

// loseHitPoints tira PV da ficha como um gasto de verdade: a poça temporária paga primeiro (p106).
func (p Plays) loseHitPoints(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Character, amount int) error {
	_, err := sheet.ApplyToPools(ctx, q, p.catalogs, row, func(pools sheet.Pools) (sheet.Pools, error) {
		plan, err := sheet.DrainTempHpAndHit(ctx, q, row.ID, pools.HpCurrent, amount)
		pools.HpCurrent = int64(plan.HpCurrent)
		return pools, err
	})
	return err
}
