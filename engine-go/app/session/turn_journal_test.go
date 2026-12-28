package session

import (
	"context"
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

	land := landsIn(t)
	land(store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{Conditions: &[]string{engine.ConditionSickened}}))
	land(store.NextTurn(ctx, sessionID))
	land(store.NextTurn(ctx, sessionID))
	land(store.PreviousTurn(ctx, sessionID))
	land(restartsIn(ctx, store, sessionID))

	timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID,
		"session-genesis", "entry-patched",
		// O Kael entra: primeiro turno dele, a manutenção, que caído ele não paga, e o sangramento.
		"turn-passed", "first-turn-begun", "upkeep-paid", "bleeding-check-opened",
		// O Ogro entra enjoado: uma ação só.
		"turn-passed", "one-action-turn-set",
		// A vez volta ao Kael, que não é enjoado, e o teste de sangramento abre de novo.
		"turn-taken-back", "one-action-turn-set", "bleeding-check-opened",
		"combat-restarted")
}

// restartsIn recomeça o combate sem mapa ao lado.
func restartsIn(ctx context.Context, store *Store, sessionID int64) (*live.SessionRuntimeState, error) {
	return store.RestartCombat(ctx, sessionID, func(*live.SessionRuntimeState) (Beside, error) {
		return func(context.Context) error { return nil }, nil
	})
}
