package sheetui

import (
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// Um grupo com mais linhas do que a folha tem campos perderia a última escolha, calado.
func TestEveryCountedGroupFitsTheSlotsOfTheSheet(t *testing.T) {
	measured := 0
	for _, spell := range book.Catalogs().Spells {
		if spell.Partner == nil {
			continue
		}
		for _, group := range spell.Partner.Groups {
			lines := len(engine.CountedPartnersOf(*spell.Partner, group))
			measured += lines
			if lines > spellPartnerSlots {
				t.Errorf("%s: o grupo %q tem %d linhas, e a folha tem %d campos (`spellPartnerSlots`)", spell.ID, group.ID, lines, spellPartnerSlots)
			}
		}
	}
	if measured == 0 {
		t.Error("nenhum grupo contado do livro tem linhas: a varredura não mediu nada")
	}
}
