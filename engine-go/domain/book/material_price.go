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
	case item.Esoteric:
		tibar = prices.Esoteric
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

// esotericEffects são o que o material faz no esotérico (p166-167). Só o da madeira tollon entra na conta da ficha: os
// outros mexem na magia ou em quem está perto, e quem os aplica é o mestre.
var esotericEffects = map[string]string{
	"material-aco-rubi":         "a magia que causa dano ignora 10 de RD e a imunidade a dano de lefeu",
	"material-adamante":         "ao lançar magia de dano, +1 PM para rolar de novo os resultados 1",
	"material-gelo-eterno":      "na magia de frio que causa dano, role de novo os resultados 1",
	"material-madeira-tollon":   "+2 em resistência contra magia",
	"material-materia-vermelha": "–2 em resistência contra magia para você e os inimigos em alcance curto; –2 em perícias de Carisma, menos Intimidação",
	"material-mitral":           "ao lançar magia, +2 PM para +2 na CD dela",
}

// EsotericMaterialEffect é o que o material faz no esotérico, em uma linha.
//
//	book.EsotericMaterialEffect("material-mitral") // "ao lançar magia, +2 PM para +2 na CD dela"
func EsotericMaterialEffect(materialID string) string { return esotericEffects[materialID] }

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
