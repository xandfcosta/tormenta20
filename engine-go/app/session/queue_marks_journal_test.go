package session

import (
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
	sceneOpenedIn(cast, live.SceneAction)
	cast.Markable = &live.QueueMark{
		Source: "Flecha Ácida", Who: "Kael", At: "inicio",
		Parts: []live.QueueMarkPart{{Dice: "2d4", Kind: "ácido"}}, Counted: true, TurnsLeft: 2,
	}
	storeSessionAsIs(t, database, queries, sessionID, cast)

	land := landsIn(t)
	land(store.MarkEntry(ctx, sessionID, "b"))
	land(store.MarkEntry(ctx, sessionID, "b"))
	marked, err := store.State(ctx, sessionID)
	if err != nil {
		t.Fatalf("ler a sessão: %v", err)
	}
	if got := marked.Initiative[1].Marks; len(got) != 1 || got[0].Source != "Flecha Ácida" {
		t.Fatalf("marcado duas vezes com a mesma magia, o Ogro tem %+v; want uma marca só", got)
	}
	land(store.UnmarkEntry(ctx, sessionID, "b", "Flecha Ácida"))

	timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID,
		"session-genesis", "entry-marked", "entry-unmarked")
}
