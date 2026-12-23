package session

import (
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// OS GESTOS DA CENA DEIXAM FATOS DE JOGO: o Até Acertar, o Roubo de Mana, a faixa do Estandarte, começar e encerrar
// a cena. Começar com uma cena aberta encerra a aberta antes, e a linha do tempo diz as duas coisas (decisão do
// dono). O gesto que não muda nada — o segundo roubo contra a mesma criatura — não grava nada.
func TestTheSceneGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	marks := func(decide func(*live.SessionRuntimeState) ([]live.SessionFact, error)) func() error {
		return func() error {
			_, err := store.record(ctx, sessionID, events.AttackSettled{SessionID: sessionID}, decide)
			return err
		}
	}
	steps := []func() error{
		marks(func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.MarkUnarmedMiss(s, "a", "b")
		}),
		marks(func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.MarkUnarmedMiss(s, "a", "b")
		}),
		marks(func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.ClearUntilHit(s, "a") }),
		marks(func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.MarkManaStolen(s, "a", "b") }),
		marks(func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.MarkManaStolen(s, "a", "b") }),
		func() error { _, err := store.DismissBanner(ctx, sessionID, 1); return err },
		func() error { _, err := opensTheSceneIn(ctx, store, sessionID, live.SceneExploration); return err },
		func() error { _, err := closesTheSceneIn(ctx, store, sessionID); return err },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID)
	want := "session-genesis, unarmed-miss-marked, unarmed-miss-marked, until-hit-cleared, mana-stolen-marked, " +
		"banner-folded, scene-closed, scene-opened, scene-closed"
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem %s\nwant %s", got, want)
	}
}
