package table

import (
	"slices"
	"testing"

	"t20engine/domain/account"
)

// Os presets que vêm com o app moram longe da lista de módulos, e um id trocado lá sumiria do preset sem erro nenhum.
func TestEveryBuiltinPresetPlacesEachModuleOnce(t *testing.T) {
	var known []string
	for _, module := range gmModules(View{}) {
		known = append(known, module.ID)
	}
	slices.Sort(known)
	for _, preset := range account.BuiltinDeskPresets {
		var placed []string
		for _, ids := range preset.Layout.Docks {
			placed = append(placed, ids...)
		}
		slices.Sort(placed)
		if !slices.Equal(placed, known) {
			t.Errorf("o preset %s dá borda a %v; esperado cada módulo uma vez: %v", preset.Name, placed, known)
		}
		for _, module := range preset.Layout.Modules {
			if !slices.Contains(known, module.ID) {
				t.Errorf("o preset %s põe na mesa %q, que não é módulo", preset.Name, module.ID)
			}
		}
	}
}
