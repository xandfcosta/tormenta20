package sheet

import (
	"slices"

	"t20engine/infra/db"
)

// OS FATOS DA MOCHILA: um por decisão sobre o item (decisão do dono). O item que sai leva o que pende dele —
// encantos e as escolhas deles, a escolha do item, as das melhorias, as doses e as marcas —, cada tabela dita
// aqui, dos netos para o item: o banco os levaria em cascata, e a ficha refeita não.

// ItemRow é a linha de um item da mochila, como a tabela a guarda. As melhorias vão como lista, e a linha as grava
// no JSON da coluna.
type ItemRow struct {
	ID           int64    `json:"id"`
	CatalogID    *string  `json:"catalogId,omitempty"`
	Name         string   `json:"name"`
	Quantity     int64    `json:"quantity"`
	Slots        float64  `json:"slots"`
	Equipped     *string  `json:"equipped,omitempty"`
	Improvements []string `json:"improvements"`
	Material     *string  `json:"material,omitempty"`
	CreatedAt    string   `json:"createdAt"`
}

// ItemAdded é um item posto na mochila: do livro, caseiro ou entregue pelo mestre.
type ItemAdded struct {
	Item ItemRow `json:"item"`
}

func (ItemAdded) FactKind() string { return "item-added" }

func (f ItemAdded) rowChanges(id int64) []db.RowChange {
	r := f.Item
	return []db.RowChange{db.PutRow("character_items", map[string]any{
		"id": r.ID, "characterId": id, "catalogId": nullable(r.CatalogID), "name": r.Name, "quantity": r.Quantity,
		"slots": r.Slots, "equipped": nullable(r.Equipped), "improvements": MarshalStrings(&r.Improvements),
		"material": nullable(r.Material), "createdAt": r.CreatedAt,
	}, "id")}
}

// ItemQuantitySet é a pilha com a quantidade como ficou: um a mais na mochila, um consumido, uma dose carregada.
type ItemQuantitySet struct {
	ItemID   int64 `json:"itemId"`
	Quantity int64 `json:"quantity"`
}

func (ItemQuantitySet) FactKind() string { return "item-quantity-set" }

func (f ItemQuantitySet) rowChanges(int64) []db.RowChange {
	return []db.RowChange{itemPatch(f.ItemID, map[string]any{"quantity": f.Quantity})}
}

// ItemEdited é o nome, a quantidade e os espaços que o jogador escreveu no Editar do item.
type ItemEdited struct {
	ItemID   int64   `json:"itemId"`
	Name     string  `json:"name"`
	Quantity int64   `json:"quantity"`
	Slots    float64 `json:"slots"`
}

func (ItemEdited) FactKind() string { return "item-edited" }

func (f ItemEdited) rowChanges(int64) []db.RowChange {
	return []db.RowChange{itemPatch(f.ItemID, map[string]any{"name": f.Name, "quantity": f.Quantity, "slots": f.Slots})}
}

// ItemEquipped é o lugar do corpo onde o item está, e o vazio é o item guardado na mochila.
type ItemEquipped struct {
	ItemID int64   `json:"itemId"`
	Place  *string `json:"place,omitempty"`
}

func (ItemEquipped) FactKind() string { return "item-equipped" }

func (f ItemEquipped) rowChanges(int64) []db.RowChange {
	return []db.RowChange{itemPatch(f.ItemID, map[string]any{"equipped": nullable(f.Place)})}
}

// ItemImproved são as melhorias e o material como ficaram. As escolhas das melhorias que saíram vão junto, e as
// doses também, se a Injeção Alquímica saiu: sem ela, as doses não têm onde estar (decisão do dono).
type ItemImproved struct {
	ItemID         int64    `json:"itemId"`
	Improvements   []string `json:"improvements"`
	Material       *string  `json:"material,omitempty"`
	DroppedChoices []string `json:"droppedChoices,omitempty"`
}

func (ItemImproved) FactKind() string { return "item-improved" }

func (f ItemImproved) rowChanges(int64) []db.RowChange {
	changes := []db.RowChange{itemPatch(f.ItemID, map[string]any{
		"improvements": MarshalStrings(&f.Improvements), "material": nullable(f.Material),
	})}
	for _, improvement := range f.DroppedChoices {
		changes = append(changes, db.DeleteRow("character_item_improvement_choices",
			map[string]any{"itemId": f.ItemID, "improvementId": improvement}))
	}
	if !slices.Contains(f.Improvements, AlchemicalInjection) {
		changes = append(changes, db.DeleteRowsWhere("character_item_doses", map[string]any{"itemId": f.ItemID}))
	}
	return changes
}

// ItemEnchanted são os encantos da arma, o conjunto inteiro como o mestre o deixou, com a escolha que cada um
// pede (o tipo de criatura da Anticriatura, p335). O conjunto que havia sai antes.
type ItemEnchanted struct {
	ItemID   int64             `json:"itemId"`
	Enchants []string          `json:"enchants"`
	Choices  map[string]string `json:"choices,omitempty"`
}

func (ItemEnchanted) FactKind() string { return "item-enchanted" }

func (f ItemEnchanted) rowChanges(int64) []db.RowChange {
	changes := []db.RowChange{
		db.DeleteRowsWhere("character_item_enchant_choices", map[string]any{"itemId": f.ItemID}),
		db.DeleteRowsWhere("character_item_enchants", map[string]any{"itemId": f.ItemID}),
	}
	for _, enchant := range f.Enchants {
		changes = append(changes, db.PutRow("character_item_enchants",
			map[string]any{"itemId": f.ItemID, "enchantId": enchant}, "itemId", "enchantId"))
		if choice, chooses := f.Choices[enchant]; chooses {
			changes = append(changes, db.PutRow("character_item_enchant_choices",
				map[string]any{"itemId": f.ItemID, "enchantId": enchant, "choice": choice}, "itemId", "enchantId"))
		}
	}
	return changes
}

