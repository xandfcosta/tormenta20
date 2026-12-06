package api

import (
	"strings"
	"testing"
)

// A ESSÊNCIA DE MANA DEVOLVE PM (p160): 1d4 que a mesa rola. O Usar pergunta esse dado e soma o que foi
// digitado aos PM de quem bebe.
func TestTheManaEssenceAsksTheManaDiceAndRestoresIt(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Exausto", "Guerreiro", 3, 0, 5)
	seedMember(t, f.s, f.campaignID, id)
	item := itemSemeia(t, f, id, "essencia-de-mana", "Essência de mana", "")

	f.charID = id
	if dialog := itemDialogText(t, f, item); !strings.Contains(dialog, "PM rolados (1d4)") {
		t.Errorf("o Usar da essência não pergunta o 1d4 de PM:\n%s", dialog)
	}
	before := poolsOf(t, f.s, id).MpCurrent
	if refusal := use(t, f, id, item, `{"item_roll_mp":3}`); refusal != "" {
		t.Fatalf("usar foi recusado: %q", refusal)
	}
	if after := poolsOf(t, f.s, id).MpCurrent; after != before+3 {
		t.Errorf("os PM ficaram %d, quer %d (os %d de antes + os 3 rolados)", after, before+3, before)
	}
}
