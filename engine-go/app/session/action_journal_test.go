package session

import (
	"strings"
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

	charges := func(charge engine.TurnCharge) func() error {
		return func() error {
			record, err := store.SettleOnTheTables(ctx, 1, &charge, nil)
			if err != nil {
				return err
			}
			return journal.NewGestureTx(database).Do(ctx, "o gesto da ficha", record)
		}
	}

	ogreSpends := func(cost engine.ActionCost) func() error {
		return func() error {
			_, err := store.record(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
				func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return TurnSpending(s, cost) })
			return err
		}
	}

	// A vez é do Ogro (linha b); o Kael (linha a, personagem 1) mira quando a vez volta a ele.
	steps := []func() error{
		ogreSpends(engine.ActionStandard),
		ogreSpends(engine.ActionFree),
		func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		func() error { _, err := store.Aim(ctx, sessionID, 1, "a", "b", ""); return err },
		charges(engine.TurnCharge{Action: engine.ActionFree, GivesMovement: true}),
		charges(engine.TurnCharge{
			Action: engine.ActionStandard, OnceKey: "class.barbaro.furia", OnceRefusal: "a Fúria já saiu nesta rodada",
		}),
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis", "turn-actions-spent",
		"turn-passed", "first-turn-begun",
		"turn-actions-spent", "target-aimed",
		"extra-movement-given",
		"once-per-round-used", "turn-actions-spent",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}