// ItemResized é a arma marcada, ou desmarcada, como feita para uma categoria de tamanho maior, com os espaços que
// ela passa a ocupar (p106).
type ItemResized struct {
	ItemID    int64   `json:"itemId"`
	Oversized bool    `json:"oversized"`
	Slots     float64 `json:"slots"`
}

func (ItemResized) FactKind() string { return "item-resized" }

func (f ItemResized) rowChanges(int64) []db.RowChange {
	mark := db.DeleteRow("character_oversized_weapons", map[string]any{"itemId": f.ItemID})
	if f.Oversized {
		mark = db.PutRow("character_oversized_weapons", map[string]any{"itemId": f.ItemID}, "itemId")
	}
	return []db.RowChange{mark, itemPatch(f.ItemID, map[string]any{"slots": f.Slots})}
}

// ItemChoiceSet é a escolha que o item pede: o deus do amuleto, a escola do grimório, o tipo do parceiro.
type ItemChoiceSet struct {
	ItemID int64  `json:"itemId"`
	Choice string `json:"choice"`
}

func (ItemChoiceSet) FactKind() string { return "item-choice-set" }

func (f ItemChoiceSet) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.PutRow("character_item_choices",
		map[string]any{"itemId": f.ItemID, "choice": f.Choice}, "itemId")}
}

// ImprovementChoiceSet é o que uma melhoria do item pede escolher: a magia do esotérico harmonizado, a habilidade
// que a arma harmonizada paga.
type ImprovementChoiceSet struct {
	ItemID        int64  `json:"itemId"`
	ImprovementID string `json:"improvementId"`
	Choice        string `json:"choice"`
}

func (ImprovementChoiceSet) FactKind() string { return "improvement-choice-set" }

func (f ImprovementChoiceSet) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.PutRow("character_item_improvement_choices",
		map[string]any{"itemId": f.ItemID, "improvementId": f.ImprovementID, "choice": f.Choice},
		"itemId", "improvementId")}
}

// ItemMadeByOwner é a marca de que quem tem o item o fabricou, posta ou tirada.
type ItemMadeByOwner struct {
	ItemID int64 `json:"itemId"`
	Made   bool  `json:"made"`
}

func (ItemMadeByOwner) FactKind() string { return "item-made-by-owner" }

func (f ItemMadeByOwner) rowChanges(int64) []db.RowChange {
	if f.Made {
		return []db.RowChange{db.PutRow("character_item_made_by_owner", map[string]any{"itemId": f.ItemID}, "itemId")}
	}
	return []db.RowChange{db.DeleteRow("character_item_made_by_owner", map[string]any{"itemId": f.ItemID})}
}

// DoseLoaded é a dose posta na arma da Injeção Alquímica (p165), com o id que ela ganha. O preparado que a deu
// sai da mochila no fato dele.
type DoseLoaded struct {
	ItemID    int64  `json:"itemId"`
	DoseID    int64  `json:"doseId"`
	CatalogID string `json:"catalogId"`
}

func (DoseLoaded) FactKind() string { return "dose-loaded" }

func (f DoseLoaded) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.PutRow("character_item_doses",
		map[string]any{"id": f.DoseID, "itemId": f.ItemID, "catalogId": f.CatalogID}, "id")}
}

// DoseSpent é a dose que o golpe gastou, quando o mestre disse que acertou.
type DoseSpent struct {
	ItemID int64 `json:"itemId"`
	DoseID int64 `json:"doseId"`
}

func (DoseSpent) FactKind() string { return "dose-spent" }

func (f DoseSpent) rowChanges(int64) []db.RowChange {
	return []db.RowChange{db.DeleteRow("character_item_doses", map[string]any{"id": f.DoseID})}
}

// DoseReturned é a dose que volta à arma quando o ataque que a gastou é cancelado.
type DoseReturned struct {
	ItemID    int64  `json:"itemId"`
	DoseID    int64  `json:"doseId"`
	CatalogID string `json:"catalogId"`
}

func (DoseReturned) FactKind() string { return "dose-returned" }

func (f DoseReturned) rowChanges(id int64) []db.RowChange {
	return DoseLoaded(f).rowChanges(id)
}

// ItemRemoved é o item que sai da ficha, com o que pende dele.
type ItemRemoved struct {
	ItemID int64 `json:"itemId"`
}

func (ItemRemoved) FactKind() string { return "item-removed" }

func (f ItemRemoved) rowChanges(int64) []db.RowChange {
	ofTheItem := map[string]any{"itemId": f.ItemID}
	return []db.RowChange{
		db.DeleteRowsWhere("character_item_enchant_choices", ofTheItem),
		db.DeleteRowsWhere("character_item_enchants", ofTheItem),
		db.DeleteRowsWhere("character_item_choices", ofTheItem),
		db.DeleteRowsWhere("character_item_improvement_choices", ofTheItem),
		db.DeleteRowsWhere("character_item_doses", ofTheItem),
		db.DeleteRowsWhere("character_oversized_weapons", ofTheItem),
		db.DeleteRowsWhere("character_item_made_by_owner", ofTheItem),
		db.DeleteRow("character_items", map[string]any{"id": f.ItemID}),
	}
}

func itemPatch(itemID int64, columns map[string]any) db.RowChange {
	return db.PatchRow("character_items", map[string]any{"id": itemID}, columns)
}

// boolColumn é o sim ou não como a coluna INTEGER o guarda.
func boolColumn(yes bool) int64 {
	if yes {
		return 1
	}
	return 0
}

// nullable é o texto opcional como a coluna o guarda: o nil vira NULL.
func nullable(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
