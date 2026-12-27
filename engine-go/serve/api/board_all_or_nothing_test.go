package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"t20engine/app/boards"
	"t20engine/domain/board"
	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// O GESTO RECUSADO NÃO DEIXA METADE: o que ele grava no elenco, na fila, no acervo e no tabuleiro entra junto ou não
// entra. Cada caso faz a recusa cair no último passo, que é onde a metade de antes ficava.

// A CÓPIA COM BLOCO PRÓPRIO recusada não deixa no elenco um bloco sem combatente. O mapa cheio é recusa da REGRA, que
// só o tabuleiro sabe dizer, e o bloco se gravava antes de chegar a ele.
func TestARefusedCopyLeavesNoOrphanBlockInTheCast(t *testing.T) {
	f := newSceneFixture(t)
	block := seedsNPC(t, f.s, f.campaignID, "Zumbi", `{`+minimalBlock+`}`)
	pv := int64(20)
	if _, err := f.s.sessions.JoinQueue(t.Context(), f.sessionID, live.InitiativeEntry{
		Label: "Zumbi", Initiative: 10, Type: "npc", HpCurrent: &pv, HpMax: &pv, CreatureID: &block,
	}); err != nil {
		t.Fatalf("semear a linha: %v", err)
	}
	f.seedOpenBoard(t, "stone")
	id, _ := tokenOnTheQueue(t, f, "Zumbi")
	for len(nowBoard(t, f).Tokens) < board.MaxTokens {
		mapToken(t, f, "Figurante", 0, 0)
	}
	castBefore, queueBefore := castSize(t, f), len(stateOf(t, f.s.sessions, f.sessionID).Initiative)

	refusal := f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/pecas/"+id+"/duplicar/bloco", "")

	if !strings.Contains(refusal, "teto") {
		t.Fatalf("o controle falhou: o mapa cheio não recusou a cópia:\n%.300s", refusal)
	}
	if now := castSize(t, f); now != castBefore {
		t.Errorf("a cópia foi recusada e o elenco foi de %d para %d: sobrou um bloco que nenhum combatente usa",
			castBefore, now)
	}
	if now := len(stateOf(t, f.s.sessions, f.sessionID).Initiative); now != queueBefore {
		t.Errorf("a cópia foi recusada e a fila foi de %d para %d", queueBefore, now)
	}
}

func castSize(t *testing.T, f sceneFixture) (size int) {
	t.Helper()
	if err := f.s.pools.Writes.QueryRow(`SELECT COUNT(*) FROM campaign_creatures WHERE campaignId = ?`, f.campaignID).
		Scan(&size); err != nil {
		t.Fatalf("contar o elenco: %v", err)
	}
	return size
}

// ENCERRAR A CENA QUE NÃO COUBE NO ACERVO A DEIXA NA MESA, e diz por quê. Fechar mesmo assim perdia as peças que o
// mestre montou, com a falha num log.
func TestASceneThatFailsToArchiveStaysOnTheTable(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	mapToken(t, f, "Ogro", 1, 1)
	if _, err := f.s.pools.Writes.Exec(`CREATE TRIGGER refuse_places BEFORE INSERT ON campaign_places
		BEGIN SELECT RAISE(ABORT, 'o acervo recusou a gravação'); END`); err != nil {
		t.Fatalf("armar a recusa: %v", err)
	}

	rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/encerrar", "")

	// A frase INTEIRA: o erro do banco vai para o log, e não para o mestre.
	if refusal := tableRefusal(t, rec.Body.String()); refusal != boards.ErrSceneNotArchived.Error() {
		t.Errorf("o mestre leu %q; esperava só %q", refusal, boards.ErrSceneNotArchived)
	}
	if b := nowBoard(t, f); len(b.Tokens) != 1 {
		t.Errorf("a cena voltou com %d peças; esperava a do Ogro", len(b.Tokens))
	}
}

// O CLIENTE QUE VAI EMBORA NÃO FECHA A ABA PELA METADE: o fechar morre com o pedido dele, a aba continua aberta, e o
// mestre clica de novo.
func TestALeavingClientDoesNotHalfCloseABoard(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "tavern")
	canceled, cancels := context.WithCancel(t.Context())
	cancels() // o cliente foi embora ANTES de a gravação acontecer

	if err := closesTheTab(canceled, f.s.boards, f.sessionID, defaultTab); err == nil {
		t.Error("fechar o tabuleiro com o cliente já embora foi aceito, e o gesto não pôde ser gravado")
	}

	if open := boardsRead(f.s.boards.OpenBoards(t.Context(), f.sessionID)); len(open) != 1 {
		t.Errorf("a sessão ficou com %d abas depois de um fechar RECUSADO, e era 1", len(open))
	}
}

