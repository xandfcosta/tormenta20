package character

import (
	"context"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// ApplyLevelSwap grava a troca planejada pelo `sheet.SwapLevelChoice`.
func (p Plays) ApplyLevelSwap(ctx context.Context, row sqlcgen.Character, swap sheet.LevelSwap) error {
	return p.inTx(ctx, "trocar a escolha", func(ctx context.Context, q *sqlcgen.Queries) error {
		if err := sheet.ApplyLevelSwap(ctx, q, row.ID, swap); err != nil {
			return err
		}
		return sheet.PlaceLevelChoices(ctx, q, p.catalogs, row)
	})
}
