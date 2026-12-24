package session

import (
	"strings"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// OS GESTOS DA VEZ DEIXAM UM FATO POR DECISÃO (decisão do dono): passar a vez é o `turn-passed`, e cada passo
// que lê a ficha e muda a sessão deixa o seu — o primeiro turno, o enjoado, a manutenção, o sangramento.
func TestTheTurnGesturesLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	gestureTx := journal.NewGestureTx(database)
	kaelIsDying(t, gestureTx)
	store := storeOverSheets(NewSnapshots(gestureTx), gestureTx, alwaysID("id"))
	ctx := journal.WithActor(t.Context(), ownerID)
	if _, err := store.UpdateInitiativeEntry(ctx, sessionID, "b",
		live.EntryPatch{Conditions: &[]string{engine.ConditionSickened}}); err != nil {
		t.Fatalf("pôr o Ogro enjoado: %v", err)
	}

	steps := []func() error{
		func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		func() error { _, err := store.PreviousTurn(ctx, sessionID); return err },
		func() error { _, err := restartsIn(ctx, store, sessionID); return err },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds := timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis", "entry-patched",
		// O Kael entra: primeiro turno dele, a manutenção, que caído ele não paga, e o sangramento.
		"turn-passed", "first-turn-begun", "upkeep-paid", "bleeding-check-opened",
		// O Ogro entra enjoado: uma ação só.
		"turn-passed", "one-action-turn-set",
		// A vez volta ao Kael, que não é enjoado, e o teste de sangramento abre de novo.
		"turn-taken-back", "one-action-turn-set", "bleeding-check-opened",
		"combat-restarted",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}
