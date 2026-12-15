package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// journaledStore monta o store da sessão sobre um banco de verdade, com a
// sessão já gravada ANTES do diário: é dela que a gênese preguiçosa parte.
func journaledStore(t *testing.T) (*Store, *sql.DB, *sqlcgen.Queries, int64, int64) {
	t.Helper()
	database, queries, sessionID := benchWithASession(t)
	var ownerID int64
	if err := database.QueryRow(`SELECT id FROM users LIMIT 1`).Scan(&ownerID); err != nil {
		t.Fatalf("ler o dono da mesa: %v", err)
	}
	before := live.EmptyRuntimeState()
	before.Initiative = []live.InitiativeEntry{
		{ID: "a", Label: "Kael", Initiative: 18, Type: "character", CharacterID: live.PtrInt64(1)},
		{ID: "b", Label: "Ogro", Initiative: 12, Type: "npc"},
	}
	sceneOpenedIn(before, live.SceneAction)
	before.Round, before.TurnIndex = 2, 1
	storeSessionAsIs(t, queries, sessionID, before)
	gestureTx := journal.NewGestureTx(database, queries)
	snapshots := NewSnapshots(gestureTx)
	drawn := 0
	newID := func() string { drawn++; return "sorteado-" + string(rune('0'+drawn)) }
	return NewStore(snapshots, gestureTx, newID, nil, nil, &events.Bus{}), database, queries, sessionID, ownerID
}

// OS GESTOS DA FILA DEIXAM UMA LINHA DO TEMPO QUE REFAZ A SESSÃO GRAVADA.
func TestTheQueueGesturesLeaveATimelineThatReplaysToTheStoredSession(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	hp := int64(3)
	steps := []func() error{
		func() error {
			_, err := store.AddInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Ogro", Initiative: 15, Type: "npc"})
			return err
		},
		func() error {
			_, err := store.UpsertInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Kael", Initiative: 9, Type: "character", CharacterID: live.PtrInt64(1)})
			return err
		},
		func() error {
			_, err := store.UpsertInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Lin", Initiative: 11, Type: "character", CharacterID: live.PtrInt64(2)})
			return err
		},
		func() error {
			_, err := store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpCurrent: &hp})
			return err
		},
		func() error {
			_, err := store.RemoveInitiativeEntry(ctx, sessionID, "a")
			return err
		},
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds, _ := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database, queries), sessionID, ownerID)
	wantKinds := "session-genesis, entry-joined, entry-patched, entry-joined, entry-patched, entry-left"
	if got := strings.Join(kinds, ", "); got != wantKinds {
		t.Fatalf("a linha do tempo tem %s, e os cinco gestos sobre uma sessão de antes do diário deixam %s", got, wantKinds)
	}
}

// OS GESTOS DE REGRA DEIXAM O RESULTADO DELES, e a linha do tempo refaz a sessão sem chamar a regra de novo.
func TestTheRuleGesturesLeaveTheirResultsAndReplayToTheStoredSession(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(context.Background(), ownerID)
	steps := map[string]func() error{
		"next-turn":      func() error { _, err := store.NextTurn(ctx, sessionID); return err },
		"previous-turn":  func() error { _, err := store.PreviousTurn(ctx, sessionID); return err },
		"restart-combat": func() error { _, err := store.RestartCombat(ctx, sessionID); return err },
	}
	order := []string{"next-turn", "previous-turn", "restart-combat"}
	for _, gesture := range order {
		if err := steps[gesture](); err != nil {
			t.Fatalf("%s: %v", gesture, err)
		}
	}
	_, gestures := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database, queries), sessionID, ownerID)
	if got, want := strings.Join(gestures, ", "), strings.Join(order, ", "); got != want {
		t.Errorf("o diário nomeia os gestos %s, e eles foram %s", got, want)
	}
}

// O GESTO QUE NÃO MUDA NADA NÃO GRAVA NADA: nem fato, nem a sessão. Gravar a sessão sem fato quebraria a regra
// que o guarda do commit cobra, e o guarda só a vê quando uma rota faz esse gesto numa sessão que já tem diário.
func TestAGestureThatChangesNothingWritesNothing(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(context.Background(), ownerID)
	if _, err := store.EndScene(ctx, sessionID); err != nil {
		t.Fatalf("o primeiro gesto, que abre o diário: %v", err)
	}
	if _, err := database.Exec(`UPDATE sessions SET updatedAt = 'marca' WHERE id = ?`, sessionID); err != nil {
		t.Fatalf("marcar a sessão: %v", err)
	}
	before, _ := journal.TimelineOf(ctx, queries, journal.SessionTimeline(sessionID))

	if _, err := store.apply(ctx, sessionID, "nada", events.SessionChanged{SessionID: sessionID},
		func(*live.SessionRuntimeState) error { return nil }); err != nil {
		t.Fatalf("o gesto sem mudança: %v", err)
	}

	after, _ := journal.TimelineOf(ctx, queries, journal.SessionTimeline(sessionID))
	if len(after) != len(before) {
		t.Errorf("o gesto sem mudança deixou %d fatos no diário", len(after)-len(before))
	}
	var updatedAt string
	if err := database.QueryRow(`SELECT updatedAt FROM sessions WHERE id = ?`, sessionID).Scan(&updatedAt); err != nil {
		t.Fatalf("ler a sessão: %v", err)
	}
	if updatedAt != "marca" {
		t.Errorf("o gesto sem mudança regravou a sessão (updatedAt %q)", updatedAt)
	}
}

