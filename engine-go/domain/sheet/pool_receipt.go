package sheet

import (
	"context"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// O RECIBO DE UMA PERDA DE PM OU DE PV: de onde cada ponto saiu, para a perda desfeita voltar igual.
//
// Por que não devolver a soma ao poço: a poça temporária paga primeiro (p106), e o poço já
// podia estar cheio. A parte da poça se perderia no teto, ou viraria ponto que não expira
// (decisão do dono: o personagem não perde PM num golpe que não aconteceu, nem o PV do gasto
// da Tumular).

// PoolReceipt é uma perda de um vital, separada entre o poço e cada poça temporária.
type PoolReceipt struct {
	FromPool int           `json:"fromPool,omitempty"`
	Temp     []DrainedPool `json:"temp,omitempty"`
}

// DrainedPool é o que saiu de uma poça, com a linha como ela estava, porque a poça que esvazia é apagada, e ela
// volta como era: os campos, o id e o createdAt dela. O recibo gravado antes de ele guardar o id volta no id
// seguinte ao maior, com o carimbo de agora.
type DrainedPool struct {
	EffectID  int64  `json:"effectId,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	Source    string `json:"source"`
	CatalogID string `json:"catalogId"`
	Scope     string `json:"scope"`
	Amount    int    `json:"amount"`
	Modifiers string `json:"modifiers"`
}

// receiptOf separa a perda do vital `target`: `fromPool` é o que o poço pagou, e o resto sai das
// poças que o plano drenou.
func receiptOf(target string, effects []sqlcgen.ListActiveEffectsByCharacterRow, drains []DamageDrain, fromPool int) PoolReceipt {
	receipt := PoolReceipt{FromPool: fromPool}
	for _, drained := range drains {
		at := slices.IndexFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool { return e.ID == drained.EffectID })
		if at < 0 {
			continue
		}
		row := effects[at]
		before := TempPoolAmount(target, StoredModifiersOf(row.Modifiers))
		receipt.Temp = append(receipt.Temp, DrainedPool{
			EffectID: row.ID, CreatedAt: row.Createdat, Source: row.Source, CatalogID: row.Catalogid, Scope: row.Scope,
			Amount: before - drained.NewAmount, Modifiers: row.Modifiers,
		})
	}
	return receipt
}

// GiveManaBack desfaz o gasto do recibo: o poço recebe o que pagou, e cada poça o dela.
//
//	pools, err := sheet.GiveManaBack(ctx, q, catalogs, row, receipt)
func GiveManaBack(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, row sqlcgen.Character, receipt PoolReceipt,
) (Pools, error) {
	effects, err := q.ListActiveEffectsByCharacter(ctx, row.ID)
	if err != nil {
		return Pools{}, fmt.Errorf("ler as poças de PM da ficha %d: %w", row.ID, err)
	}
	for _, drained := range receipt.Temp {
		if err := restoreTempPool(ctx, q, TempMpTarget, row.ID, effects, drained); err != nil {
			return Pools{}, err
		}
	}
	pools, err := ApplyToPools(ctx, q, cat, row, func(pools Pools) (Pools, error) {
		pools.MpCurrent += int64(receipt.FromPool)
		return pools, nil
	})
	if err != nil {
		return pools, fmt.Errorf("devolver %d PM à ficha %d: %w", receipt.FromPool, row.ID, err)
	}
	return pools, nil
}

// restoreTempPool soma de volta à poça do vital `target` que ainda existe, e recria a que foi
// apagada. A linha que perdeu o modificador recebe o dele de volta, sem perder os outros.
func restoreTempPool(
	ctx context.Context, q *sqlcgen.Queries, target string, characterID int64,
	effects []sqlcgen.ListActiveEffectsByCharacterRow, drained DrainedPool,
) error {
	at := slices.IndexFunc(effects, func(e sqlcgen.ListActiveEffectsByCharacterRow) bool {
		return e.Catalogid == drained.CatalogID && e.Scope == drained.Scope
	})
	var mods []StoredModifier
	if at >= 0 {
		var err error
		if mods, err = ParseStoredModifiers(effects[at].Modifiers); err != nil {
			return fmt.Errorf("ler a poça de %s: %w", drained.CatalogID, err)
		}
	}
	current, found := 0, false
	for _, m := range mods {
		if m.Target.K == target {
			current, found = m.Amount, true
		}
	}
	if !found {
		original, err := ParseStoredModifiers(drained.Modifiers)
		if err != nil {
			return fmt.Errorf("ler a poça guardada de %s: %w", drained.CatalogID, err)
		}
		for _, m := range original {
			if at < 0 || m.Target.K == target {
				mods = append(mods, m)
			}
		}
	}
	pool := PoolRow{
		ID: drained.EffectID, Source: drained.Source, CatalogID: drained.CatalogID, Scope: drained.Scope,
		Modifiers: StoredModifiersJSON(withTempAmount(target, mods, current+drained.Amount)), CreatedAt: drained.CreatedAt,
	}
	switch {
	case at >= 0:
		pool.ID, pool.Source, pool.CreatedAt = effects[at].ID, effects[at].Source, effects[at].Createdat
	case pool.ID == 0:
		next, err := q.NextActiveEffectID(ctx)
		if err != nil {
			return fmt.Errorf("achar o id da poça de %s que volta: %w", drained.CatalogID, err)
		}
		pool.ID, pool.CreatedAt = next, dbvalue.NowISO()
	}
	return recordCharacterFacts(ctx, q, characterID, TempPoolRestored{Pool: pool, At: dbvalue.NowISO()})
}

// LoseHitPointsKeepingReceipt tira `amount` de PV pela ordem do livro — os temporários primeiro, o maior
// antes (p106) — e devolve o recibo de onde cada ponto saiu, para quem pode ter de desfazer a perda (o PV
// do gasto da Tumular, que o cancelamento do golpe devolve). Quem chega a 0 cai pelo funil (p236).
//
//	pools, receipt, err := sheet.LoseHitPointsKeepingReceipt(ctx, q, catalogs, row, 5)
func LoseHitPointsKeepingReceipt(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, row sqlcgen.Character, amount int,
) (Pools, PoolReceipt, error) {
	effects, err := q.ListActiveEffectsByCharacter(ctx, row.ID)
	if err != nil {
		return Pools{}, PoolReceipt{}, fmt.Errorf("ler as poças de PV da ficha %d: %w", row.ID, err)
	}
	var plan DamagePlan
	var receipt PoolReceipt
	pools, err := ApplyToPools(ctx, q, cat, row, func(pools Pools) (Pools, error) {
		if amount <= 0 {
			return pools, nil
		}
		plan = PlanDamage(ParseTempHpPools(effects), int(pools.HpCurrent), amount)
		receipt = receiptOf(TempHpTarget, effects, plan.Drained, int(pools.HpCurrent)-plan.HpCurrent)
		pools.HpCurrent = int64(plan.HpCurrent)
		return pools, nil
	})
	if err != nil {
		return pools, receipt, fmt.Errorf("tirar %d PV da ficha %d: %w", amount, row.ID, err)
	}
	return pools, receipt, WriteDrain(ctx, q, row.ID, plan.Updates, plan.DeleteIDs)
}

// GiveHitPointsBack desfaz a perda do recibo: o PV recebe o que pagou, e cada poça temporária o dela.
func GiveHitPointsBack(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, row sqlcgen.Character, receipt PoolReceipt,
) (Pools, error) {
	effects, err := q.ListActiveEffectsByCharacter(ctx, row.ID)
	if err != nil {
		return Pools{}, fmt.Errorf("ler as poças de PV da ficha %d: %w", row.ID, err)
	}
	for _, drained := range receipt.Temp {
		if err := restoreTempPool(ctx, q, TempHpTarget, row.ID, effects, drained); err != nil {
			return Pools{}, err
		}
	}
	pools, err := ApplyToPools(ctx, q, cat, row, func(pools Pools) (Pools, error) {
		pools.HpCurrent += int64(receipt.FromPool)
		return pools, nil
	})
	if err != nil {
		return pools, fmt.Errorf("devolver %d PV à ficha %d: %w", receipt.FromPool, row.ID, err)
	}
	return pools, nil
}
