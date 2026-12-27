package catalog_test

import (
	"slices"
	"testing"

	"t20engine/domain/catalog"
)

// AS LISTAS DE CRIAÇÃO são o que a ficha grava: a raça, a origem e o deus pelo id do verbete, e a classe e o tamanho
// pelo nome. A semente confere cada personagem contra elas.
func TestTheCreationListsCarryWhatTheSheetWrites(t *testing.T) {
	for kind, want := range map[string]string{
		"races": "humano", "origins": "acolito", "gods": "khalmyr", "classes": "Bárbaro", "sizes": "Médio",
	} {
		if got := catalog.OptionList(kind); !slices.Contains(got, want) {
			t.Errorf("a lista %q não traz %q: %v", kind, want, got)
		}
	}
	if got := catalog.OptionList("nao-existe"); got != nil {
		t.Errorf("uma lista que não existe trouxe %v", got)
	}
}
