package sheet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// OS GESTOS DA MOCHILA decidem aqui o fato, lendo a ficha pela transação do gesto. A ficha do fato é a do item:
// quem chama diz QUAL item, e o decisor o lê para saber em que linha do tempo o fato mora. A regra do livro — o
// que cabe em qual item — fica com quem chama; aqui mora o que vira linha.

// AddItem põe o item na mochila e devolve a linha como ficou: sem id, ganha o próximo da tabela; sem createdAt,
// a hora de agora.
//
//	sheet.AddItem(ctx, q, id, sheet.ItemRow{CatalogID: &espada, Name: "Espada longa", Quantity: 1, Slots: 1})
func AddItem(ctx context.Context, q *sqlcgen.Queries, characterID int64, item ItemRow) (ItemRow, error) {
	if item.ID == 0 {
		next, err := nextSheetID(ctx, "character_items", fmt.Sprintf("pôr %q na ficha %d", item.Name, characterID))
		if err != nil {
			return ItemRow{}, err
		}
		item.ID = next
	}
	if item.CreatedAt == "" {
		item.CreatedAt = dbvalue.NowISO()
	}
	if item.Improvements == nil {
		item.Improvements = []string{}
	}
	return item, recordCharacterFacts(ctx, q, characterID, ItemAdded{Item: item})
}

// SetItemQuantity grava a pilha com a quantidade como ficou.
func SetItemQuantity(ctx context.Context, q *sqlcgen.Queries, itemID, quantity int64) error {
	return recordItemFact(ctx, q, itemID, ItemQuantitySet{ItemID: itemID, Quantity: quantity})
}

// EditItem grava o nome, a quantidade e os espaços do item.
func EditItem(ctx context.Context, q *sqlcgen.Queries, itemID int64, name string, quantity int64, slots float64) error {
	return recordItemFact(ctx, q, itemID, ItemEdited{ItemID: itemID, Name: name, Quantity: quantity, Slots: slots})
}

// EquipItem põe o item num lugar do corpo, e o vazio o guarda na mochila.
func EquipItem(ctx context.Context, q *sqlcgen.Queries, itemID int64, place string) error {
	return recordItemFact(ctx, q, itemID, ItemEquipped{ItemID: itemID, Place: optional(place)})
}

// ImproveItem grava as melhorias e o material do item, e o vazio é sem material. A escolha da melhoria que saiu vai
// junto: a melhoria mora num JSON, e a chave estrangeira não a alcança.
func ImproveItem(ctx context.Context, q *sqlcgen.Queries, itemID int64, improvements []string, material string) error {
	chosen, err := q.ImprovementChoicesOfItem(ctx, itemID)
	if err != nil {
		return fmt.Errorf("ler as escolhas das melhorias do item %d: %w", itemID, err)
	}
	var dropped []string
	for _, improvement := range chosen {
		if !slices.Contains(improvements, improvement) {
			dropped = append(dropped, improvement)
		}
	}
	return recordItemFact(ctx, q, itemID, ItemImproved{
		ItemID: itemID, Improvements: improvements, Material: optional(material), DroppedChoices: dropped,
	})
}

// EnchantItem grava o conjunto inteiro de encantos da arma, com a escolha que cada um pede.
func EnchantItem(ctx context.Context, q *sqlcgen.Queries, itemID int64, enchants []string, choices map[string]string) error {
	return recordItemFact(ctx, q, itemID, ItemEnchanted{ItemID: itemID, Enchants: enchants, Choices: choices})
}

// ToggleOversizedItem inverte a marca de categoria de tamanho maior da arma, e o espaço a mais que ela ocupa:
// um a mais ao marcar, um a menos ao desmarcar, com o mínimo de meio espaço (p106).
func ToggleOversizedItem(ctx context.Context, q *sqlcgen.Queries, itemID int64) error {
	item, err := itemRowOf(ctx, q, itemID)
	if err != nil {
		return err
	}
	marked, err := q.OversizedWeaponsOfCharacter(ctx, item.Characterid)
	if err != nil {
		return fmt.Errorf("ler as armas de categoria maior da ficha %d: %w", item.Characterid, err)
	}
	resized := ItemResized{ItemID: itemID, Oversized: true, Slots: item.Slots + 1}
	if slices.Contains(marked, itemID) {
		resized = ItemResized{ItemID: itemID, Oversized: false, Slots: max(item.Slots-1, 0.5)}
	}
	return recordCharacterFacts(ctx, q, item.Characterid, resized)
}

// SetItemChoice grava a escolha que o item pede.
func SetItemChoice(ctx context.Context, q *sqlcgen.Queries, itemID int64, choice string) error {
	return recordItemFact(ctx, q, itemID, ItemChoiceSet{ItemID: itemID, Choice: choice})
}