// A ABA DE OUTRA MESA NÃO SE ALCANÇA pelo id dela: a linha do tempo é nomeada só pelo id da aba, e quem diz o que
// está aberto é a lista da sessão.
func TestAGestureNeverReachesTheTabOfAnotherTable(t *testing.T) {
	f := newSceneFixture(t)
	theirs := f.seedOpenBoard(t, "stone")
	other := seedSession(t, f.s, f.campaignID)

	if _, err := f.s.boards.AddToken(t.Context(), other, theirs.ID, board.BoardToken{Label: "Intruso"}); err == nil {
		t.Error("a peça entrou pela sessão que não é dona da aba")
	}
	if b := nowBoard(t, f); len(b.Tokens) != 0 {
		t.Errorf("a aba ganhou %d peças de uma sessão que não é a dela", len(b.Tokens))
	}
}

// A SUBIDA DEIXA TODA ABA ABERTA PRONTA PARA SER REFEITA: a que não tem linha do tempo ganha a gênese, e a que tem uma
// que não refaz o mapa gravado ganha o retrato do que a mesa viu. Rodar de novo não grava nada.
func TestTheBootLeavesEveryOpenTabRebuildingToWhatTheTableSaw(t *testing.T) {
	cases := []struct {
		name, arrange string
		want          []string
	}{
		{"a de antes do diário ganha a gênese", `DELETE FROM facts WHERE kind LIKE 'board-%'`,
			[]string{"board-genesis"}},
		{"a que mudou sem fato ganha o retrato", `UPDATE open_boards SET state = json_set(state, '$.place', 'Cripta')`,
			[]string{"board-genesis", "board-result", "board-portrait"}},
		{"a que se refaz fica como está", `SELECT 1`, []string{"board-genesis", "board-result"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newSceneFixture(t)
			opened := f.seedOpenBoard(t, "stone")
			mapToken(t, f, "Ogro", 1, 1)
			if _, err := f.s.pools.Writes.Exec(c.arrange); err != nil {
				t.Fatalf("montar a aba antiga: %v", err)
			}
			seen := nowBoard(t, f)

			for range 2 {
				if err := boards.NewBoot(f.s.gestureTx).RecordMissingGeneses(t.Context()); err != nil {
					t.Fatalf("subir: %v", err)
				}
			}

			if kinds := kindsOfTheTab(t, f, opened.ID); !slices.Equal(kinds, c.want) {
				t.Errorf("depois de subir duas vezes a linha do tempo tem %v; want %v", kinds, c.want)
			}
			assertTabRebuildsTo(t, f, seen)
		})
	}
}

// O RETRATO DA ABA ENTRA A CADA `journal.PortraitEvery` FATOS, refazer a partir dele dá o mesmo mapa, e a aba que
// fechou logo depois dele continua fechada.
func TestTheTabGetsItsPortraitAndStaysClosedAfterIt(t *testing.T) {
	f := newSceneFixture(t)
	opened := f.seedOpenBoard(t, "stone")
	for range journal.PortraitEvery - 2 {
		mapToken(t, f, "Figurante", 0, 0)
	}
	assertTabRebuildsTo(t, f, nowBoard(t, f))
	// O fato de fechar é o de número `PortraitEvery`, e o retrato sai colado nele.
	if err := closesTheTab(t.Context(), f.s.boards, f.sessionID, opened.ID); err != nil {
		t.Fatalf("fechar a aba: %v", err)
	}

	kinds := kindsOfTheTab(t, f, opened.ID)
	if tail := kinds[len(kinds)-2:]; !slices.Equal(tail, []string{"board-closed", "board-portrait"}) {
		t.Fatalf("o controle falhou: a linha do tempo termina em %v, e o caso é o do retrato depois de fechar", tail)
	}
	rebuilt, err := boards.NewSnapshots(f.s.gestureTx).Load(t.Context(), f.sessionID, opened.ID)
	if err != nil {
		t.Fatalf("refazer a aba: %v", err)
	}
	if !rebuilt.Closed {
		t.Error("a aba fechada voltou aberta do retrato, e aceitaria gesto")
	}
	if _, open := replayedTab(t, f, opened.ID); open {
		t.Error("a aba fechada voltou aberta da linha do tempo inteira")
	}
}

func kindsOfTheTab(t *testing.T, f sceneFixture, boardID string) []string {
	t.Helper()
	recorded, err := journal.TimelineOf(t.Context(), f.s.fixtureWrites(), journal.BoardTimeline(f.sessionID, boardID))
	if err != nil {
		t.Fatalf("ler a linha do tempo da aba: %v", err)
	}
	kinds := make([]string, len(recorded))
	for i, fact := range recorded {
		kinds[i] = fact.Kind
	}
	return kinds
}

// assertTabRebuildsTo confere que a aba refeita, sobre a qual o gesto decide, é o mapa `want`.
func assertTabRebuildsTo(t *testing.T, f sceneFixture, want *board.BoardState) {
	t.Helper()
	rebuilt, err := boards.NewSnapshots(f.s.gestureTx).Load(t.Context(), f.sessionID, want.ID)
	if err != nil {
		t.Fatalf("refazer a aba: %v", err)
	}
	if result, differs, err := board.DiffBoard("conferir", rebuilt.Board, want); err != nil || differs || rebuilt.Board.Seq != want.Seq {
		t.Errorf("a aba refeita não é a que a mesa viu: %v (aba %d, want %d) %v", result, rebuilt.Board.Seq, want.Seq, err)
	}
}
