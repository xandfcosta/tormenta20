package api

import (
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/domain/engine"
)

// O GESTO DA FICHA QUE CUSTA AÇÃO COBRA A VEZ NA MESMA TRANSAÇÃO EM QUE GRAVA A FICHA (decisão do dono: a porta da
// vez na sessão). Montar é ação de movimento (p261): a montaria e a vez cobrada saem juntas, a recusa da regra não
// cobra a vez, e a vez sem ação recusa antes da regra, sem gravar a montaria.

// knightOnTheTurn é o cavaleiro de montaria na vez, numa cena de ação, no elenco da campanha — é pela campanha que a
// vez acha a mesa dele.
func knightOnTheTurn(t *testing.T) (sceneFixture, int64) {
	t.Helper()
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Cavaleiro montado", "Cavaleiro", 5, 0, 0)
	seedPowerChoices(t, f.s, id, `["class.cavaleiro.caminho-montaria"]`, `{}`)
	seedMember(t, f.s, f.campaignID, id)
	f.actionSceneWithTheGoblinFirst(t, "Cavaleiro montado", id, 2)
	return f, id
}

func TestMountingOnTheTurnSpendsTheMovementWithTheMount(t *testing.T) {
	f, id := knightOnTheTurn(t)
	if err := f.s.characterCommands().Mount(t.Context(), app.Caller{ID: f.player}, id, knightsHorse); err != nil {
		t.Fatalf("montar na vez: %v", err)
	}
	if stateOf(t, f.s.sessions, f.sessionID).Scene.MovementLeft {
		t.Error("montar na vez devia gastar a ação de movimento (p261)")
	}
	if !strings.Contains(effectScreen(t, f, id), "Montado: cavalo veterano") {
		t.Error("a montaria não ficou gravada")
	}
}

func TestARefusedMountLeavesTheTurnAsItWas(t *testing.T) {
	f, id := knightOnTheTurn(t)
	if err := f.s.characterCommands().Mount(t.Context(), app.Caller{ID: f.player}, id, "class.cavaleiro.caminho-montaria:dragao"); err == nil {
		t.Fatal("montar um parceiro que a ficha não tem devia ser recusado")
	}
	if !stateOf(t, f.s.sessions, f.sessionID).Scene.MovementLeft {
		t.Error("a montaria recusada gastou a ação de movimento")
	}
}

func TestMountingWithoutActionLeftIsRefusedBeforeTheMount(t *testing.T) {
	f, id := knightOnTheTurn(t)
	if _, err := f.s.sessions.SpendAction(t.Context(), f.sessionID, engine.ActionFull); err != nil {
		t.Fatalf("gastar a vez inteira: %v", err)
	}
	// O PARCEIRO QUE A FICHA NÃO TEM também seria recusado, pela regra: a recusa que sai tem de ser a da vez,
	// perguntada antes. Invertida, quem tenta sem ação ouviria uma razão que não é a dele.
	err := f.s.characterCommands().Mount(t.Context(), app.Caller{ID: f.player}, id, "class.cavaleiro.caminho-montaria:dragao")
	if err == nil || !strings.Contains(err.Error(), "não sobrou") {
		t.Fatalf("montar sem ação na vez devia recusar pela vez, antes da regra, e deu %v", err)
	}
	if err := f.s.characterCommands().Mount(t.Context(), app.Caller{ID: f.player}, id, knightsHorse); err == nil {
		t.Error("sem ação na vez, montar o cavalo devia ser recusado")
	}
	if strings.Contains(effectScreen(t, f, id), "Montado: cavalo veterano") {
		t.Error("a vez recusou, e a montaria ficou gravada")
	}
}
