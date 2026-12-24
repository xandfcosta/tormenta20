package session

import (
	"slices"
	"testing"

	"t20engine/domain/engine"
	"t20engine/infra/journal"
)

// A CONDIÇÃO DO NPC ALTERNA SOBRE O QUE A LINHA TEM: a segunda não apaga a primeira, e a imunidade só barra o que entra.
func TestTogglingAnEntryConditionKeepsTheOthersAndOnlyRefusesWhatEnters(t *testing.T) {
	store, _, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	ogre := engine.ConditionTarget{Name: "Ogro"}
	undead := engine.ConditionTarget{Name: "Ogro", Immunities: engine.ImmunitiesOfCreature("morto-vivo", nil)}
	steps := []struct {
		condition string
		target    engine.ConditionTarget
		refused   bool
		want      []string
	}{
		{"envenenado", ogre, false, []string{"envenenado"}},
		{"caido", ogre, false, []string{"envenenado", "caido"}},
		{"envenenado", undead, false, []string{"caido"}},
		{"envenenado", undead, true, []string{"caido"}},
	}
	for i, step := range steps {
		_, err := store.ToggleCondition(ctx, sessionID, "b", step.condition, step.target)
		if (err != nil) != step.refused {
			t.Fatalf("passo %d: tocar em %s deu %v; recusa esperada: %v", i+1, step.condition, err, step.refused)
		}
		state, err := store.State(ctx, sessionID)
		if err != nil {
			t.Fatalf("ler a sessão: %v", err)
		}
		if got := state.Initiative[1].Conditions; !slices.Equal(got, step.want) {
			t.Errorf("passo %d: a linha ficou com %v; esperava %v", i+1, got, step.want)
		}
	}
}
