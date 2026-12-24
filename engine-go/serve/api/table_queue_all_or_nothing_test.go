package api

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"t20engine/domain/live"
)

// O BANDO DO BESTIÁRIO ENTRA INTEIRO, OU NÃO ENTRA (ADR 0002): com lugar para um só na fila, três goblins não deixam um
// deles lá, para o mestre descobrir contando as linhas.
func TestABandThatDoesNotFitInTheQueueStaysOut(t *testing.T) {
	f := newSceneFixture(t)
	crowd := live.InitiativeMaxEntries - 1
	for i := range crowd {
		if _, err := f.s.sessions.JoinQueue(t.Context(), f.sessionID, live.InitiativeEntry{
			Label: fmt.Sprintf("Figurante %d", i), Type: "npc",
		}); err != nil {
			t.Fatalf("encher a fila: %v", err)
		}
	}

	rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/bestiario/enviar",
		`{"creature":"goblin-salteador","entry_hp":4,"entry_initiative":13,"entry_copies":3}`)

	if tableRefusal(t, rec.Body.String()) == "" {
		t.Error("o bando não coube, e a mesa não ouviu a recusa")
	}
	if got := len(stateOf(t, f.s.sessions, f.sessionID).Initiative); got != crowd {
		t.Errorf("a fila tinha %d combatentes e ficou com %d: o bando recusado entrou em parte", crowd, got)
	}
}

// O BLOCO ILEGÍVEL SE APAGA: a lista do elenco o mostra com o resumo vazio justamente para o mestre poder tirá-lo.
func TestTheGmErasesAnUnreadableBlock(t *testing.T) {
	f := newSceneFixture(t)
	broken := seedsNPC(t, f.s, f.campaignID, "Estragado", `{`+minimalBlock+`}`)
	if _, err := f.s.pools.Writes.ExecContext(t.Context(),
		`UPDATE campaign_creatures SET block = '{"hp":"dez"}' WHERE id = ?`, broken); err != nil {
		t.Fatalf("estragar o bloco: %v", err)
	}

	f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/"+strconv.FormatInt(broken, 10)+"/apagar", "{}")

	if npcs := f.dbCast(t); len(npcs) != 0 {
		t.Errorf("o elenco ainda tem %d NPC: o bloco ilegível não se apagou", len(npcs))
	}
}
