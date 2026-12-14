package api

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"t20engine/app/boards"
	"t20engine/domain/board"
	"t20engine/domain/live"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// replayedTab refaz uma aba pela linha do tempo dela, e diz se ela continua aberta.
func replayedTab(t *testing.T, f sceneFixture, boardID string) (*board.BoardState, bool) {
	t.Helper()
	recorded, err := journal.TimelineOf(context.Background(), f.s.queries, journal.BoardTimeline(f.sessionID, boardID))
	if err != nil {
		t.Fatalf("ler a linha do tempo da aba %s: %v", boardID, err)
	}
	facts := make([]board.BoardFact, 0, len(recorded))
	for _, row := range recorded {
		fact, err := board.DecodeBoardFact(row.Kind, row.Payload)
		if err != nil {
			t.Fatalf("ler o fato %d da aba %s: %v", row.Position, boardID, err)
		}
		facts = append(facts, fact)
	}
	replayed, open, err := board.ReplayBoard(facts)
	if err != nil {
		t.Fatalf("refazer a aba %s: %v", boardID, err)
	}
	return replayed, open
}

// A LINHA DO TEMPO DE CADA ABA REFAZ O TABULEIRO GRAVADO, e as da sessão e das abas se juntam numa linha só pela
// ordem do `id` do fato, que é a ordem dos gestos: o diário guarda o que aconteceu na sessão inteira, e não uma
// pilha de histórias soltas.
//
// O mover é o caso que prova a junção: ele anda a peça e gasta a ação na fila no MESMO commit, e os dois fatos
// saem colados, o da aba antes do da sessão, como o gesto os grava.
func TestTheSessionAndItsTabsShareOneTimelineInGestureOrder(t *testing.T) {
	f := newSceneFixture(t)
	tokenID := f.onBoard(t)
	f.turnPlayer(t)
	base := f.tableUrl() + "/tabuleiro/" + tokenID
	if rec := f.requests(t, f.player, "POST", base+"/parada", `{"from":{"X":2,"Y":0}}`); rec.Code != http.StatusOK {
		t.Fatalf("a parada deu %d", rec.Code)
	}
	// O jogador propõe e o MESTRE põe a peça no lugar: o movimento do jogador é rascunho até a palavra dele.
	if rec := f.requests(t, f.gm, "POST", base+"/confirmar", ""); rec.Code != http.StatusOK {
		t.Fatalf("confirmar deu %d", rec.Code)
	}
	moved := boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab))
	if p := board.FindToken(moved, tokenID); p == nil || p.X != 2 {
		t.Fatalf("o controle falhou: a peça não andou (%+v)", p)
	}

	replayed, open := replayedTab(t, f, moved.ID)
	if !open {
		t.Error("a aba aberta voltou fechada da linha do tempo")
	}
	got, _ := json.Marshal(replayed)
	want, _ := json.Marshal(moved)
	if string(got) != string(want) || replayed.Seq != moved.Seq {
		t.Errorf("a linha do tempo da aba não dá o tabuleiro gravado\nrefeita: %s (aba %d)\ngravada: %s (aba %d)",
			got, replayed.Seq, want, moved.Seq)
	}

	rows, err := f.s.db.Query(`SELECT kind, payload FROM facts WHERE sessionId = ? ORDER BY id`, f.sessionID)
	if err != nil {
		t.Fatalf("ler a linha única da sessão: %v", err)
	}
	defer rows.Close()
	var gestures []string
	for rows.Next() {
		var kind, payload string
		if err := rows.Scan(&kind, &payload); err != nil {
			t.Fatal(err)
		}
		var result struct {
			Gesture string `json:"gesture"`
		}
		if err := json.Unmarshal([]byte(payload), &result); err != nil {
			t.Fatalf("o fato %s gravou um payload ilegível: %v\n%s", kind, err, payload)
		}
		gestures = append(gestures, kind+":"+result.Gesture)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	order := []string{"board-result:add-token", "gesture-result:start-scene", "gesture-result:next-turn",
		"board-result:propose-next-stop", "board-result:commit-move", "gesture-result:spend-action"}
	at := -1
	for _, step := range order {
		next := slices.Index(gestures[at+1:], step)
		if next < 0 {
			t.Fatalf("a linha única não tem %s depois do passo anterior, na ordem dos gestos:\n%s",
				step, strings.Join(gestures, "\n"))
		}
		at += next + 1
	}
	commit := slices.Index(gestures, "board-result:commit-move")
	if gestures[commit+1] != "gesture-result:spend-action" {
		t.Errorf("o mover grava a aba e a fila no mesmo commit, e os dois fatos deviam sair colados; depois da "+
			"peça veio %s", gestures[commit+1])
	}
}

// A ABA FECHADA ENCERRA a linha do tempo dela, e a história fica: quem lê o diário ainda sabe o que havia na aba,
// e que ela fechou.
func TestAClosedTabKeepsItsTimelineAndEndsIt(t *testing.T) {
	f := newSceneFixture(t)
	opened := f.seedOpenBoard(t, "stone")
	ctx := context.Background()
	if _, err := f.s.tableHost().Boards().AddToken(ctx, f.sessionID, opened.ID, board.BoardToken{Label: "Ogro", X: 1, Y: 1}); err != nil {
		t.Fatalf("pôr a peça: %v", err)
	}
	last := boardRead(f.s.tableHost().Boards().Get(ctx, f.sessionID, opened.ID))
	if err := f.s.tableHost().Boards().Close(ctx, f.sessionID, opened.ID); err != nil {
		t.Fatalf("fechar a aba: %v", err)
	}
	replayed, open := replayedTab(t, f, opened.ID)
	if open {
		t.Error("a aba fechada voltou aberta da linha do tempo")
	}
	if len(replayed.Tokens) != len(last.Tokens) || replayed.Version != last.Version {
		t.Errorf("a história da aba fechada perdeu o que havia nela: refeita com %d peças (versão %d), e ela fechou "+
			"com %d (versão %d)", len(replayed.Tokens), replayed.Version, len(last.Tokens), last.Version)
	}
}

// countingRecords é o retrato que conta as gravações de resultado que passaram por ele.
type countingRecords struct {
	boards.BoardSnapshots
	records *int
}

func (c countingRecords) Record(ctx context.Context, sessionID int64, gesture string, before, after *board.BoardState) error {
	*c.records++
	return c.BoardSnapshots.Record(ctx, sessionID, gesture, before, after)
}

// A RECEITA DO RETRATO ALCANÇA A GRAVAÇÃO, e não só a leitura: o store monta sobre ela o retrato da transação que
// grava a aba. Montado à mão ali, um dublê veria só a leitura, e um teste que dependesse de ver a gravação
// passaria verde sem ela.
func TestTheBoardSnapshotsRecipeReachesTheWrite(t *testing.T) {
	f := newSceneFixture(t)
	opened := f.seedOpenBoard(t, "stone")
	records := 0
	store := boards.NewStore(f.s.db, func(q *sqlcgen.Queries) boards.BoardSnapshots {
		return countingRecords{BoardSnapshots: boards.NewSnapshots(q), records: &records}
	}, f.s.queries, live.NewUUID, &events.Bus{})
	if _, err := store.AddToken(context.Background(), f.sessionID, opened.ID, board.BoardToken{Label: "Ogro"}); err != nil {
		t.Fatalf("pôr a peça: %v", err)
	}
	if records != 1 {
		t.Errorf("a peça entrou com %d gravações pelo retrato da receita; esperava 1", records)
	}
}
