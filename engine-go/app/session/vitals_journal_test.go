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

func (d *vitalsSheetDouble) OpenSheets() live.GestureSheets { return d }

func (*vitalsSheetDouble) SetVitals(_ context.Context, _ int64, hp, mp *int64) (*int64, *int64, error) {
	return hp, mp, nil
}

func (*vitalsSheetDouble) ShiftVitals(_ context.Context, _ int64, hp, mp *int64, _ int64) (*int64, *int64, error) {
	return live.PtrInt64(20 + live.DerefOr(hp, 0)), mp, nil
}

// OS VITAIS E OS DADOS DO SANGRAMENTO DEIXAM UM FATO POR DECISÃO: a correção grava a iniciativa e o PV, e o PV fixado ou somado vira o valor a que a linha
// chegou (`entry-vitals-set`), seja da linha do NPC, seja do espelho da ficha; o d20 do sangramento grava o teste,
// e o d6 grava o PV pelo caminho de toda pancada e o fim do teste.
func TestTheVitalsAndTheBleedingDiceLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	sheet := &vitalsSheetDouble{}
	gestureTx := journal.NewGestureTx(database)
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "id" }, sheet, sheet, &events.Bus{})
	ctx := journal.WithActor(t.Context(), ownerID)

	// As duas linhas ganham barra de PV: a correção não inventa poço para a linha que não tem.
	hasBar := func(entryID string) func() error {
		return func() error {
			_, err := store.UpdateInitiativeEntry(ctx, sessionID, entryID, live.EntryPatch{HpMax: live.PtrInt64(30)})
			return err
		}
	}
	steps := []func() error{
		hasBar("a"), hasBar("b"),
		func() error { _, err := store.CorrectEntry(ctx, sessionID, "b", 12, 5); return err },
		func() error { _, err := store.DeltaVitals(ctx, sessionID, "b", live.PtrInt64(-2), nil, 0); return err },
		func() error { _, err := store.CorrectEntry(ctx, sessionID, "a", 18, 9); return err },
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
		"entry-patched", "entry-patched",
		// A correção do Ogro, o delta dele, a correção do Kael e o delta pelo elenco.
		"entry-patched", "entry-vitals-set", "entry-vitals-set", "entry-patched", "entry-vitals-set", "entry-vitals-set",
		"turn-passed", "first-turn-begun", "upkeep-paid", "bleeding-check-opened",
		"bleeding-check-rolled",
		"entry-vitals-set", "bleeding-damage-rolled",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}
