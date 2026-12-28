package session

import (
	"testing"

	"t20engine/infra/journal"
)

// OS GESTOS DO PERIGO COMPLEXO DEIXAM FATOS DE JOGO: abrir, ajustar o relógio e encerrar, cada um com o próprio
// nome na linha do tempo. A regra decide o fato, e a linha do tempo refeita dá a sessão gravada.
func TestTheComplexHazardGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	land := landsIn(t)
	opened := land(store.OpenComplexHazard(ctx, sessionID, "sala-esmagadora", "", threes))
	clockID := opened.HazardClocks[0].ID
	land(store.AdjustHazardClock(ctx, sessionID, clockID, +1))
	adjusted := land(store.AdjustHazardClock(ctx, sessionID, clockID, -2))
	if got := adjusted.HazardClockByID(clockID).Adjust; got != -1 {
		t.Fatalf("o relógio ajustado em +1 e −2 ficou com %d; want −1", got)
	}
	land(store.CloseComplexHazard(ctx, sessionID, clockID))

	timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID,
		"session-genesis", "complex-hazard-opened", "hazard-clock-adjusted", "hazard-clock-adjusted", "complex-hazard-closed")
}
