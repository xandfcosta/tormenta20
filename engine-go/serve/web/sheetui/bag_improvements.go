package sheetui

import (
	"sort"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// MELHORIA E MATERIAL na folha do item: o que se oferece. A regra de quem cabe em quem é da decisão
// (`sheet.OverlayFits`, cobrada pelo `sheet.Decision.ImproveItem`), e a lista filtra pela mesma função.

// thatFitOverlays são as melhorias (ou materiais) que cabem no item.
//
// O filtro é a mesma regra que a decisão cobra ao gravar (`sheet.OverlayFits`): a lista mostra o que
// cabe, e quem recusa o resto é a decisão. A que já está no item fica mesmo sem caber, para poder sair.
func thatFitOverlays(category string, item book.Item, applied []string) []overlayChoice {
	choices := []overlayChoice{}
	for _, entry := range book.Catalogs().Items {
		if entry.Category != category {
			continue
		}
		fits := sheet.OverlayFits(entry, item)
		if !fits && !contemTraco(applied, entry.ID) {
			continue
		}
		effect := overlaySummary(entry, item)
		if entry.ID == engine.ImprovedItemImprovement && fits {
			effect = book.ImprovedSummary(item)
		}
		choices = append(choices, overlayChoice{
			ID: entry.ID, Name: entry.Name, Effect: effect,
			Price: overlayPrice(entry, item), Active: contemTraco(applied, entry.ID),
		})
	}
	sort.SliceStable(choices, func(a, b int) bool { return choices[a].Name < choices[b].Name })
	return choices
}

// overlayPrice é o preço da melhoria, ou o do material para este item. O material que está no item sem caber mais não tem
// preço de venda, e sai vazio.
func overlayPrice(overlay, item book.Item) string {
	if overlay.PriceByItem == nil {
		return sheet.WithComma(overlay.Price)
	}
	tibar, sold := book.MaterialPrice(overlay, item)
	if !sold {
		return ""
	}
	return sheet.WithComma(float64(tibar))
}

// offerTableImprovements põe as melhorias da mesa na folha do item, antes das do livro. A que já está
// no item segue na lista mesmo sem caber mais: o mestre pode tê-la dado a outra pessoa, e ela precisa
// poder sair.
func offerTableImprovements(entry *itemSheet, dto sheet.CharacterDTO, item sheet.ItemDTO) {
	catalog := catalogItem(item)
	if dto.Ruleset == nil || catalog == nil || !entry.Overlayable {
		return
	}
	applied := savedImprovements(item.Improvements)
	choices, rows := []overlayChoice{}, []overlayRow{}
	for _, improvement := range dto.Ruleset.TableImprovements() {
		active := contemTraco(applied, improvement.ID)
		if !active && !book.TableImprovementOffered(improvement, dto.ID, *catalog) {
			continue
		}
		effect := book.WrittenSum(improvement.Effect)
		choices = append(choices, overlayChoice{ID: improvement.ID, Name: improvement.Name, Effect: effect, Active: active, FromTable: true})
		if active {
			rows = append(rows, overlayRow{Name: improvement.Name, Effect: effect})
		}
	}
	entry.Improvements = append(choices, entry.Improvements...)
	entry.Overlays = append(rows, entry.Overlays...)
}

// tableImprovementNames são as melhorias da mesa que estão no item, para o crachá dele. `itemOverlays`
// só conhece o livro.
func tableImprovementNames(world *engine.Ruleset, item sheet.ItemDTO) []string {
	names := []string{}
	if world == nil || catalogItem(item) == nil {
		return names
	}
	applied := savedImprovements(item.Improvements)
	for _, improvement := range world.TableImprovements() {
		if contemTraco(applied, improvement.ID) {
			names = append(names, improvement.Name)
		}
	}
	return names
}
