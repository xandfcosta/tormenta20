package live

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

// O FATO DE ONTEM AINDA REFAZ A MESMA SESSÃO.
//
// A linha do tempo de ouro é uma sessão gravada e congelada: cada passo traz o
// fato como o diário o guarda e o estado que ele deixava no dia em que entrou.
// Refeita com o código de hoje, ela tem de dar os mesmos estados, passo a
// passo. Um `applyTo` que mudou o efeito de um fato reprova AQUI, com o kind
// dele, em vez de reescrever em silêncio a história de toda sessão gravada (ver
// "O diário" em docs/infra.md: comportamento novo ganha kind novo).
//
// Os passos só se ACRESCENTAM. Reescrever o `after` de um passo antigo é
// exatamente o que este teste existe para impedir, e o diff do arquivo mostra.

const goldenTimeline = "testdata/session_timeline_golden.json"

type goldenStep struct {
	Kind    string          `json:"kind"`
	Payload json.RawMessage `json:"payload"`
	After   json.RawMessage `json:"after"`
}

func readGoldenTimeline(t *testing.T) []goldenStep {
	t.Helper()
	raw, err := os.ReadFile(goldenTimeline)
	if err != nil {
		t.Fatalf("ler %s: %v", goldenTimeline, err)
	}
	var steps []goldenStep
	if err := json.Unmarshal(raw, &steps); err != nil {
		t.Fatalf("ler %s: %v", goldenTimeline, err)
	}
	return steps
}

func compactJSON(t *testing.T, raw []byte) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		t.Fatalf("compactar %s: %v", raw, err)
	}
	return out.String()
}

func TestTheGoldenTimelineStillReplaysToTheSameSessions(t *testing.T) {
	steps := readGoldenTimeline(t)
	if len(steps) == 0 || steps[0].Kind != (SessionGenesis{}).FactKind() {
		t.Fatalf("%s começa na gênese, e tem %d passos", goldenTimeline, len(steps))
	}
	st := EmptyRuntimeState()
	for i, step := range steps {
		fact, err := DecodeSessionFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := ApplySessionFact(st, fact); err != nil {
			t.Fatalf("passo %d (%s): o fato gravado deixou de se aplicar: %v", i+1, step.Kind, err)
		}
		got, _ := json.Marshal(st)
		if step.After == nil {
			t.Errorf("o passo %d (%s) não tem `after`. O estado que o código de hoje dá é este — confira-o "+
				"contra a regra antes de colá-lo no arquivo:\n%s", i+1, step.Kind, got)
			continue
		}
		if compactJSON(t, got) != compactJSON(t, step.After) {
			t.Errorf("o fato %s do passo %d agora refaz OUTRA sessão: o applyTo dele mudou, e isso reescreveria "+
				"o passado de toda sessão gravada. Volte o comportamento e dê ao novo um kind novo.\n"+
				"gravado: %s\nhoje:    %s", step.Kind, i+1, compactJSON(t, step.After), got)
		}
		// CADA PASSO SE JULGA SOZINHO: o próximo parte do estado GRAVADO, e não do que este refez. Sem isto,
		// um fato mudado acusaria também todos os que vêm depois dele, que só herdaram a divergência.
		st = EmptyRuntimeState()
		if err := json.Unmarshal(step.After, st); err != nil {
			t.Fatalf("ler o `after` do passo %d: %v", i+1, err)
		}
	}
}

func TestEverySessionFactKindIsInTheGoldenTimeline(t *testing.T) {
	present := map[string]bool{}
	for _, step := range readGoldenTimeline(t) {
		present[step.Kind] = true
	}
	for kind := range sessionFactDecoders {
		if !present[kind] {
			t.Errorf("o kind %s não tem passo em %s: acrescente ao FIM um passo {\"kind\", \"payload\"} sem `after`, "+
				"e o TestTheGoldenTimelineStillReplaysToTheSameSessions diz o estado a conferir e colar", kind, goldenTimeline)
		}
	}
}
