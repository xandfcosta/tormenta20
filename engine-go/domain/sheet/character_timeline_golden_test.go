package sheet

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// O FATO DE ONTEM AINDA REFAZ A MESMA FICHA.
//
// É o irmão dos ouros da sessão e do tabuleiro, e vale pela mesma regra: cada passo traz o fato como o diário o
// guarda e a ficha que ele deixava no dia em que entrou, e o código de hoje tem de dar a mesma. Os passos só se
// ACRESCENTAM; a exceção é o RENOME de uma coluna da ficha, que vem com a migração das tabelas e dos fatos
// gravados (a gênese guarda as linhas pelo nome da coluna), com backup do banco de produção antes.

const characterGoldenTimeline = "testdata/character_timeline_golden.json"

// characterGoldenStep é o fato como o diário o guarda — o kind, o carimbo do envelope e o payload — e a ficha que
// ele deixava.
type characterGoldenStep struct {
	Kind       string          `json:"kind"`
	RecordedAt string          `json:"recordedAt"`
	Payload    json.RawMessage `json:"payload"`
	After      json.RawMessage `json:"after"`
}

func readCharacterGoldenTimeline(t *testing.T) []characterGoldenStep {
	t.Helper()
	raw, err := os.ReadFile(characterGoldenTimeline)
	if err != nil {
		t.Fatalf("ler %s: %v", characterGoldenTimeline, err)
	}
	var steps []characterGoldenStep
	if err := json.Unmarshal(raw, &steps); err != nil {
		t.Fatalf("ler %s: %v", characterGoldenTimeline, err)
	}
	return steps
}

// characterTables é a ficha refeita como tabelas de linhas, em ordem de chave: a forma que o ouro guarda.
func characterTables(s CharacterState) map[string][]json.RawMessage {
	out := map[string][]json.RawMessage{}
	for table, rows := range s.Rows {
		keys := make([]string, 0, len(rows))
		for key := range rows {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			out[table] = append(out[table], json.RawMessage(rows[key]))
		}
	}
	return out
}

func compactCharacterJSON(t *testing.T, raw []byte) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		t.Fatalf("compactar %s: %v", raw, err)
	}
	return out.String()
}

func TestTheGoldenTimelineStillReplaysToTheSameSheets(t *testing.T) {
	steps := readCharacterGoldenTimeline(t)
	if len(steps) == 0 || steps[0].Kind != (CharacterGenesis{}).FactKind() {
		t.Fatalf("%s começa na gênese, e tem %d passos", characterGoldenTimeline, len(steps))
	}
	state := CharacterState{}
	for i, step := range steps {
		fact, err := DecodeCharacterFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := ApplyCharacterFact(&state, fact, step.RecordedAt); err != nil {
			t.Fatalf("passo %d (%s): o fato gravado deixou de se aplicar: %v", i+1, step.Kind, err)
		}
		got, _ := json.Marshal(characterTables(state))
		if step.After == nil {
			t.Errorf("o passo %d (%s) não tem `after`. A ficha que o código de hoje dá é esta — confira-a "+
				"antes de colá-la no arquivo:\n%s", i+1, step.Kind, got)
			continue
		}
		if compactCharacterJSON(t, got) != compactCharacterJSON(t, step.After) {
			t.Errorf("o fato %s do passo %d agora refaz OUTRA ficha, e isso reescreveria o passado de todo "+
				"personagem gravado. Se a aplicação mudou, volte o comportamento e dê ao novo um kind novo. Se uma "+
				"coluna da ficha foi renomeada, a migração reescreve as tabelas e os facts (backup de produção "+
				"antes), e este passo muda junto (ver o cabeçalho).\ngravado: %s\nhoje:    %s",
				step.Kind, i+1, compactCharacterJSON(t, step.After), got)
		}
	}
}

func TestEveryCharacterFactKindIsInTheGoldenTimeline(t *testing.T) {
	present := map[string]bool{}
	for _, step := range readCharacterGoldenTimeline(t) {
		present[step.Kind] = true
	}
	for kind := range characterFactDecoders {
		if !present[kind] {
			t.Errorf("o kind %s não tem passo em %s: acrescente ao FIM um passo {\"kind\", \"recordedAt\", \"payload\"} sem "+
				"`after`, e o TestTheGoldenTimelineStillReplaysToTheSameSheets diz a ficha a conferir",
				kind, characterGoldenTimeline)
		}
	}
}
