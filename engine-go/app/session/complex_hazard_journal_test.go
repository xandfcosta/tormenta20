package session

import (
	"strings"
	"testing"

	"t20engine/infra/journal"
)

// OS GESTOS DO PERIGO COMPLEXO DEIXAM FATOS DE JOGO: abrir, ajustar o relógio e encerrar, cada um com o próprio
// nome na linha do tempo. A regra decide o fato, e a linha do tempo refeita dá a sessão gravada.
func TestTheComplexHazardGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	opened, err := store.OpenComplexHazard(ctx, sessionID, "sala-esmagadora", "", threes)
	if err != nil {
		t.Fatalf("abrir a sala esmagadora: %v", err)
	}
	clockID := opened.HazardClocks[0].ID
	if _, err := store.AdjustHazardClock(ctx, sessionID, clockID, +1); err != nil {
		t.Fatalf("somar uma rodada ao relógio: %v", err)
	}
	adjusted, err := store.AdjustHazardClock(ctx, sessionID, clockID, -2)
	if err != nil {
		t.Fatalf("tirar duas rodadas do relógio: %v", err)
	}
	if got := adjusted.HazardClockByID(clockID).Adjust; got != -1 {
		t.Fatalf("o relógio ajustado em +1 e −2 ficou com %d; want −1", got)
	}
	if _, err := store.CloseComplexHazard(ctx, sessionID, clockID); err != nil {
		t.Fatalf("encerrar o perigo: %v", err)
	}

	kinds, _ := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database, queries), sessionID, ownerID)
	want := "session-genesis, complex-hazard-opened, hazard-clock-adjusted, hazard-clock-adjusted, complex-hazard-closed"
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem %s\nwant %s", got, want)
	}
}
