package sheetui

import (
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// Um grupo com mais linhas do que a folha tem campos perderia a última escolha, calado.
func TestEveryCountedGroupFitsTheSlotsOfTheSheet(t *testing.T) {
	for _, spell := range book.Catalogs().Spells {
		if spell.Partner == nil {
			continue
		}
		for _, group := range spell.Partner.Groups {
			if lines := len(engine.CountedPartnersOf(*spell.Partner, group)); lines > spellPartnerSlots {
				t.Errorf("%s: o grupo %q tem %d linhas, e a folha tem %d campos (`spellPartnerSlots`)", spell.ID, group.ID, lines, spellPartnerSlots)
			}
		}
	}
}
