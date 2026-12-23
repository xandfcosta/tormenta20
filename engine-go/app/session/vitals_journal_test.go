package session

import (
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// OS VITAIS E OS DADOS DO SANGRAMENTO DEIXAM UM FATO POR DECISÃO: a correção grava a iniciativa e o PV, e o PV fixado ou somado vira o valor a que a linha
// chegou (`entry-vitals-set`) quando ela é de NPC. Quem tem ficha guarda o PV nela, e a sessão não ganha fato: o
// d20 do sangramento grava o teste, e o d6 só o fim dele.
func TestTheVitalsAndTheBleedingDiceLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	sheet := &turnSheetDouble{}
	gestureTx := journal.NewGestureTx(database)
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "id" }, sheet, &events.Bus{})
	ctx := journal.WithActor(t.Context(), ownerID)

	// O Ogro ganha barra de PV: a correção não inventa poço para a linha que não tem.
	giveTheOgreABar := func() error {
		_, err := store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpMax: live.PtrInt64(30)})
		return err
	}
	steps := []func() error{
		giveTheOgreABar,
		func() error { _, err := store.CorrectEntry(ctx, sessionID, "b", 12, 5); return err },
		func() error { _, err := store.DeltaVitals(ctx, sessionID, "b", live.PtrInt64(-2), nil, 0); return err },
		func() error { _, err := store.CorrectEntry(ctx, sessionID, "a", 17, 9); return err },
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

	kinds := timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis",
		"entry-patched",
		// A correção do Ogro, o delta dele e a iniciativa do Kael.
		"entry-patched", "entry-vitals-set", "entry-vitals-set", "entry-patched",
		"turn-passed", "first-turn-begun", "upkeep-paid", "bleeding-check-opened",
		"bleeding-check-rolled",
		"bleeding-damage-rolled",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}
