package sheet

import (
	"fmt"
	"slices"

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
// volta como era: os campos, o id e o createdAt dela.
type DrainedPool struct {
	EffectID  int64  `json:"effectId"`
	CreatedAt string `json:"createdAt"`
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
//	err := d.GiveManaBack(receipt)
func (d *Decision) GiveManaBack(receipt PoolReceipt) error {
	return d.giveBack(TempMpTarget, receipt, func(pools *Pools) { pools.MpCurrent += int64(receipt.FromPool) })
}

// GiveHitPointsBack desfaz a perda do recibo: o PV recebe o que pagou, e cada poça temporária o dela.
func (d *Decision) GiveHitPointsBack(receipt PoolReceipt) error {
	return d.giveBack(TempHpTarget, receipt, func(pools *Pools) { pools.HpCurrent += int64(receipt.FromPool) })
}

// giveBack devolve às poças do vital `target` o que o recibo diz, e ao poço o que saiu dele.
func (d *Decision) giveBack(target string, receipt PoolReceipt, toPool func(*Pools)) error {
	for _, drained := range receipt.Temp {
		if err := d.restoreTempPool(target, drained); err != nil {
			return err
		}
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	if _, err := d.ApplyToPools(&dto, func(pools Pools) (Pools, error) {
		toPool(&pools)
		return pools, nil
	}); err != nil {
		return fmt.Errorf("devolver %d à ficha %d: %w", receipt.FromPool, dto.ID, err)
	}
	return nil
}

// restoreTempPool soma de volta à poça do vital `target` que ainda existe, e recria a que foi
// apagada. A linha que perdeu o modificador recebe o dele de volta, sem perder os outros.
func (d *Decision) restoreTempPool(target string, drained DrainedPool) error {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return fmt.Errorf("ler as poças da ficha %d: %w", d.sheet.ID, err)
	}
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
	pool := EffectRow{
		ID: drained.EffectID, Source: drained.Source, CatalogID: drained.CatalogID, Scope: drained.Scope,
		Modifiers: StoredModifiersJSON(withTempAmount(target, mods, current+drained.Amount)), CreatedAt: drained.CreatedAt,
	}
	switch {
	case at >= 0:
		pool.ID, pool.Source, pool.CreatedAt = effects[at].ID, effects[at].Source, effects[at].Createdat
	case pool.ID == 0:
		return fmt.Errorf("o recibo da poça %s (%s) não diz o id que ela tinha, e ela não tem onde voltar",
			drained.CatalogID, drained.Scope)
	}
	return d.add(TempPoolRestored{Pool: pool})
}

// LoseHitPointsKeepingReceipt tira `amount` de PV pela ordem do livro — os temporários primeiro, o maior
// antes (p106) — e devolve o recibo de onde cada ponto saiu, para quem pode ter de desfazer a perda (o PV
// do gasto da Tumular, que o cancelamento do golpe devolve). Quem chega a 0 cai pelo funil (p236).
//
//	receipt, err := d.LoseHitPointsKeepingReceipt(&dto, 5)
func (d *Decision) LoseHitPointsKeepingReceipt(dto *CharacterDTO, amount int) (PoolReceipt, error) {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return PoolReceipt{}, fmt.Errorf("ler as poças de PV da ficha %d: %w", dto.ID, err)
	}
	var receipt PoolReceipt
	if _, err := d.ApplyToPools(dto, func(pools Pools) (Pools, error) {
		plan, err := d.DrainTempHpAndHit(pools.HpCurrent, amount)
		receipt = receiptOf(TempHpTarget, effects, plan.Drained, int(pools.HpCurrent)-plan.HpCurrent)
		pools.HpCurrent = int64(plan.HpCurrent)
		return pools, err
	}); err != nil {
		return PoolReceipt{}, fmt.Errorf("tirar %d PV da ficha %d: %w", amount, dto.ID, err)
	}
	return receipt, nil
}
