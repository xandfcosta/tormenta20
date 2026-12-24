package sheet

import (
	"slices"
)

// OS FATOS DA MOCHILA: um por decisão sobre o item (decisão do dono). O item que sai leva o que pende dele —
// encantos e as escolhas deles, a escolha do item, as das melhorias, as doses e as marcas —, porque tudo isso mora
// DENTRO do item (`CarriedItem`).

// ItemRow é a linha de um item da mochila, como o fato a guarda. As melhorias vão como lista, e a ficha as guarda
// em JSON.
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

func (f ItemAdded) applyTo(s *CharacterState) error {
	r := f.Item
	s.Items = with(s.Items, CarriedItem{
		ID: r.ID, CatalogID: r.CatalogID, Name: r.Name, Quantity: r.Quantity, Slots: r.Slots, Equipped: r.Equipped,
		Improvements: MarshalStrings(&r.Improvements), Material: r.Material, CreatedAt: r.CreatedAt,
	}, itemOrder)
	return nil
}

// ItemQuantitySet é a pilha com a quantidade como ficou: um a mais na mochila, um consumido, uma dose carregada.
type ItemQuantitySet struct {
	ItemID   int64 `json:"itemId"`
	Quantity int64 `json:"quantity"`
}

func (ItemQuantitySet) FactKind() string { return "item-quantity-set" }

func (f ItemQuantitySet) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) { i.Quantity = f.Quantity })
}

// ItemEdited é o nome, a quantidade e os espaços que o jogador escreveu no Editar do item.
type ItemEdited struct {
	ItemID   int64   `json:"itemId"`
	Name     string  `json:"name"`
	Quantity int64   `json:"quantity"`
	Slots    float64 `json:"slots"`
}

func (ItemEdited) FactKind() string { return "item-edited" }

func (f ItemEdited) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) { i.Name, i.Quantity, i.Slots = f.Name, f.Quantity, f.Slots })
}

// ItemEquipped é o lugar do corpo onde o item está, e o vazio é o item guardado na mochila.
type ItemEquipped struct {
	ItemID int64   `json:"itemId"`
	Place  *string `json:"place,omitempty"`
}

func (ItemEquipped) FactKind() string { return "item-equipped" }

func (f ItemEquipped) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) { i.Equipped = f.Place })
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

func (f ItemImproved) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) {
		i.Improvements, i.Material = MarshalStrings(&f.Improvements), f.Material
		i.ImprovementChoices = without(i.ImprovementChoices, func(c ImprovementChoice) bool {
			return slices.Contains(f.DroppedChoices, c.ImprovementID)
		})
		if !slices.Contains(f.Improvements, AlchemicalInjection) {
			i.Doses = nil
		}
	})
}

// ItemEnchanted são os encantos da arma, o conjunto inteiro como o mestre o deixou, com a escolha que cada um
// pede (o tipo de criatura da Anticriatura, p335). O conjunto que havia sai antes.
type ItemEnchanted struct {
	ItemID   int64             `json:"itemId"`
	Enchants []string          `json:"enchants"`
	Choices  map[string]string `json:"choices,omitempty"`
}

func (ItemEnchanted) FactKind() string { return "item-enchanted" }

func (f ItemEnchanted) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) {
		i.Enchants = nil
		for _, id := range f.Enchants {
			enchant := ItemEnchant{EnchantID: id}
			if choice, chooses := f.Choices[id]; chooses {
				enchant.Choice = &choice
			}
			i.Enchants = with(i.Enchants, enchant, enchantOrder)
		}
	})
}

// ItemResized é a arma marcada, ou desmarcada, como feita para uma categoria de tamanho maior, com os espaços que
// ela passa a ocupar (p106).
type ItemResized struct {
	ItemID    int64   `json:"itemId"`
	Oversized bool    `json:"oversized"`
	Slots     float64 `json:"slots"`
}

func (ItemResized) FactKind() string { return "item-resized" }

func (f ItemResized) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) { i.Oversized, i.Slots = f.Oversized, f.Slots })
}

// ItemChoiceSet é a escolha que o item pede: o deus do amuleto, a escola do grimório, o tipo do parceiro.
type ItemChoiceSet struct {
	ItemID int64  `json:"itemId"`
	Choice string `json:"choice"`
}

func (ItemChoiceSet) FactKind() string { return "item-choice-set" }

func (f ItemChoiceSet) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) { i.Choice = &f.Choice })
}

// ImprovementChoiceSet é o que uma melhoria do item pede escolher: a magia do esotérico harmonizado, a habilidade
// que a arma harmonizada paga.
type ImprovementChoiceSet struct {
	ItemID        int64  `json:"itemId"`
	ImprovementID string `json:"improvementId"`
	Choice        string `json:"choice"`
}

func (ImprovementChoiceSet) FactKind() string { return "improvement-choice-set" }

func (f ImprovementChoiceSet) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) {
		i.ImprovementChoices = with(i.ImprovementChoices,
			ImprovementChoice{ImprovementID: f.ImprovementID, Choice: f.Choice}, improvementChoiceOrder)
	})
}

// ItemMadeByOwner é a marca de que quem tem o item o fabricou, posta ou tirada.
type ItemMadeByOwner struct {
	ItemID int64 `json:"itemId"`
	Made   bool  `json:"made"`
}

func (ItemMadeByOwner) FactKind() string { return "item-made-by-owner" }

func (f ItemMadeByOwner) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) { i.MadeByOwner = f.Made })
}

// DoseLoaded é a dose posta na arma da Injeção Alquímica (p165), com o id que ela ganha. O preparado que a deu
// sai da mochila no fato dele.
type DoseLoaded struct {
	ItemID    int64  `json:"itemId"`
	DoseID    int64  `json:"doseId"`
	CatalogID string `json:"catalogId"`
}

func (DoseLoaded) FactKind() string { return "dose-loaded" }

func (f DoseLoaded) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) {
		i.Doses = with(i.Doses, WeaponDose{ID: f.DoseID, CatalogID: f.CatalogID}, doseOrder)
	})
}

// DoseSpent é a dose que o golpe gastou, quando o mestre disse que acertou.
type DoseSpent struct {
	ItemID int64 `json:"itemId"`
	DoseID int64 `json:"doseId"`
}

func (DoseSpent) FactKind() string { return "dose-spent" }

func (f DoseSpent) applyTo(s *CharacterState) error {
	return s.changeItem(f.ItemID, func(i *CarriedItem) {
		i.Doses = without(i.Doses, func(d WeaponDose) bool { return d.ID == f.DoseID })
	})
}

// DoseReturned é a dose que volta à arma quando o ataque que a gastou é cancelado.
type DoseReturned struct {
	ItemID    int64  `json:"itemId"`
	DoseID    int64  `json:"doseId"`
	CatalogID string `json:"catalogId"`
}

func (DoseReturned) FactKind() string { return "dose-returned" }

func (f DoseReturned) applyTo(s *CharacterState) error {
	return DoseLoaded(f).applyTo(s)
}

// ItemRemoved é o item que sai da ficha, com o que pende dele.
type ItemRemoved struct {
	ItemID int64 `json:"itemId"`
}

func (ItemRemoved) FactKind() string { return "item-removed" }

func (f ItemRemoved) applyTo(s *CharacterState) error {
	s.Items = without(s.Items, func(i CarriedItem) bool { return i.ID == f.ItemID })
	return nil
}
