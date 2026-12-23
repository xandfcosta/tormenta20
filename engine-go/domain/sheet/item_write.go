package sheet

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// SpendDose gasta a dose mais antiga do preparado `catalogID` na arma, e diz se havia uma: duas doses iguais são
// a mesma coisa. A arma que já não está na ficha não tem dose a gastar.
//
//	spent, err := d.SpendDose(espada, "acido")
func (d *Decision) SpendDose(weaponID int64, catalogID string) (bool, error) {
	doses, err := rowsOf[sqlcgen.CharacterItemDose](d.sheet, "character_item_doses")
	if err != nil {
		return false, err
	}
	slices.SortFunc(doses, func(a, b sqlcgen.CharacterItemDose) int { return cmp.Compare(a.ID, b.ID) })
	for _, dose := range doses {
		if dose.Itemid == weaponID && dose.Catalogid == catalogID {
			return true, d.add(DoseSpent{ItemID: weaponID, DoseID: dose.ID})
		}
	}
	return false, nil
}

// ReturnDose devolve à arma a dose que o golpe gastou. A arma pode ter saído da ficha, ou perdido a melhoria,
// depois do golpe: então não há para onde a dose voltar, e nada muda.
func (d *Decision) ReturnDose(weaponID int64, catalogID string) error {
	items, err := rowsOf[sqlcgen.CharacterItem](d.sheet, "character_items")
	if err != nil {
		return err
	}
	at := slices.IndexFunc(items, func(item sqlcgen.CharacterItem) bool { return item.ID == weaponID })
	if at < 0 || !HoldsDoses(items[at].Improvements) {
		return nil
	}
	return d.add(DoseReturned{ItemID: weaponID, DoseID: d.newID(), CatalogID: catalogID})
}

// nextSheetID é o id da próxima linha de `table`, decidido dentro do gesto aberto: `what` diz o que pedia o id.
func nextSheetID(ctx context.Context, table, what string) (int64, error) {
	conn, open := journal.OpenTx(ctx)
	if !open {
		return 0, fmt.Errorf("%s pede um gesto aberto", what)
	}
	return db.SheetRows.NextID(ctx, conn, table)
}

// optional é o texto que o vazio deixa sem valor: o lugar do corpo, o material.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}
