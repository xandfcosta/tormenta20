package sheetui

import (
	"strings"

	"t20engine/domain/sheet"
)

// bodyTraitRow é um sentido ou uma imunidade no bloco da aba Combate.
type bodyTraitRow struct {
	Text string
	// From é quem o dá, e até quando: "Osteon", "Heroísmo · até o fim da cena".
	From string
}

func bodyTraitRows(dto sheet.CharacterDTO) []bodyTraitRow {
	var rows []bodyTraitRow
	for _, trait := range sheet.SensesAndImmunities(dto) {
		givers := make([]string, 0, len(trait.Givers))
		for _, giver := range trait.Givers {
			from := giver.Name
			if giver.Scope != "" {
				from += " · " + scopeLabel(giver.Scope)
			}
			givers = append(givers, from)
		}
		rows = append(rows, bodyTraitRow{Text: trait.Text, From: strings.Join(givers, "; ")})
	}
	return rows
}
