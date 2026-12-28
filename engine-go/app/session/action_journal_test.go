package session

import (
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// OS GESTOS DA AÇÃO DEIXAM UM FATO POR DECISÃO: o que sobrou do turno, a marca de uma vez por rodada, em quem a
// vez mirou, o movimento a mais. O gasto que não tira nada (a ação livre) não grava nada.
func TestTheActionGesturesLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	land := landsIn(t)
	ogreSpends := func(cost engine.ActionCost) {
		t.Helper()
		land(store.record(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
			func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return TurnSpending(s, cost) }))
	}
	kaelSpends := func(charge engine.TurnCharge) {
		t.Helper()
		record, err := store.SettleOnTheTables(ctx, kaelID, &charge, nil)
		if err == nil {
			err = journal.NewGestureTx(database).Do(ctx, "o gesto da ficha", record)
		}
		if err != nil {
			t.Fatalf("o Kael gastar %+v: %v", charge, err)
		}
	}

	// A vez é do Ogro (linha b); o Kael (linha a, personagem 1) mira quando a vez volta a ele.
	ogreSpends(engine.ActionStandard)
	ogreSpends(engine.ActionFree)
	land(store.NextTurn(ctx, sessionID))
	land(store.Aim(ctx, sessionID, 1, "a", "b", ""))
	kaelSpends(engine.TurnCharge{Action: engine.ActionFree, GivesMovement: true})
	kaelSpends(engine.TurnCharge{
		Action: engine.ActionStandard, OnceKey: "class.barbaro.furia", OnceRefusal: "a Fúria já saiu nesta rodada",
	})

	timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID,
		"session-genesis", "turn-actions-spent",
		"turn-passed", "first-turn-begun",
		"turn-actions-spent", "target-aimed",
		"extra-movement-given",
		"once-per-round-used", "turn-actions-spent")
}
