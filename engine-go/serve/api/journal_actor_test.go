package api

import (
	"context"
	"strings"
	"testing"

	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// QUEM FAZ O GESTO É QUEM O DIÁRIO GRAVA.
//
// A conta entra no diário pela borda (`withUser`), e não pelo caso de uso: o
// teste do `app/session` põe o autor à mão, então só um pedido de verdade prova
// a ligação. O JOGADOR faz o gesto, e não o mestre, porque o dono da campanha é
// quem um autor inventado por engano mais provavelmente acertaria.
func TestTheJournalRecordsWhoMadeTheGesture(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)

	timeline := journal.SessionTimeline(f.sessionID)
	queries := sqlcgen.New(f.s.pools.Writes)
	// A cena da bancada já grava fatos, chamando o store sem pedido e sem autor:
	// só os fatos DEPOIS do pedido são dele.
	before, err := journal.TimelineOf(context.Background(), queries, timeline)
	if err != nil {
		t.Fatalf("ler a linha do tempo da sessão %d: %v", f.sessionID, err)
	}

	if response := f.posts(t, f.player, f.tableUrl()+"/iniciativa", `{"d20":14}`); !strings.Contains(response, `{"error":""}`) {
		t.Fatalf("a iniciativa não foi aceita, respondeu:\n%s", response)
	}

	after, err := journal.TimelineOf(context.Background(), queries, timeline)
	if err != nil {
		t.Fatalf("ler a linha do tempo da sessão %d: %v", f.sessionID, err)
	}
	if len(after) == len(before) {
		t.Fatal("a iniciativa não deixou fato nenhum no diário")
	}
	for _, fact := range after[len(before):] {
		if fact.ActorID != f.player {
			t.Errorf("o fato %d (%s) foi gravado por %d, e quem rolou a iniciativa foi o jogador %d (o mestre é %d)",
				fact.Position, fact.Kind, fact.ActorID, f.player, f.gm)
		}
	}
}
