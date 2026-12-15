package session

import (
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// OS GESTOS DA CENA DEIXAM FATOS DE JOGO: o Até Acertar, o Roubo de Mana, a faixa do Estandarte, começar e encerrar
// a cena. Começar com uma cena aberta encerra a aberta antes, e a linha do tempo diz as duas coisas (decisão do
// dono). O gesto que não muda nada — o segundo roubo contra a mesma criatura — não grava nada.
func TestTheSceneGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	steps := []func() error{
		func() error { _, err := store.MarkUnarmedMiss(ctx, sessionID, "a", "b"); return err },
		func() error { _, err := store.MarkUnarmedMiss(ctx, sessionID, "a", "b"); return err },
		func() error { _, err := store.ClearUntilHit(ctx, sessionID, "a"); return err },
		func() error {
			fresh, err := store.MarkManaStolen(ctx, sessionID, "a", "b")
			if err == nil && !fresh {
				t.Error("o primeiro roubo de mana contra o Ogro voltou como repetido")
			}
			return err
		},
		func() error {
			fresh, err := store.MarkManaStolen(ctx, sessionID, "a", "b")
			if err == nil && fresh {
				t.Error("o segundo roubo contra o Ogro voltou como novo, e a segunda vez não rouba nada (p74)")
			}
			return err
		},
		func() error { _, err := store.DismissBanner(ctx, sessionID, 1); return err },
		func() error { _, err := store.StartScene(ctx, sessionID, live.SceneExploration); return err },
		func() error { _, err := store.EndScene(ctx, sessionID); return err },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds, _ := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database, queries), sessionID, ownerID)
	want := "session-genesis, unarmed-miss-marked, unarmed-miss-marked, until-hit-cleared, mana-stolen-marked, " +
		"banner-folded, scene-closed, scene-opened, scene-closed"
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem %s\nwant %s", got, want)
	}
}
