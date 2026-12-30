package table

import (
	"testing"

	"t20engine/domain/account"
)

// O preset que vem com o app passa pela mesma regra do que a pessoa guarda.
func TestTheBuiltinPresetsPassTheRuleOfTheSavedOnes(t *testing.T) {
	for _, preset := range builtinPresets() {
		if _, err := account.CheckDeskPreset(preset.Name, preset.Layout, nil); err != nil {
			t.Errorf("o preset %s: %v", preset.Name, err)
		}
	}
}
