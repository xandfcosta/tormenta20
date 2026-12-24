package live

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"t20engine/domain/parts"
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
// A exceção é o RENOME de um campo da sessão: a história usa os nomes do JSON
// da coluna (decisão do dono), e o renome vem com uma migração que reescreve
// a coluna e os fatos gravados, com backup do banco de produção antes. O ouro
// é história gravada como as outras, e muda no mesmo commit da migração.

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
		if err := fact.applyTo(st); err != nil {
			t.Fatalf("passo %d (%s): o fato gravado deixou de se aplicar: %v", i+1, step.Kind, err)
		}
		got, _ := json.Marshal(st)
		if step.After == nil {
			t.Errorf("o passo %d (%s) não tem `after`. O estado que o código de hoje dá é este — confira-o "+
				"contra a regra antes de colá-lo no arquivo:\n%s", i+1, step.Kind, got)
			continue
		}
		if compactJSON(t, got) != compactJSON(t, step.After) {
			t.Errorf("o fato %s do passo %d agora refaz OUTRA sessão, e isso reescreveria o passado de toda "+
				"sessão gravada. Se o applyTo mudou, volte o comportamento e dê ao novo um kind novo. Se um campo "+
				"da sessão foi renomeado, a migração reescreve a coluna e os facts (backup de produção antes), e "+
				"este passo muda junto (ver o cabeçalho).\ngravado: %s\nhoje:    %s",
				step.Kind, i+1, compactJSON(t, step.After), got)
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

// TODA PARTE DA SESSÃO APARECE NO OURO, preenchida, em algum `after`. O nome da parte é o do JSON da coluna
// (decisão do dono: a história não tem formato próprio), então renomear um campo da sessão reescreve o passado de
// duas coisas, a coluna e os fatos, e só o ouro mostra isso antes da produção. A gênese do ouro traz quase toda
// parte com os campos de dentro em valores distintos; a cena vem dos passos que a abrem.
func TestEverySessionPartIsInTheGoldenTimeline(t *testing.T) {
	present := map[string]bool{}
	for i, step := range readGoldenTimeline(t) {
		var after map[string]json.RawMessage
		if err := json.Unmarshal(step.After, &after); err != nil {
			t.Fatalf("ler o `after` do passo %d de %s: %v", i+1, goldenTimeline, err)
		}
		for key := range after {
			present[key] = true
		}
	}
	for _, key := range parts.ShapeOf[SessionRuntimeState]().Keys() {
		if !present[key] {
			t.Errorf("a parte %q da sessão não aparece em nenhum `after` de %s. Campo NOVO: acrescente ao FIM um "+
				"passo cujo fato a preencha, com os campos de dentro preenchidos. Campo RENOMEADO: os fatos gravados "+
				"dizem o nome velho — a migração tem de reescrever a coluna sessions.runtimeState E o payload dos "+
				"facts, com backup do banco de produção antes, e o ouro muda no mesmo commit", key, goldenTimeline)
		}
	}
}
