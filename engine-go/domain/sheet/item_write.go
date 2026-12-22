package sheet

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// AS DOSES QUE O GOLPE GASTA E DEVOLVE ainda passam pela borda da rota, e decidem aqui o fato, sobre a ficha
// refeita da linha do tempo. A ficha do fato é a da arma: quem chama diz QUAL arma, e achar de que ficha ela é
// (`itemOwnerOf`) é a única leitura das tabelas — é o índice que diz em que linha do tempo o fato mora, e não uma
// decisão sobre a ficha. Os gestos da mochila e do item escolhido já decidem pela `Decision`
// (`bag_decisions.go`, `chosen_item_decisions.go`).

// SpendDose gasta a dose mais antiga do preparado `catalogID` na arma, e diz se havia uma: duas doses iguais são
// a mesma coisa. A arma que já não está na ficha não tem dose a gastar.
func SpendDose(ctx context.Context, q *sqlcgen.Queries, weaponID int64, catalogID string) (bool, error) {
	owner, found, err := itemOwnerOf(ctx, q, weaponID)
	if err != nil || !found {
		return false, err
	}
	state, err := sheetRecorder.Load(ctx, q, owner)
	if err != nil {
		return false, err
	}
	doses, err := rowsOf[sqlcgen.CharacterItemDose](state, "character_item_doses")
	if err != nil {
		return false, err
	}
	slices.SortFunc(doses, func(a, b sqlcgen.CharacterItemDose) int { return cmp.Compare(a.ID, b.ID) })
	for _, dose := range doses {
		if dose.Itemid == weaponID && dose.Catalogid == catalogID {
			return true, recordCharacterFacts(ctx, q, state, DoseSpent{ItemID: weaponID, DoseID: dose.ID})
		}
	}
	return false, nil
}

// ReturnDose devolve à arma a dose que o golpe gastou. A arma pode ter saído da ficha, ou perdido a melhoria,
// depois do golpe: então não há para onde a dose voltar, e nada muda.
func ReturnDose(ctx context.Context, q *sqlcgen.Queries, weaponID int64, catalogID string) error {
	owner, found, err := itemOwnerOf(ctx, q, weaponID)
	if err != nil || !found {
		return err
	}
	state, err := sheetRecorder.Load(ctx, q, owner)
	if err != nil {
		return err
	}
	item, err := state.item(weaponID)
	if err != nil || !HoldsDoses(item.Improvements) {
		return err
	}
	next, err := nextSheetID(ctx, "character_item_doses", fmt.Sprintf("devolver %s ao item %d", catalogID, weaponID))
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, state, DoseReturned{ItemID: weaponID, DoseID: next, CatalogID: catalogID})
}

// itemOwnerOf é a ficha de quem o item é, pelo índice das tabelas: é o que diz em que linha do tempo o fato mora.
func itemOwnerOf(ctx context.Context, q *sqlcgen.Queries, itemID int64) (int64, bool, error) {
	item, err := q.GetItem(ctx, itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("ler de quem é o item %d: %w", itemID, err)
	}
	return item.Characterid, true, nil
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
