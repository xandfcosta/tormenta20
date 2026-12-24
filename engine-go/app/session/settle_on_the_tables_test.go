package session

import (
	"context"
	"errors"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// O QUE O GESTO DA FICHA GRAVA NAS MESAS (`Store.SettleOnTheTables`): a vez cobrada e a rolagem, decididas juntas fora da
// transação e gravadas nela.

// settlingBench é a mesa do Kael com a vez dele e a sessão começada, e uma segunda sessão começada da mesma
// campanha, também numa cena de ação na vez dele.
func settlingBench(t *testing.T) (ctx context.Context, store *Store, gestureTx journal.GestureTx, first, second int64) {
	t.Helper()
	_, database, queries, first, ownerID := journaledStore(t)
	ctx = journal.WithActor(t.Context(), ownerID)
	second = startsAnotherSession(t, database, queries, first)
	gestureTx = journal.NewGestureTx(database)
	store = NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "novo" }, &turnEffectsDouble{}, &events.Bus{})
	after, err := store.NextTurn(ctx, first)
	if err != nil {
		t.Fatalf("passar a vez ao Kael: %v", err)
	}
	if onTurn := after.EntryOnTurn(); onTurn == nil || onTurn.CharacterID == nil {
		t.Fatalf("a vez devia ser do Kael, e é de %+v", onTurn)
	}
	return ctx, store, gestureTx, first, second
}

// startsAnotherSession começa a sessão da bancada e cria outra, começada, na mesma campanha.
func startsAnotherSession(t *testing.T, database db.Pools, queries *sqlcgen.Queries, sessionID int64) int64 {
	t.Helper()
	row, err := queries.GetSession(t.Context(), sessionID)
	if err != nil {
		t.Fatalf("ler a sessão %d: %v", sessionID, err)
	}
	now := dbvalue.NowISO()
	other, err := queries.CreateSession(t.Context(), sqlcgen.CreateSessionParams{
		Campaignid: row.Campaignid, Sessionnumber: 2, Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("criar a segunda sessão: %v", err)
	}
	state := live.EmptyRuntimeState()
	state.Initiative = []live.InitiativeEntry{{ID: "k", Label: "Kael", Initiative: 10, Type: "character", CharacterID: live.PtrInt64(1)}}
	sceneOpenedIn(state, live.SceneAction)
	state.Round, state.TurnIndex = 1, 0
	storeSessionAsIs(t, database, queries, other.ID, state)
	if _, err := database.Writes.Exec(`UPDATE sessions SET status = ?`, live.StatusActive); err != nil {
		t.Fatalf("começar as sessões: %v", err)
	}
	return other.ID
}

func stateNow(t *testing.T, ctx context.Context, store *Store, sessionID int64) *live.SessionRuntimeState {
	t.Helper()
	state, err := store.State(ctx, sessionID)
	if err != nil {
		t.Fatalf("ler a sessão %d: %v", sessionID, err)
	}
	return state
}

var (
	standardAction = engine.TurnCharge{Action: engine.ActionStandard}
	kaelsRoll      = live.SkillTestRoll{Who: "Kael", Skill: "Percepção", Total: 17}
)

// A MESMA MESA COBRA E MOSTRA: as duas decisões entram numa gravação só. A rolagem chega às duas sessões, e a vez se
// cobra numa só: o personagem fez um gesto, e não um por mesa.
func TestTheChargeAndTheRollLandTogetherOnTheTables(t *testing.T) {
	ctx, store, gestureTx, first, second := settlingBench(t)

	record, err := store.SettleOnTheTables(ctx, 1, &standardAction, kaelsRoll)
	if err != nil {
		t.Fatalf("decidir nas mesas: %v", err)
	}
	if state := stateNow(t, ctx, store, first); !state.Scene.StandardLeft || state.LastSkillTest != nil {
		t.Fatal("decidir já gravou na mesa, antes da transação do comando")
	}
	if err := gestureTx.Do(ctx, "o gesto da ficha", record); err != nil {
		t.Fatalf("gravar nas mesas: %v", err)
	}

	charged := 0
	for _, sessionID := range []int64{first, second} {
		state := stateNow(t, ctx, store, sessionID)
		if state.LastSkillTest == nil {
			t.Errorf("a sessão %d não recebeu o teste", sessionID)
		}
		if !state.Scene.StandardLeft {
			charged++
		}
	}
	if charged != 1 {
		t.Errorf("a ação padrão saiu de %d mesas; esperava uma", charged)
	}
}

// TUDO OU NADA ENTRE AS MESAS, e sobre a mesa decidida: a que andou entre decidir e gravar recusa com
// `journal.ErrTimelineMoved`, que faz o comando decidir de novo, e a primeira não guarda a metade.
func TestATableThatMovedMeanwhileLeavesNothingOnTheOthers(t *testing.T) {
	ctx, store, gestureTx, first, second := settlingBench(t)
	record, err := store.SettleOnTheTables(ctx, 1, &standardAction, kaelsRoll)
	if err != nil {
		t.Fatalf("decidir nas mesas: %v", err)
	}
	if _, err := store.JoinQueue(ctx, second, live.InitiativeEntry{Label: "Lobo", Type: "npc"}); err != nil {
		t.Fatalf("mexer na segunda mesa: %v", err)
	}

	if err := gestureTx.Do(ctx, "o gesto da ficha", record); !errors.Is(err, journal.ErrTimelineMoved) {
		t.Fatalf("a segunda mesa andou, e a gravação devolveu %v; esperava `ErrTimelineMoved`", err)
	}
	if state := stateNow(t, ctx, store, first); !state.Scene.StandardLeft || state.LastSkillTest != nil {
		t.Errorf("a primeira mesa guardou a metade: padrão %v, teste %+v", state.Scene.StandardLeft, state.LastSkillTest)
	}
	if queue := stateNow(t, ctx, store, second).Initiative; len(queue) != 2 {
		t.Errorf("o Lobo sumiu da segunda mesa: %+v", queue)
	}
}
