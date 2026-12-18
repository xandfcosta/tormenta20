package campaign

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// O FATO DE ONTEM AINDA REFAZ A MESMA CAMPANHA, pela regra do ouro da ficha (`domain/sheet`): cada passo traz o fato
// como o diário o guarda e a campanha que ele deixava no dia em que entrou, e o código de hoje tem de dar a mesma.
// Os passos só se ACRESCENTAM; a exceção é o renome de uma coluna da campanha, que vem com a migração das tabelas e
// dos fatos gravados, com backup do banco de produção antes.

const campaignGoldenTimeline = "testdata/campaign_timeline_golden.json"

type campaignGoldenStep struct {
	Kind       string          `json:"kind"`
	RecordedAt string          `json:"recordedAt"`
	Payload    json.RawMessage `json:"payload"`
	After      json.RawMessage `json:"after"`
}

func readCampaignGoldenTimeline(t *testing.T) []campaignGoldenStep {
	t.Helper()
	raw, err := os.ReadFile(campaignGoldenTimeline)
	if err != nil {
		t.Fatalf("ler %s: %v", campaignGoldenTimeline, err)
	}
	var steps []campaignGoldenStep
	if err := json.Unmarshal(raw, &steps); err != nil {
		t.Fatalf("ler %s: %v", campaignGoldenTimeline, err)
	}
	return steps
}

// campaignTables é a campanha refeita como tabelas de linhas, em ordem de chave: a forma que o ouro guarda.
func campaignTables(s CampaignState) map[string][]json.RawMessage {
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

func compactCampaignJSON(t *testing.T, raw []byte) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		t.Fatalf("compactar %s: %v", raw, err)
	}
	return out.String()
}

func TestTheGoldenTimelineStillReplaysToTheSameCampaigns(t *testing.T) {
	steps := readCampaignGoldenTimeline(t)
	if len(steps) == 0 || steps[0].Kind != (CampaignGenesis{}).FactKind() {
		t.Fatalf("%s começa na gênese, e tem %d passos", campaignGoldenTimeline, len(steps))
	}
	state := CampaignState{}
	for i, step := range steps {
		fact, err := DecodeCampaignFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := ApplyCampaignFact(&state, fact, step.RecordedAt); err != nil {
			t.Fatalf("passo %d (%s): o fato gravado deixou de se aplicar: %v", i+1, step.Kind, err)
		}
		got, _ := json.Marshal(campaignTables(state))
		if step.After == nil {
			t.Errorf("o passo %d (%s) não tem `after`. A campanha que o código de hoje dá é esta — confira-a "+
				"antes de colá-la no arquivo:\n%s", i+1, step.Kind, got)
			continue
		}
		if compactCampaignJSON(t, got) != compactCampaignJSON(t, step.After) {
			t.Errorf("o fato %s do passo %d agora refaz OUTRA campanha, e isso reescreveria o passado de toda "+
				"campanha gravada. Se a aplicação mudou, volte o comportamento e dê ao novo um kind novo.\n"+
				"gravado: %s\nhoje:    %s", step.Kind, i+1, compactCampaignJSON(t, step.After), got)
		}
	}
}

func TestEveryCampaignFactKindIsInTheGoldenTimeline(t *testing.T) {
	present := map[string]bool{}
	for _, step := range readCampaignGoldenTimeline(t) {
		present[step.Kind] = true
	}
	for kind := range campaignFactDecoders {
		if !present[kind] {
			t.Errorf("o kind %s não tem passo em %s: acrescente ao FIM um passo {\"kind\", \"recordedAt\", \"payload\"} sem "+
				"`after`, e o TestTheGoldenTimelineStillReplaysToTheSameCampaigns diz a campanha a conferir",
				kind, campaignGoldenTimeline)
		}
	}
}
