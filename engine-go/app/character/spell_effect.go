package character

import (
	"context"
	"fmt"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// writeSpellEffect grava o efeito de uma magia numa ficha, dentro da transação de quem chama, e devolve o id da
// linha. Qual linha e com o quê é do `sheet.SpellEffectApplied`; o Aplicar já decide pela `Decision`.
//
// Quem a chama pela transação passa o `q` dela: a conjuração cobra o PM na mesma.
func writeSpellEffect(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, spellID string, w sheet.SpellEffectWrite,
) (int64, error) {
	effects, err := q.ListActiveEffectsByCharacter(ctx, characterID)
	if err != nil {
		return 0, fmt.Errorf("ler os efeitos da ficha %d: %w", characterID, err)
	}
	applied, err := sheet.SpellEffectApplied(effects, spellID, w)
	if err != nil {
		return 0, err
	}
	row, err := sheet.RecordEffect(ctx, q, characterID, applied)
	if err != nil {
		return 0, fmt.Errorf("gravar %q (%s) na ficha %d: %w", spellID, w.Scope, characterID, err)
	}
	return row.ID, nil
}
