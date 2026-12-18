package api

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// A VARIANTE MUNDANA DA MONTARIA SAGRADA (p84) é regra da mesa (decisão do dono): "o parceiro de [poder] fica sempre
// presente". A ficha tem o parceiro sem o Usar, e o Usar não cobra por quem já está lá.

const (
	sacredMountCall = "class.paladino.caminho-montaria-sagrada"
	keepsTheMount   = `{"kind":"partner-present","target":{"k":""},"amount":0,"power":"` + sacredMountCall + `"}`
)

// mountedPaladinIn é o paladino de 5º nível no caminho da Montaria Sagrada, com um cavalo, na campanha da bancada.
func mountedPaladinIn(t *testing.T) (sceneFixture, int64) {
	t.Helper()
	f, id := classCharacterWithMpSpent(t, "Paladino", 5, 0)
	seedPowerChoices(t, f.s, id, `["`+sacredMountCall+`"]`, `{"`+sacredMountCall+`":["cavalo"]}`)
	if _, err := f.s.pools.Writes.ExecContext(context.Background(), `UPDATE characters SET classChoices = ? WHERE id = ?`,
		`{"Paladino":{"caminho":"montaria-sagrada"}}`, id); err != nil {
		t.Fatalf("pôr o paladino no caminho da montaria: %v", err)
	}
	inCampaign(t, f, id)
	restartStartedTimelineOf(t, f.s, id)
	return f, id
}

func TestTheMundaneMountRuleKeepsTheMountWithoutTheUse(t *testing.T) {
	f, id := mountedPaladinIn(t)
	if _, partners := partnerCallSheet(t, f, id); len(partners) != 1 || !strings.HasSuffix(partners[0], "(ausente)") {
		t.Fatalf("o controle: sem a regra, a montaria só vem invocada, e a ficha tem %v", partners)
	}
	seedsRule(t, f, "Montaria mundana", `[]`, keepsTheMount)
	before, partners := partnerCallSheet(t, f, id)
	if len(partners) != 1 || strings.HasSuffix(partners[0], "(ausente)") {
		t.Errorf("com a regra, a ficha tem %v; a montaria mundana já está com o paladino (p84)", partners)
	}
	refusal := powerCommand(t, f, id, "usa/"+sacredMountCall, "")
	if !strings.Contains(refusal, "Montaria mundana") {
		t.Errorf("invocar a montaria que a regra mantém respondeu %q; want a recusa que nomeia a regra", refusal)
	}
	if after, _ := partnerCallSheet(t, f, id); after.ManaAvailable() != before.ManaAvailable() {
		t.Errorf("a recusa cobrou %d PM", before.ManaAvailable()-after.ManaAvailable())
	}
	if screen := powerScreen(t, f, id); !strings.Contains(screen, "sempre presente, pela regra da mesa Montaria mundana") {
		t.Error("a folha do poder não diz que regra mantém a montaria")
	}
}

// O editor troca o "Em quê" pelo "De qual poder", a prévia diz o parceiro, e o efeito grava a ativação.
func TestTheEditorWritesTheKeptPartner(t *testing.T) {
	f := newSceneFixture(t)
	signals := `{"table_rule_name":"Montaria mundana","table_rule_scope":"mesa","table_rule_count":0,"table_rule_effect":"partner-present","table_rule_power":"` + sacredMountCall + `"}`
	body := f.requests(t, f.gm, http.MethodPost, rulesURL(f, "/rascunho"), signals).Body.String()
	if !strings.Contains(body, `aria-label="De qual poder"`) || strings.Contains(body, `aria-label="Em quê"`) {
		t.Error("manter o parceiro não troca o \"Em quê\" pelo \"De qual poder\"")
	}
	if !strings.Contains(body, "o parceiro de Caminho: Montaria Sagrada (Paladino) fica sempre presente, sem o Usar") {
		t.Error("a prévia não escreve de que poder é o parceiro mantido")
	}
	// O cavaleiro e o nobre têm cada um a sua Autoridade Feudal (p54, p79): a lista diz de que classe é cada uma.
	if !strings.Contains(body, ">Autoridade Feudal (Cavaleiro)<") || !strings.Contains(body, ">Autoridade Feudal (Nobre)<") {
		t.Error("a lista de poderes não separa a Autoridade Feudal do cavaleiro da do nobre")
	}
	savesRule(t, f, signals)
	var effect string
	if err := f.s.pools.Writes.QueryRowContext(context.Background(), "SELECT effect FROM campaign_rules").Scan(&effect); err != nil {
		t.Fatalf("a regra não gravou: %v", err)
	}
	if !strings.Contains(effect, `"power":"`+sacredMountCall+`"`) || !strings.Contains(effect, `"kind":"partner-present"`) {
		t.Errorf("o efeito gravado é %s", effect)
	}
}

func TestTheEditorRefusesAKeptPartnerThatNoPowerCalls(t *testing.T) {
	cases := []struct{ name, signals, says string }{
		{"poder que não chama parceiro", `{"table_rule_name":"A","table_rule_scope":"mesa","table_rule_count":0,"table_rule_effect":"partner-present","table_rule_power":"class.cavaleiro.estandarte"}`, "não chama parceiro"},
		{"condição de item", `{"table_rule_name":"A","table_rule_scope":"mesa","table_rule_count":1,"table_rule_kind_1":"item","table_rule_value_1":"cajado-arcano","table_rule_effect":"partner-present","table_rule_power":"` + sacredMountCall + `"}`, "não olha"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newSceneFixture(t)
			body := savesRule(t, f, c.signals)
			if !strings.Contains(body, c.says) || !strings.Contains(body, `role="alert"`) {
				t.Errorf("a recusa devia dizer %q num alerta, e veio %q", c.says, body[:min(300, len(body))])
			}
			if total, _ := ruleCount(t, f); total != 0 {
				t.Errorf("a recusa gravou %d regras", total)
			}
		})
	}
}
