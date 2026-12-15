package session

import (
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// OS GESTOS DO TESTE ESTENDIDO DEIXAM FATOS DE JOGO: abrir, marcar, desfazer a marca e encerrar, cada um com o
// próprio nome na linha do tempo, e não o resultado genérico das partes. A regra decide o fato, e a linha do
// tempo refeita dá a sessão gravada.
func TestTheExtendedTestGesturesLeaveGameFactsThatReplayToTheStoredSession(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	opened, err := store.OpenExtendedTest(ctx, sessionID, "Escalar o paredão", 3, true)
	if err != nil {
		t.Fatalf("abrir o teste estendido: %v", err)
	}
	testID := opened.ExtendedTests[0].ID
	steps := []func() error{
		func() error {
			_, err := store.MarkExtendedTest(ctx, sessionID, testID, "a", live.ExtendedSuccess)
			return err
		},
		func() error {
			_, err := store.MarkExtendedTest(ctx, sessionID, testID, "b", live.ExtendedFailure)
			return err
		},
		func() error { _, err := store.UndoExtendedMark(ctx, sessionID); return err },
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
	if got := marked.ExtendedTestByID(testID).Marks; len(got) != 1 || got[0].EntryID != "a" {
		t.Fatalf("depois de desfazer, as marcas são %+v; want só o sucesso de a", got)
	}
	if _, err := store.CloseExtendedTest(ctx, sessionID, testID); err != nil {
		t.Fatalf("encerrar o teste: %v", err)
	}

	kinds, _ := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database, queries), sessionID, ownerID)
	want := "session-genesis, extended-test-opened, extended-test-marked, extended-test-marked, extended-mark-undone, extended-test-closed"
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem %s\nwant %s", got, want)
	}
}
