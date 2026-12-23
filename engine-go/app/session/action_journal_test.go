package session

import (
	"strings"
	"testing"

	"t20engine/domain/engine"
	"t20engine/infra/journal"
)

// OS GESTOS DA AÇÃO DEIXAM UM FATO POR DECISÃO: o que sobrou do turno, a marca de uma vez por rodada, em quem a
// vez mirou, o movimento a mais. O gasto que não tira nada (a ação livre) não grava nada.
func TestTheActionGesturesLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	// A vez é do Ogro (linha b); o Kael (linha a, personagem 1) mira quando a vez volta a ele.
	steps := []func() error{
		func() error { _, err := store.SpendAction(ctx, sessionID, engine.ActionStandard); return err },
		func() error { _, err := store.SpendAction(ctx, sessionID, engine.ActionFree); return err },
		func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		func() error { _, err := store.Aim(ctx, sessionID, 1, "a", "b", ""); return err },
		func() error { return store.giveCharacterMovement(ctx, 1) },
		func() error {
			return store.spendCharacterActionOnce(ctx, 1, engine.ActionStandard, "class.barbaro.furia", "a Fúria já saiu nesta rodada")
		},
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis", "turn-actions-spent",
		"turn-passed", "first-turn-begun",
		"turn-actions-spent", "target-aimed",
		"extra-movement-given",
		"once-per-round-used", "turn-actions-spent",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}
