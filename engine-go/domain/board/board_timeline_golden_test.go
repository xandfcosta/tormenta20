package board

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// O FATO DE ONTEM AINDA REFAZ O MESMO TABULEIRO.
//
// É o irmão do ouro da sessão (`session_timeline_golden_test.go`, no `live`), e vale pela mesma regra: cada
// passo traz o fato como o diário o guarda e o tabuleiro que ele deixava no dia em que entrou, e o código de hoje
// tem de dar o mesmo. Os passos só se ACRESCENTAM; a exceção é o RENOME de um campo do tabuleiro, que vem com a
// migração da coluna `open_boards.state` e dos fatos gravados, com backup do banco de produção antes.

const boardGoldenTimeline = "testdata/board_timeline_golden.json"

type boardGoldenStep struct {
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
	After   json.RawMessage `json:"after"`
}

func readBoardGoldenTimeline(t *testing.T) []boardGoldenStep {
	t.Helper()
	raw, err := os.ReadFile(boardGoldenTimeline)
	if err != nil {
		t.Fatalf("ler %s: %v", boardGoldenTimeline, err)
	}
	var steps []boardGoldenStep
	if err := json.Unmarshal(raw, &steps); err != nil {
		t.Fatalf("ler %s: %v", boardGoldenTimeline, err)
	}
	return steps
}

func compactBoardJSON(t *testing.T, raw []byte) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		t.Fatalf("compactar %s: %v", raw, err)
	}
	return out.String()
}

func TestTheGoldenTimelineStillReplaysToTheSameBoards(t *testing.T) {
	steps := readBoardGoldenTimeline(t)
	if len(steps) == 0 || steps[0].Kind != (BoardGenesis{}).FactKind() {
		t.Fatalf("%s começa na gênese, e tem %d passos", boardGoldenTimeline, len(steps))
	}
	b := &BoardState{}
	for i, step := range steps {
		fact, err := DecodeBoardFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := ApplyBoardFact(b, fact); err != nil {
			t.Fatalf("passo %d (%s): o fato gravado deixou de se aplicar: %v", i+1, step.Kind, err)
		}
		got, _ := json.Marshal(b)
		if step.After == nil {
			t.Errorf("o passo %d (%s) não tem `after`. O tabuleiro que o código de hoje dá é este — confira-o "+
				"antes de colá-lo no arquivo:\n%s", i+1, step.Kind, got)
			continue
		}
		if compactBoardJSON(t, got) != compactBoardJSON(t, step.After) {
			t.Errorf("o fato %s do passo %d agora refaz OUTRO tabuleiro, e isso reescreveria o passado de toda aba "+
				"gravada. Se o applyTo mudou, volte o comportamento e dê ao novo um kind novo. Se um campo do "+
				"tabuleiro foi renomeado, a migração reescreve a coluna e os facts (backup de produção antes), e este "+
				"passo muda junto (ver o cabeçalho).\ngravado: %s\nhoje:    %s",
				step.Kind, i+1, compactBoardJSON(t, step.After), got)
		}
		// Cada passo se julga sozinho, a partir do tabuleiro GRAVADO, como no ouro da sessão.
		b = &BoardState{}
		if err := json.Unmarshal(step.After, b); err != nil {
			t.Fatalf("ler o `after` do passo %d: %v", i+1, err)
		}
	}
}

func TestEveryBoardFactKindIsInTheGoldenTimeline(t *testing.T) {
	present := map[string]bool{}
	for _, step := range readBoardGoldenTimeline(t) {
		present[step.Kind] = true
	}
	for kind := range boardFactDecoders {
		if !present[kind] {
			t.Errorf("o kind %s não tem passo em %s: acrescente ao FIM um passo {\"kind\", \"payload\"} sem "+
				"`after`, e o TestTheGoldenTimelineStillReplaysToTheSameBoards diz o tabuleiro a conferir",
				kind, boardGoldenTimeline)
		}
	}
}

// TODA PARTE DO TABULEIRO TEM PASSO NO OURO, pela razão do ouro da sessão: o nome da parte é o do JSON da coluna,
// e renomear um campo reescreve o passado da coluna e dos fatos. O `id` fica de fora porque gesto nenhum o muda
// (a leitura o tira da coluna `boardId`), e quem o grava é a gênese, que o ouro já refaz.
func TestEveryBoardPartIsInTheGoldenTimeline(t *testing.T) {
	present := map[string]bool{"id": true}
	for _, step := range readBoardGoldenTimeline(t) {
		if step.Kind != (BoardResult{}).FactKind() {
			continue
		}
		var result BoardResult
		if err := json.Unmarshal(step.Payload, &result); err != nil {
			t.Fatalf("ler um passo %s do ouro: %v", step.Kind, err)
		}
		for key := range result.Parts {
			present[key] = true
		}
	}
	for _, key := range boardShape.Keys() {
		if !present[key] {
			t.Errorf("a parte %q do tabuleiro não tem passo board-result em %s. Campo NOVO: acrescente ao FIM um passo "+
				"que a mude, com os campos de dentro preenchidos. Campo RENOMEADO: os fatos "+
				"gravados dizem o nome velho — a migração tem de reescrever a coluna open_boards.state E o payload "+
				"dos facts, com backup do banco de produção antes, e o ouro muda no mesmo commit", key, boardGoldenTimeline)
		}
	}
}
