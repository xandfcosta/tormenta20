package session

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// journaledStore monta o store da sessão sobre um banco de verdade, com a
// sessão já gravada ANTES do diário, e a gênese que o boot deu a ela.
func journaledStore(t *testing.T) (*Store, db.Pools, *sqlcgen.Queries, int64, int64) {
	t.Helper()
	database, queries, sessionID := benchWithASession(t)
	var ownerID int64
	if err := database.Writes.QueryRow(`SELECT id FROM users LIMIT 1`).Scan(&ownerID); err != nil {
		t.Fatalf("ler o dono da mesa: %v", err)
	}
	before := live.EmptyRuntimeState()
	before.Initiative = []live.InitiativeEntry{
		{ID: "a", Label: "Kael", Initiative: 18, Type: "character", CharacterID: live.PtrInt64(1)},
		{ID: "b", Label: "Ogro", Initiative: 12, Type: "npc"},
	}
	sceneOpenedIn(before, live.SceneAction)
	before.Round, before.TurnIndex = 2, 1
	storeSessionAsIs(t, database, queries, sessionID, before)
	gestureTx := journal.NewGestureTx(database)
	kaelInTheCast(t, gestureTx, queries, ownerID, sessionID)
	snapshots := NewSnapshots(gestureTx)
	drawn := 0
	newID := func() string { drawn++; return "sorteado-" + string(rune('0'+drawn)) }
	return storeOverSheets(snapshots, gestureTx, newID), database, queries, sessionID, ownerID
}

// OS GESTOS DA FILA DEIXAM UMA LINHA DO TEMPO QUE REFAZ A SESSÃO GRAVADA.
func TestTheQueueGesturesLeaveATimelineThatReplaysToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	hp := int64(3)
	land := landsIn(t)
	land(store.JoinQueue(ctx, sessionID, live.InitiativeEntry{Label: "Ogro", Initiative: 15, Type: "npc"}))
	land(store.UpsertInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Kael", Initiative: 9, Type: "character", CharacterID: live.PtrInt64(1)}))
	land(store.UpsertInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Lin", Initiative: 11, Type: "character", CharacterID: live.PtrInt64(2)}))
	land(store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpCurrent: &hp}))
	land(store.record(ctx, sessionID, events.CombatantLeft{SessionID: sessionID, EntryID: "a"},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.LeaveQueue(s, "a") }))

	timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID,
		"session-genesis", "entry-joined", "entry-patched", "entry-joined", "entry-patched", "entry-left")
}

// O GESTO QUE NÃO MUDA NADA NÃO GRAVA NADA: nem fato, nem a sessão. Gravar a sessão sem fato quebraria a regra que o
// guarda do commit cobra, e o guarda só a vê quando uma rota faz esse gesto numa sessão que já tem diário. Vale para o
// gesto que não decide fato, e para o que decide um que dá a mesma sessão: o remendo com os PV que a linha já tem.
func TestAGestureThatChangesNothingWritesNothing(t *testing.T) {
	for _, c := range []struct {
		name    string
		gesture func(ctx context.Context, store *Store, sessionID int64) (*live.SessionRuntimeState, error)
	}{
		{"sem fato decidido", func(ctx context.Context, store *Store, sessionID int64) (*live.SessionRuntimeState, error) {
			return store.record(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
				func(*live.SessionRuntimeState) ([]live.SessionFact, error) { return nil, nil })
		}},
		{"com um fato que dá a mesma sessão", func(ctx context.Context, store *Store, sessionID int64) (*live.SessionRuntimeState, error) {
			return store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpCurrent: live.PtrInt64(7)})
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			store, database, queries, sessionID, ownerID := journaledStore(t)
			ctx := journal.WithActor(t.Context(), ownerID)
			land := landsIn(t)
			land(store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpCurrent: live.PtrInt64(7)}))
			if _, err := database.Writes.Exec(`UPDATE sessions SET updatedAt = 'marca' WHERE id = ?`, sessionID); err != nil {
				t.Fatalf("marcar a sessão: %v", err)
			}
			before := kindsOfTheSession(t, queries, sessionID)

			land(c.gesture(ctx, store, sessionID))

			if after := kindsOfTheSession(t, queries, sessionID); !slices.Equal(after, before) {
				t.Errorf("o gesto sem mudança levou o diário de %v para %v", before, after)
			}
			var updatedAt string
			if err := database.Writes.QueryRow(`SELECT updatedAt FROM sessions WHERE id = ?`, sessionID).Scan(&updatedAt); err != nil {
				t.Fatalf("ler a sessão: %v", err)
			}
			if updatedAt != "marca" {
				t.Errorf("o gesto sem mudança regravou a sessão (updatedAt %q)", updatedAt)
			}
		})
	}
}

// landsIn cobra que cada gesto pouse, e devolve a sessão que ele deixou; quem falha sai com a linha do gesto.
//
//	land := landsIn(t)
//	land(store.NextTurn(ctx, sessionID))
func landsIn(t *testing.T) func(*live.SessionRuntimeState, error) *live.SessionRuntimeState {
	return func(after *live.SessionRuntimeState, err error) *live.SessionRuntimeState {
		t.Helper()
		if err != nil {
			t.Fatalf("o gesto foi recusado: %v", err)
		}
		return after
	}
}

// sceneOpenedIn começa a cena no estado de montagem como o gesto: decide os fatos e aplica.
func sceneOpenedIn(st *live.SessionRuntimeState, kind live.SceneKind) {
	if err := live.AppliedTo(st)(live.StartScene(st, kind)); err != nil {
		panic(fmt.Sprintf("começar a cena %q: %v", kind, err))
	}
}

