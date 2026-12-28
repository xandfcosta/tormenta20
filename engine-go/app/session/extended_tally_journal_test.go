package session

import (
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// OS GESTOS DO TESTE ESTENDIDO DEIXAM FATOS DE JOGO: abrir, marcar, desfazer a marca e encerrar, cada um com o
// próprio nome na linha do tempo, e não o resultado genérico das partes. A regra decide o fato, e a linha do
// tempo refeita dá a sessão gravada.
func TestTheExtendedTestGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	land := landsIn(t)
	opened := land(store.OpenExtendedTest(ctx, sessionID, "Escalar o paredão", 3, true))
	testID := opened.ExtendedTests[0].ID
	land(store.MarkExtendedTest(ctx, sessionID, testID, "a", live.ExtendedSuccess))
	land(store.MarkExtendedTest(ctx, sessionID, testID, "b", live.ExtendedFailure))
	land(store.UndoExtendedMark(ctx, sessionID))
	marked, err := store.State(ctx, sessionID)
	if err != nil {
		t.Fatalf("ler a sessão: %v", err)
	}
	if got := marked.ExtendedTestByID(testID).Marks; len(got) != 1 || got[0].EntryID != "a" {
		t.Fatalf("depois de desfazer, as marcas são %+v; want só o sucesso de a", got)
	}
	land(store.CloseExtendedTest(ctx, sessionID, testID))

	timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID,
		"session-genesis", "extended-test-opened", "extended-test-marked", "extended-test-marked", "extended-mark-undone", "extended-test-closed")
}
