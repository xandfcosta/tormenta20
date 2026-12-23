package session

import (
	"context"
	"strings"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// turnSheetDouble é a ficha que o giro da vez lê: o Kael (personagem 1) entra sangrando, sustenta uma magia e
// tem os Reflexos de Combate. Os métodos de vitais que o giro não chama ficam na interface embutida, e chamá-los
// é pânico — o teste diria o que ele não esperava.
type turnSheetDouble struct {
	live.SheetVitals
	turnEffectsDouble
}

func (*turnSheetDouble) GainsFirstTurnMovement(context.Context, int64) (bool, error) {
	return true, nil
}

func (*turnSheetDouble) ConditionsOf(context.Context, int64) ([]string, error) {
	return []string{engine.ConditionBleeding}, nil
}

func (*turnSheetDouble) SustainedOf(context.Context, int64) ([]live.SustainedEffect, error) {
	return []live.SustainedEffect{{CatalogID: "velocidade", Label: "Velocidade"}}, nil
}

func (*turnSheetDouble) PoolsOf(_ context.Context, ids []int64) (map[int64]live.VitalPool, error) {
	pools := map[int64]live.VitalPool{}
	for _, id := range ids {
		pools[id] = live.VitalPool{HpMax: 30, HpCurrent: 20, MpMax: 10, MpCurrent: 6}
	}
	return pools, nil
}

func (d *turnSheetDouble) OpenSheets() live.GestureSheets { return d }

func (d *turnSheetDouble) PoolOf(ctx context.Context, id int64) (live.VitalPool, error) {
	pools, err := d.PoolsOf(ctx, []int64{id})
	return pools[id], err
}

func (*turnSheetDouble) SpendMana(_ context.Context, _ int64, amount int) (*int64, *int64, error) {
	return live.PtrInt64(20), live.PtrInt64(6 - int64(amount)), nil
}

// OS GESTOS DA VEZ DEIXAM UM FATO POR DECISÃO (decisão do dono): passar a vez é o `turn-passed`, e cada passo
// que lê a ficha e muda a sessão deixa o seu — o primeiro turno, o enjoado, a manutenção, o sangramento.
func TestTheTurnGesturesLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	sheet := &turnSheetDouble{}
	gestureTx := journal.NewGestureTx(database)
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "id" }, sheet, sheet, &events.Bus{})
	ctx := journal.WithActor(t.Context(), ownerID)
	if _, err := store.UpdateInitiativeEntry(ctx, sessionID, "b",
		live.EntryPatch{Conditions: &[]string{engine.ConditionSickened}}); err != nil {
		t.Fatalf("pôr o Ogro enjoado: %v", err)
	}

	steps := []func() error{
		func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		func() error { _, err := store.PreviousTurn(ctx, sessionID); return err },
		func() error { _, err := store.RestartCombat(ctx, sessionID); return err },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds := timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis", "entry-patched",
		// O Kael entra: primeiro turno dele, a manutenção e o sangramento.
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
