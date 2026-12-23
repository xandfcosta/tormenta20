package session

import (
	"encoding/json"
	"slices"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// A SUBIDA DEIXA TODA SESSÃO PRONTA PARA SER REFEITA: a que não tem linha do tempo ganha a gênese, e a que tem uma
// que não refaz a sessão gravada ganha o retrato do que a mesa viu. Rodar de novo não grava nada.
func TestTheBootLeavesEverySessionRebuildingToWhatTheTableSaw(t *testing.T) {
	cases := []struct {
		name string
		// arrange deixa a sessão gravada como o banco de antes desta versão a teria.
		arrange func(t *testing.T, store *Store, exec func(string, ...any), sessionID int64)
		want    []string
	}{
		{
			name: "a de antes do diário ganha a gênese",
			arrange: func(_ *testing.T, _ *Store, exec func(string, ...any), sessionID int64) {
				exec(`DELETE FROM facts WHERE sessionId = ?`, sessionID)
			},
			want: []string{"session-genesis"},
		},
		{
			name: "a que um gesto sem fato mudou ganha o retrato",
			arrange: func(_ *testing.T, _ *Store, exec func(string, ...any), sessionID int64) {
				exec(`UPDATE sessions SET runtimeState = json_set(runtimeState, '$.round', 9) WHERE id = ?`, sessionID)
			},
			want: []string{"session-genesis", "session-portrait"},
		},
		{
			name: "a que se refaz fica como está",
			arrange: func(t *testing.T, store *Store, _ func(string, ...any), sessionID int64) {
				if _, err := store.AddInitiativeEntry(t.Context(), sessionID, live.InitiativeEntry{Label: "Lobo", Type: "npc"}); err != nil {
					t.Fatalf("o gesto da montagem: %v", err)
				}
			},
			want: []string{"session-genesis", "entry-joined"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store, database, queries, sessionID, _ := journaledStore(t)
			gestureTx := journal.NewGestureTx(database)
			c.arrange(t, store, func(statement string, args ...any) {
				if _, err := database.Writes.Exec(statement, args...); err != nil {
					t.Fatalf("montar a sessão antiga: %v", err)
				}
			}, sessionID)
			stored, err := NewSnapshots(gestureTx).Read(t.Context(), sessionID)
			if err != nil {
				t.Fatalf("ler a sessão gravada: %v", err)
			}

			for range 2 {
				if err := NewBoot(gestureTx).RecordMissingGeneses(t.Context()); err != nil {
					t.Fatalf("subir: %v", err)
				}
			}

			if kinds := kindsOfTheSession(t, queries, sessionID); !slices.Equal(kinds, c.want) {
				t.Errorf("depois de subir duas vezes a linha do tempo tem %v; want %v", kinds, c.want)
			}
			rebuiltIs(t, gestureTx, sessionID, stored)
		})
	}
}

// O RETRATO DA SESSÃO ENTRA A CADA `journal.PortraitEvery` FATOS, e refazer a partir dele dá a mesma mesa.
func TestTheSessionGetsItsPortraitAndRebuildsFromIt(t *testing.T) {
	store, database, queries, sessionID, _ := journaledStore(t)
	var last *live.SessionRuntimeState
	for range journal.PortraitEvery {
		var err error
		if last, err = store.NextTurn(t.Context(), sessionID); err != nil {
			t.Fatalf("passar a vez: %v", err)
		}
	}

	if !slices.Contains(kindsOfTheSession(t, queries, sessionID), "session-portrait") {
		t.Fatalf("depois de %d gestos a linha do tempo não tem retrato", journal.PortraitEvery)
	}
	rebuiltIs(t, journal.NewGestureTx(database), sessionID, last)
}

func kindsOfTheSession(t *testing.T, queries *sqlcgen.Queries, sessionID int64) []string {
	t.Helper()
	recorded, err := journal.TimelineOf(t.Context(), queries, journal.SessionTimeline(sessionID))
	if err != nil {
		t.Fatalf("ler a linha do tempo: %v", err)
	}
	kinds := make([]string, len(recorded))
	for i, fact := range recorded {
		kinds[i] = fact.Kind
	}
	return kinds
}

// rebuiltIs confere que a sessão refeita, sobre a qual o comando decide, é a mesa `want`.
func rebuiltIs(t *testing.T, gestureTx journal.GestureTx, sessionID int64, want *live.SessionRuntimeState) {
	t.Helper()
	rebuilt, err := NewSnapshots(gestureTx).Load(t.Context(), sessionID)
	if err != nil {
		t.Fatalf("refazer a sessão: %v", err)
	}
	got, _ := json.Marshal(rebuilt.Live)
	expected, _ := json.Marshal(want)
	if string(got) != string(expected) {
		t.Errorf("a sessão refeita não é a que a mesa viu\nrefeita: %s\nvista:   %s", got, expected)
	}
}
