package session

import (
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// A ROLAGEM POSTA EM VÁRIAS SESSÕES É TUDO-OU-NADA (ADR 0002): a segunda sessão que recusa tira a rolagem da
// primeira. Gravada uma por vez, a mesa que recebeu mostraria um teste que, para as outras, nunca aconteceu.
func TestARollAcrossSessionsLeavesNothingWhenOneRefuses(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	sheet := &turnSheetDouble{}
	gestureTx := journal.NewGestureTx(database)
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "id" }, sheet, sheet, &events.Bus{})
	ctx := journal.WithActor(t.Context(), ownerID)

	missing := sessionID + 999
	roll := live.SkillTestRoll{Who: "Kael", Skill: "Percepção", Total: 17}
	if err := store.RecordRollAcross(ctx, []int64{sessionID, missing}, roll); err == nil {
		t.Fatalf("a sessão %d não existe, e a rolagem nela devia recusar", missing)
	}

	state, err := store.State(ctx, sessionID)
	if err != nil {
		t.Fatalf("ler a sessão %d: %v", sessionID, err)
	}
	if state.LastSkillTest != nil {
		t.Errorf("a sessão %d ficou com o teste %+v, posto antes da recusa da outra", sessionID, *state.LastSkillTest)
	}
}