// SetImprovementChoice grava o que a melhoria do item pede escolher.
func SetImprovementChoice(ctx context.Context, q *sqlcgen.Queries, itemID int64, improvement, choice string) error {
	return recordItemFact(ctx, q, itemID, ImprovementChoiceSet{ItemID: itemID, ImprovementID: improvement, Choice: choice})
}

// ToggleItemMadeByOwner põe a marca de "feita por mim" no item que não a tem, e a tira do que tem.
func ToggleItemMadeByOwner(ctx context.Context, q *sqlcgen.Queries, itemID int64) error {
	item, err := itemRowOf(ctx, q, itemID)
	if err != nil {
		return err
	}
	marked, err := q.ItemsMadeByOwnerOfCharacter(ctx, item.Characterid)
	if err != nil {
		return fmt.Errorf("ler as marcas de feita por mim da ficha %d: %w", item.Characterid, err)
	}
	return recordCharacterFacts(ctx, q, item.Characterid,
		ItemMadeByOwner{ItemID: itemID, Made: !slices.Contains(marked, itemID)})
}

// LoadDose põe na arma uma dose do preparado `catalogID`. O preparado sai da mochila pelo fato dele.
func LoadDose(ctx context.Context, q *sqlcgen.Queries, weaponID int64, catalogID string) error {
	next, err := nextSheetID(ctx, "character_item_doses", fmt.Sprintf("carregar %s no item %d", catalogID, weaponID))
	if err != nil {
		return err
	}
	return recordItemFact(ctx, q, weaponID, DoseLoaded{ItemID: weaponID, DoseID: next, CatalogID: catalogID})
}

// SpendDose gasta a dose mais antiga do preparado `catalogID` na arma, e diz se havia uma: duas doses iguais são
// a mesma coisa. A arma que já não está na ficha não tem dose a gastar.
func SpendDose(ctx context.Context, q *sqlcgen.Queries, weaponID int64, catalogID string) (bool, error) {
	doses, err := q.DosesOfItem(ctx, weaponID)
	if err != nil {
		return false, fmt.Errorf("ler as doses do item %d: %w", weaponID, err)
	}
	for _, dose := range doses {
		if dose.Catalogid == catalogID {
			return true, recordItemFact(ctx, q, weaponID, DoseSpent{ItemID: weaponID, DoseID: dose.ID})
		}
	}
	return false, nil
}

// ReturnDose devolve à arma a dose que o golpe gastou. A arma pode ter saído da ficha, ou perdido a melhoria,
// depois do golpe: então não há para onde a dose voltar, e nada muda.
func ReturnDose(ctx context.Context, q *sqlcgen.Queries, weaponID int64, catalogID string) error {
	item, err := q.GetItem(ctx, weaponID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !HoldsDoses(item.Improvements)) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("ler o item %d: %w", weaponID, err)
	}
	next, err := nextSheetID(ctx, "character_item_doses", fmt.Sprintf("devolver %s ao item %d", catalogID, weaponID))
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, item.Characterid,
		DoseReturned{ItemID: weaponID, DoseID: next, CatalogID: catalogID})
}

// RemoveItem tira o item da ficha, com o que pende dele.
func RemoveItem(ctx context.Context, q *sqlcgen.Queries, itemID int64) error {
	return recordItemFact(ctx, q, itemID, ItemRemoved{ItemID: itemID})
}

// recordItemFact grava o fato na ficha do item.
func recordItemFact(ctx context.Context, q *sqlcgen.Queries, itemID int64, fact characterFact) error {
	item, err := itemRowOf(ctx, q, itemID)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, item.Characterid, fact)
}

func itemRowOf(ctx context.Context, q *sqlcgen.Queries, itemID int64) (sqlcgen.GetItemRow, error) {
	item, err := q.GetItem(ctx, itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return sqlcgen.GetItemRow{}, fmt.Errorf("o item %d não está em ficha nenhuma", itemID)
	}
	if err != nil {
		return sqlcgen.GetItemRow{}, fmt.Errorf("ler o item %d: %w", itemID, err)
	}
	return item, nil
}

// nextSheetID é o id da próxima linha de `table`, decidido dentro do gesto aberto: `what` diz o que pedia o id.
func nextSheetID(ctx context.Context, table, what string) (int64, error) {
	conn, open := journal.OpenTx(ctx)
	if !open {
		return 0, fmt.Errorf("%s pede um gesto aberto", what)
	}
	return db.NextID(ctx, conn, table)
}

// optional é o texto que o vazio deixa sem valor: o lugar do corpo, o material.
func optional(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}
