package book

// PricedKind é um tipo de item da Tabela 3-9 (p167) e o que o material cobra a mais nele.
type PricedKind struct {
	Name  string
	Tibar int
}

// MaterialPrice é o que o material cobra a mais NESTE item (Tabela 3-9, p167): a armadura pesada paga mais que a leve, e o
// travessão do livro é falso, porque o material não se vende para ele.
//
//	book.MaterialPrice(material, item) // 18000, true: adamante na armadura completa
func MaterialPrice(material, item Item) (tibar int, sold bool) {
	prices := material.PriceByItem
	if prices == nil {
		return 0, false
	}
	switch {
	case item.Category == "armor-light":
		tibar = prices.ArmorLight
	case item.Category == "armor-heavy":
		tibar = prices.ArmorHeavy
	case ItemFamily(item) == "weapon":
		tibar = prices.Weapon
	case ItemFamily(item) == "shield":
		tibar = prices.Shield
	}
	return tibar, tibar > 0
}

// MaterialPrices são os preços do material na ordem da Tabela 3-9, sem os tipos em que ele não se vende. Vazio no que
// não é material.
//
//	book.MaterialPrices(material) // na madeira tollon: arma 1500, escudo 1500, esotérico 1500
func MaterialPrices(material Item) []PricedKind {
	prices := material.PriceByItem
	if prices == nil {
		return nil
	}
	sold := []PricedKind{}
	for _, kind := range []PricedKind{
		{"arma", prices.Weapon}, {"armadura leve", prices.ArmorLight}, {"armadura pesada", prices.ArmorHeavy},
		{"escudo", prices.Shield}, {"esotérico", prices.Esoteric},
	} {
		if kind.Tibar > 0 {
			sold = append(sold, kind)
		}
	}
	return sold
}
