package character

import (
	"context"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// SetHpTo crava o PV atual num valor exato.
//
// Tem UM chamador de verdade — o gerador do elenco de teste, que precisa de
// ficha machucada para a tela ter o que mostrar. É o único gesto que declara um
// TOTAL em vez de um passo, e por isso não drena PV temporários: drenar é regra
// de pancada, e isto aqui não é uma pancada. Ele abre o próprio gesto: o funil grava o dano com o fato dele.
func (p Plays) SetHpTo(ctx context.Context, c sqlcgen.Character, current int64) error {
	return p.inTx(ctx, "cravar o PV", func(ctx context.Context, q *sqlcgen.Queries) error {
		_, err := sheet.ApplyToPools(ctx, q, p.catalogs, c, func(pools sheet.Pools) (sheet.Pools, error) {
			pools.HpCurrent = current
			return pools, nil
		})
		return err
	})
}
