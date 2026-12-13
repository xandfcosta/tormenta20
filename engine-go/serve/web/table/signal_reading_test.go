package table

import (
	"encoding/json"
	"testing"

	"t20engine/serve/web/ui"
)

// signalText lê um sinal de texto como o navegador o recebe.
func signalText(t *testing.T, patch ui.SignalPatch, name string) string {
	t.Helper()
	var text string
	if err := json.Unmarshal(patch[name], &text); err != nil {
		t.Fatalf("o sinal %s não é texto: %s (%v)", name, patch[name], err)
	}
	return text
}

// signalList lê um sinal de lista de texto como o navegador o recebe.
func signalList(t *testing.T, patch ui.SignalPatch, name string) []string {
	t.Helper()
	var list []string
	if err := json.Unmarshal(patch[name], &list); err != nil {
		t.Fatalf("o sinal %s não é lista de texto: %s (%v)", name, patch[name], err)
	}
	return list
}
