package api

import (
	"context"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/domain/live"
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

// A FORMA SELVAGEM é ação completa (p62): o PM, a forma e a vez saem juntos, e a forma recusada pela regra não
// cobra nem o PM nem a vez.
func TestTheWildShapeOnTheTurnSpendsTheWholeTurnWithThePm(t *testing.T) {
	f, id := wildDruid(t)
	seedMember(t, f.s, f.campaignID, id)
	f.actionSceneWithTheGoblinFirst(t, "Druida da forma", id, 2)
	before := pm(t, f, id)
	fire := engine.WildShape{Form: "feroz", Tier: "normal", DamageType: "fogo"}
	if err := f.s.characterCommands().TakeWildShape(t.Context(), app.Caller{ID: f.player}, id, fire); err == nil {
		t.Fatal("o dano de fogo na arma da forma devia ser recusado (p63)")
	}
	if scene := stateOf(t, f.s.sessions, f.sessionID).Scene; !scene.StandardLeft || !scene.MovementLeft || pm(t, f, id) != before {
		t.Fatalf("a forma recusada cobrou: padrão %v, movimento %v, PM %d de %d", scene.StandardLeft, scene.MovementLeft, pm(t, f, id), before)
	}
	shape := engine.WildShape{Form: "feroz", Tier: "normal", DamageType: "perfuracao"}
	if err := f.s.characterCommands().TakeWildShape(t.Context(), app.Caller{ID: f.player}, id, shape); err != nil {
		t.Fatalf("transformar na vez: %v", err)
	}
	if scene := stateOf(t, f.s.sessions, f.sessionID).Scene; scene.StandardLeft || scene.MovementLeft {
		t.Errorf("a ação completa devia levar a padrão e o movimento, e sobrou padrão %v, movimento %v", scene.StandardLeft, scene.MovementLeft)
	}
	if spent := before - pm(t, f, id); spent != 3 {
		t.Errorf("a forma normal custa 3 PM, e cobrou %d", spent)
	}
}

// A POSTURA RECUSADA NÃO COBRA A VEZ: o cavaleiro que não escolheu a Muralha (p54), que custaria movimento, ouve a
// recusa da posse, e o movimento fica.
func TestARefusedStanceLeavesTheTurnAsItWas(t *testing.T) {
	f, id := knightOnTheTurn(t)
	err := f.s.characterCommands().EnterStance(t.Context(), app.Caller{ID: f.player}, id, "class.cavaleiro.postura-muralha-intransponivel", 0)
	if err == nil || !strings.Contains(err.Error(), "não tem este poder") {
		t.Fatalf("o cavaleiro sem a Muralha devia ouvir a recusa da posse, e deu %v", err)
	}
	if scene := stateOf(t, f.s.sessions, f.sessionID).Scene; !scene.StandardLeft || !scene.MovementLeft {
		t.Errorf("a postura recusada cobrou a vez: padrão %v, movimento %v", scene.StandardLeft, scene.MovementLeft)
	}
}

// movingTurn é a porta da vez em que outra pessoa mexe na mesa logo depois da primeira decisão.
type movingTurn struct {
	*session.Store
	meanwhile func()
	decisions int
}

func (m *movingTurn) SettleOnTheTables(
	ctx context.Context, characterID int64, charge *engine.TurnCharge, roll live.InformedRoll,
) (func(context.Context) error, error) {
	record, err := m.Store.SettleOnTheTables(ctx, characterID, charge, roll)
	if m.decisions++; m.decisions == 1 {
		m.meanwhile()
	}
	return record, err
}

// A MESA QUE ANDA ENTRE DECIDIR E GRAVAR faz o gesto da ficha decidir de novo, a ficha junto: a montaria e a vez saem
// uma vez só, e o que a outra pessoa fez na mesa fica.
func TestASheetGestureDecidesAgainWhenTheTableMovesMeanwhile(t *testing.T) {
	f, id := knightOnTheTurn(t)
	turn := &movingTurn{Store: f.s.sessions, meanwhile: func() {
		if _, err := f.s.sessions.JoinQueue(t.Context(), f.sessionID, live.InitiativeEntry{Label: "Lobo", Type: "npc"}); err != nil {
			t.Fatalf("a outra pessoa mexer na mesa: %v", err)
		}
	}}
	commands := character.NewCommands(f.s.gestureTx, f.s.catalogs, func(context.Context, int64) {}, turn, f.s.rollDie)

	if err := commands.Mount(t.Context(), app.Caller{ID: f.player}, id, knightsHorse); err != nil {
		t.Fatalf("montar com a mesa andando: %v", err)
	}

	if turn.decisions != 2 {
		t.Errorf("o gesto decidiu %d vezes; a gravação tinha de recusar a primeira", turn.decisions)
	}
	state := stateOf(t, f.s.sessions, f.sessionID)
	if state.Scene.MovementLeft || len(state.Initiative) != 3 {
		t.Errorf("ficou o movimento em %v e %d na fila; esperava a vez cobrada e o Lobo entre os três",
			state.Scene.MovementLeft, len(state.Initiative))
	}
	if !strings.Contains(effectScreen(t, f, id), "Montado: cavalo veterano") {
		t.Error("a montaria não ficou gravada")
	}
}