// timelineReplaysToTheStoredSession lê a linha do tempo, confere a numeração e quem fez cada gesto, refaz a
// sessão e a compara com a gravada. Os kinds têm de ser `wantKinds`, com a gênese.
func timelineReplaysToTheStoredSession(t *testing.T, gestureTx journal.GestureTx, sessionID, ownerID int64, wantKinds ...string) {
	t.Helper()
	ctx := t.Context()
	recorded, err := journal.TimelineOf(ctx, gestureTx.Queries(ctx), journal.SessionTimeline(sessionID))
	if err != nil {
		t.Fatalf("ler a linha do tempo: %v", err)
	}
	var kinds []string
	var facts []live.SessionFact
	for i, row := range recorded {
		kinds = append(kinds, row.Kind)
		if row.Position != int64(i+1) {
			t.Errorf("o fato %s está na posição %d, e a linha do tempo numera a partir de 1 sem buraco (esperava %d)",
				row.Kind, row.Position, i+1)
		}
		// A gênese é do boot, que não tem conta; todo fato depois dela é de quem fez o gesto.
		wantActor := ownerID
		if row.Kind == (live.SessionGenesis{}).FactKind() {
			wantActor = 0
		}
		if row.ActorID != wantActor {
			t.Errorf("o fato %d (%s) foi gravado por %d, e quem fez o gesto foi %d", row.Position, row.Kind, row.ActorID, wantActor)
		}
		fact, err := live.DecodeSessionFact(row.Kind, row.Payload)
		if err != nil {
			t.Fatalf("ler o fato %d: %v", row.Position, err)
		}
		facts = append(facts, fact)
	}
	replayed, err := live.ReplaySession(facts)
	if err != nil {
		t.Fatalf("refazer a linha do tempo: %v", err)
	}
	stored, err := NewSnapshots(gestureTx).Read(ctx, sessionID)
	if err != nil {
		t.Fatalf("ler a sessão gravada: %v", err)
	}
	want, _ := json.Marshal(stored)
	got, _ := json.Marshal(replayed)
	if string(got) != string(want) {
		t.Errorf("a linha do tempo refeita não dá a sessão gravada\nrefeita: %s\ngravada: %s", got, want)
	}
	if !slices.Equal(kinds, wantKinds) {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", strings.Join(kinds, ", "), strings.Join(wantKinds, ", "))
	}
}

// O FATO E A PROJEÇÃO ENTRAM JUNTOS OU NÃO ENTRAM.
//
// Cada lado é recusado por um gatilho do próprio banco, como a ALE-376 recusou
// a fila: a recusa acontece DENTRO do commit, que é onde a atomicidade se
// prova. Recusar antes, no Go, não provaria nada sobre a transação.
func TestTheFactAndTheProjectionAreWrittenTogetherOrNotAtAll(t *testing.T) {
	cases := []struct {
		name, refusal string
	}{
		{"a projeção recusada não deixa fato", `CREATE TRIGGER refuse BEFORE UPDATE OF runtimeState ON sessions BEGIN SELECT RAISE(ABORT, 'recusado'); END`},
		{"o fato recusado não muda a projeção", `CREATE TRIGGER refuse BEFORE INSERT ON facts BEGIN SELECT RAISE(ABORT, 'recusado'); END`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store, database, queries, sessionID, ownerID := journaledStore(t)
			ctx := journal.WithActor(context.Background(), ownerID)
			before, err := NewSnapshots(journal.NewGestureTx(database)).Read(ctx, sessionID)
			if err != nil {
				t.Fatalf("ler a sessão: %v", err)
			}
			if _, err := database.Writes.Exec(c.refusal); err != nil {
				t.Fatalf("armar a recusa: %v", err)
			}

			_, err = store.JoinQueue(ctx, sessionID, live.InitiativeEntry{Label: "Ogro", Initiative: 15, Type: "npc"})

			if err == nil {
				t.Fatal("o gesto passou com um dos dois lados recusado pelo banco")
			}
			recorded, err := journal.TimelineOf(ctx, queries, journal.SessionTimeline(sessionID))
			if err != nil {
				t.Fatalf("ler a linha do tempo: %v", err)
			}
			// A montagem deixa a gênese, e mais nada pode ter entrado.
			if len(recorded) != 1 {
				t.Errorf("o diário tem %d fatos, e o gesto que não aconteceu só podia deixar a gênese", len(recorded))
			}
			after, err := NewSnapshots(journal.NewGestureTx(database)).Read(ctx, sessionID)
			if err != nil {
				t.Fatalf("ler a sessão: %v", err)
			}
			if len(after.Initiative) != len(before.Initiative) {
				t.Errorf("a fila foi de %d para %d linhas num gesto que não aconteceu", len(before.Initiative), len(after.Initiative))
			}
		})
	}
}

// opensTheSceneIn e closesTheSceneIn mudam só a sessão, sem o que a cena faz com as fichas do grupo: é o cenário do teste, e
// não o gesto do mestre, que é do `rest.Party`.
func opensTheSceneIn(ctx context.Context, store *Store, sessionID int64, kind live.SceneKind) (*live.SessionRuntimeState, error) {
	return store.DecideWith(ctx, sessionID, events.SceneStarted{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, Beside, error) {
			facts, err := live.StartScene(s, kind)
			return facts, nil, err
		})
}

func closesTheSceneIn(ctx context.Context, store *Store, sessionID int64) (*live.SessionRuntimeState, error) {
	return store.DecideWith(ctx, sessionID, events.SceneEnded{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, Beside, error) {
			facts, err := live.EndScene(s)
			return facts, nil, err
		})
}
