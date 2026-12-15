package session

import (
	"context"
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// vitalsSheetDouble é a ficha do Kael (personagem 1) que recebe o PV fixado e o delta, e devolve o que ficou: o
// PV é o pedido, ou 20 somado ao delta.
type vitalsSheetDouble struct {
	turnSheetDouble
}

func (*vitalsSheetDouble) ApplyAbsolute(_ context.Context, _ int64, hp, mp *int64) (*int64, *int64, error) {
	return hp, mp, nil
}

func (*vitalsSheetDouble) ApplyDelta(_ context.Context, _ int64, hp, mp *int64, _ int64) (*int64, *int64, error) {
	return live.PtrInt64(20 + live.DerefOr(hp, 0)), mp, nil
}

// OS VITAIS E OS DADOS DO SANGRAMENTO DEIXAM UM FATO POR DECISÃO: o PV fixado ou somado vira o valor a que a linha
// chegou (`entry-vitals-set`), seja da linha do NPC, seja do espelho da ficha; o d20 do sangramento grava o teste,
// e o d6 grava o PV pelo caminho de toda pancada e o fim do teste.
func TestTheVitalsAndTheBleedingDiceLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	_, database, queries, sessionID, ownerID := journaledStore(t)
	sheet := &vitalsSheetDouble{}
	gestureTx := journal.NewGestureTx(database, queries)
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "id" }, sheet, sheet, &events.Bus{})
	ctx := journal.WithActor(t.Context(), ownerID)

	steps := []func() error{
		func() error { _, err := store.PatchVitals(ctx, sessionID, "b", live.PtrInt64(5), nil); return err },
		func() error { _, err := store.DeltaVitals(ctx, sessionID, "b", live.PtrInt64(-2), nil, 0); return err },
		func() error { _, err := store.PatchVitals(ctx, sessionID, "a", live.PtrInt64(9), nil); return err },
		func() error {
			_, err := store.DeltaCharacterVitals(ctx, sessionID, 1, live.PtrInt64(-1), nil, 0)
			return err
		},
		// A vez passa ao Kael, que entra sangrando, e o d20 falha: a Constituição dele é 0.
		func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		func() error { _, err := store.RollBleedingD20(ctx, sessionID, 5); return err },
		func() error { _, err := store.RollBleedingD6(ctx, sessionID, 3); return err },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds, _ := timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis",
		"entry-vitals-set", "entry-vitals-set", "entry-vitals-set", "entry-vitals-set",
		"turn-passed", "first-turn-begun", "upkeep-paid", "bleeding-check-opened",
		"bleeding-check-rolled",
		"entry-vitals-set", "bleeding-damage-rolled",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}
