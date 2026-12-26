package sheetui

import (
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O PREÇO A MAIS no diálogo de melhorias: o das melhorias, pelo número delas (Tabela 3-7, p164), e o do material, que conta
// como uma melhoria e ainda soma o seu (p166). O que o verbete já traz está no preço dele e só empurra a conta para a linha
// seguinte da tabela. A melhoria da mesa fica de fora: quem diz quanto ela custa é o mestre.

const addedPriceLabel = "Preço a mais no item: T$ "

// writtenAddedPrice é a frase escrita pelo servidor, para o diálogo não nascer vazio antes de o Datastar avaliar.
func writtenAddedPrice(sheet itemSheet) string {
	taken, material := 0, 0
	for _, choice := range sheet.Improvements {
		if choice.Active && !choice.FromTable {
			taken++
		}
	}
	for _, choice := range sheet.Materials {
		if choice.Active {
			taken++
			material = choice.Tibar
		}
	}
	return addedPriceLabel + strconv.Itoa(pricesByAdded(sheet)[min(taken, book.MaxItemImprovements)]+material)
}

// addedPriceText é a mesma frase viva, sobre o que está ligado no diálogo agora.
func addedPriceText(sheet itemSheet) string {
	steps := []string{}
	for _, tibar := range pricesByAdded(sheet) {
		steps = append(steps, strconv.Itoa(tibar))
	}
	materials := []string{}
	for _, choice := range sheet.Materials {
		materials = append(materials, "'"+choice.ID+"': "+strconv.Itoa(choice.Tibar))
	}
	taken := "$item_improvements.filter(id => !id.startsWith('" + engine.TableImprovementPrefix + "')).length + ($item_material ? 1 : 0)"
	return "'" + addedPriceLabel + "' + ([" + strings.Join(steps, ", ") + "][Math.min(" + taken + ", " +
		strconv.Itoa(book.MaxItemImprovements) + ")] + (({" + strings.Join(materials, ", ") + "})[$item_material] || 0))"
}

// pricesByAdded é o preço a mais de pôr 0, 1, 2… melhorias neste item, além das que o verbete já traz.
func pricesByAdded(sheet itemSheet) []int {
	prices := []int{}
	for added := range book.MaxItemImprovements + 1 {
		prices = append(prices, book.ImprovementsPrice(sheet.BuiltInSlots+added)-book.ImprovementsPrice(sheet.BuiltInSlots))
	}
	return prices
}