// O FATO DECIDIDO QUE NÃO MUDA NADA TAMBÉM NÃO GRAVA NADA: o remendo com os PV que a linha já tem decide um fato,
// e aplicá-lo dá a mesma sessão.
func TestADecidedFactThatChangesNothingWritesNothing(t *testing.T) {
	store, database, queries, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(context.Background(), ownerID)
	hp := int64(7)
	if _, err := store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpCurrent: &hp}); err != nil {
		t.Fatalf("o primeiro remendo, que abre o diário: %v", err)
	}
	if _, err := database.Exec(`UPDATE sessions SET updatedAt = 'marca' WHERE id = ?`, sessionID); err != nil {
		t.Fatalf("marcar a sessão: %v", err)
	}
	before, _ := journal.TimelineOf(ctx, queries, journal.SessionTimeline(sessionID))

	if _, err := store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpCurrent: &hp}); err != nil {
		t.Fatalf("o remendo igual: %v", err)
	}

	after, _ := journal.TimelineOf(ctx, queries, journal.SessionTimeline(sessionID))
	if len(after) != len(before) {
		t.Errorf("o remendo igual deixou %d fatos no diário", len(after)-len(before))
	}
	var updatedAt string
	if err := database.QueryRow(`SELECT updatedAt FROM sessions WHERE id = ?`, sessionID).Scan(&updatedAt); err != nil {
		t.Fatalf("ler a sessão: %v", err)
	}
	if updatedAt != "marca" {
		t.Errorf("o remendo igual regravou a sessão (updatedAt %q)", updatedAt)
	}
}

// sceneOpenedIn começa a cena no estado de montagem como o gesto: decide os fatos e aplica.
func sceneOpenedIn(st *live.SessionRuntimeState, kind live.SceneKind) {
	facts, err := live.StartScene(st, kind)
	if err != nil {
		panic(fmt.Sprintf("começar a cena %q: %v", kind, err))
	}
	for _, fact := range facts {
		if err := live.ApplySessionFact(st, fact); err != nil {
			panic(fmt.Sprintf("começar a cena %q: %v", kind, err))
		}
	}
}

// timelineReplaysToTheStoredSession lê a linha do tempo, confere a numeração e quem fez cada gesto, refaz a
// sessão e a compara com a gravada. Devolve os kinds, com a gênese, e o nome dos gestos de resultado.
func timelineReplaysToTheStoredSession(t *testing.T, gestureTx journal.GestureTx, sessionID, ownerID int64) (kinds, gestures []string) {
	t.Helper()
	ctx := t.Context()
	recorded, err := journal.TimelineOf(ctx, gestureTx.Queries(ctx), journal.SessionTimeline(sessionID))
	if err != nil {
		t.Fatalf("ler a linha do tempo: %v", err)
	}
	var facts []live.SessionFact
	for i, row := range recorded {
		kinds = append(kinds, row.Kind)
		if row.Position != int64(i+1) {
			t.Errorf("o fato %s está na posição %d, e a linha do tempo numera a partir de 1 sem buraco (esperava %d)",
				row.Kind, row.Position, i+1)
		}
		if row.ActorID != ownerID {
			t.Errorf("o fato %d (%s) foi gravado por %d, e quem fez o gesto foi %d", row.Position, row.Kind, row.ActorID, ownerID)
		}
		fact, err := live.DecodeSessionFact(row.Kind, row.Payload)
		if err != nil {
			t.Fatalf("ler o fato %d: %v", row.Position, err)
		}
		if result, ok := fact.(live.GestureResult); ok {
			gestures = append(gestures, result.Gesture)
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
	return kinds, gestures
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
			before, err := NewSnapshots(journal.NewGestureTx(database, queries)).Read(ctx, sessionID)
			if err != nil {
				t.Fatalf("ler a sessão: %v", err)
			}
			if _, err := database.Exec(c.refusal); err != nil {
				t.Fatalf("armar a recusa: %v", err)
			}

			_, err = store.AddInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Ogro", Initiative: 15, Type: "npc"})

			if err == nil {
				t.Fatal("o gesto passou com um dos dois lados recusado pelo banco")
			}
			recorded, err := journal.TimelineOf(ctx, queries, journal.SessionTimeline(sessionID))
			if err != nil {
				t.Fatalf("ler a linha do tempo: %v", err)
			}
			if len(recorded) != 0 {
				t.Errorf("ficaram %d fatos no diário de um gesto que não aconteceu", len(recorded))
			}
			after, err := NewSnapshots(journal.NewGestureTx(database, queries)).Read(ctx, sessionID)
			if err != nil {
				t.Fatalf("ler a sessão: %v", err)
			}
			if len(after.Initiative) != len(before.Initiative) {
				t.Errorf("a fila foi de %d para %d linhas num gesto que não aconteceu", len(before.Initiative), len(after.Initiative))
			}
		})
	}
}
