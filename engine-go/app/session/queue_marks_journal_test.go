package session

import (
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// OS GESTOS DA MARCA NA FILA DEIXAM FATOS DE JOGO: marcar a linha e tirar a marca. A regra decide o fato, e a linha
// do tempo refeita dá a sessão gravada. Marcar de novo com a mesma magia decide a mesma marca, e o gesto que não
// mudou nada não grava nada, nem fato.
func TestTheQueueMarkGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	cast := live.EmptyRuntimeState()
	cast.Initiative = []live.InitiativeEntry{
		{ID: "a", Label: "Kael", Initiative: 18, Type: "character", CharacterID: live.PtrInt64(1)},
		{ID: "b", Label: "Ogro", Initiative: 12, Type: "npc"},
	}
	live.StartScene(cast, live.SceneAction)
	cast.Markable = &live.QueueMark{
		Source: "Flecha Ácida", Who: "Kael", At: "inicio",
		Parts: []live.QueueMarkPart{{Dice: "2d4", Kind: "ácido"}}, Counted: true, TurnsLeft: 2,
	}
	storeSessionAsIs(t, queries, sessionID, cast)

	steps := []func() error{
		func() error { _, err := store.MarkEntry(ctx, sessionID, "b"); return err },
		func() error { _, err := store.MarkEntry(ctx, sessionID, "b"); return err },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}
	marked, err := store.State(ctx, sessionID)
	if err != nil {
		t.Fatalf("ler a sessão: %v", err)
	}
	if got := marked.Initiative[1].Marks; len(got) != 1 || got[0].Source != "Flecha Ácida" {
		t.Fatalf("marcado duas vezes com a mesma magia, o Ogro tem %+v; want uma marca só", got)
	}
	if _, err := store.UnmarkEntry(ctx, sessionID, "b", "Flecha Ácida"); err != nil {
		t.Fatalf("tirar a marca: %v", err)
	}

	kinds, _ := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database, queries), sessionID, ownerID)
	want := "session-genesis, entry-marked, entry-unmarked"
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem %s\nwant %s", got, want)
	}
}
