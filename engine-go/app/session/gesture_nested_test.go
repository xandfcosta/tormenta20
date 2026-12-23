package session

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"t20engine/domain/live"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/db/testdb"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

func TestMain(m *testing.M) { os.Exit(testdb.Run(m)) }

// nestingEffects é a ficha que, ao ser escrita pelo giro da vez, abre OUTRO gesto com o contexto que recebeu.
// É o gesto que chama o gesto — a forma que a ALE-374 veio proteger.
type nestingEffects struct {
	gestureTx journal.GestureTx
	snapshots SessionSnapshots
	sessionID int64
	// nested conta quantas vezes o segundo gesto foi aberto, para o caso não passar verde sobre um caminho que
	// nunca rodou.
	nested int
}

func (n *nestingEffects) SustainedOf(context.Context, int64) ([]live.SustainedEffect, error) {
	return nil, nil
}

func (n *nestingEffects) EndSustained(context.Context, int64, string) error { return nil }

// ExpireTurnEffects ESCREVE por dentro de um gesto novo. Com a rede armada,
// o `Do` reconhece o gesto que o contexto carrega e reusa a transação; sem
// ela, este `Do` pede a segunda conexão do pool e espera a primeira — que
// espera este retorno. Quem desempata é o `busy_timeout`.
func (n *nestingEffects) ExpireTurnEffects(ctx context.Context, _ int64) error {
	n.nested++
	return n.gestureTx.Do(ctx, "o gesto de dentro", func(ctx context.Context) error {
		session, err := n.snapshots.Load(ctx, n.sessionID)
		if err != nil {
			return err
		}
		facts, err := live.JoinQueue(session.Live, live.InitiativeEntry{Label: "Lobo", Type: "npc"}, func() string { return "lobo" })
		if err != nil {
			return err
		}
		_, err = n.snapshots.Record(ctx, n.sessionID, session, facts)
		return err
	})
}

func (n *nestingEffects) ExpireOwnTurnEffects(context.Context, int64) error { return nil }

func (n *nestingEffects) GainsFirstTurnMovement(context.Context, int64) (bool, error) {
	return false, nil
}

func (n *nestingEffects) ConditionsOf(context.Context, int64) ([]string, error) { return nil, nil }

func (n *nestingEffects) ConstitutionOf(context.Context, int64) (int, error) { return 0, nil }

func (n *nestingEffects) StabilizeBleeding(context.Context, int64) error { return nil }

// UM GESTO QUE CHAMA OUTRO GESTO TERMINA, EM VEZ DE ESPERAR O `busy_timeout`.
//
// A rede é o gesto viajar no contexto (`journal.GestureTx`): o `Do` aninhado
// reconhece o gesto aberto e reusa a transação dele. Sem
// isso, a segunda transação pega outra conexão do pool e pede a trava de
// escrita que a primeira segura — e a primeira só solta quando este trabalho
// retornar. É o impasse consigo mesmo da ALE-371.
//
// ESTE CASO FALHA LENTO DE PROPÓSITO, e o banco é de VERDADE por isso: com a
// rede desarmada ele não devolve um erro qualquer na hora, ele PARA pelos 5s do
// `busy_timeout` e volta com `database is locked (5) (SQLITE_BUSY)`. Um dublê
// de transação não tem como imitar essa espera, que é justamente o sintoma que
// alguém vai ver na mesa.
func TestANestedGestureReusesTheOpenTransaction(t *testing.T) {
	database, queries, sessionID := benchWithASession(t)
	gestureTx := journal.NewGestureTx(database)
	snapshots := NewSnapshots(gestureTx)
	effects := &nestingEffects{gestureTx: gestureTx, snapshots: snapshots, sessionID: sessionID}

	stored := live.EmptyRuntimeState()
	stored.Initiative = []live.InitiativeEntry{
		{ID: "a", Label: "Arcanista", Type: "character", CharacterID: live.PtrInt64(14)},
		{ID: "b", Label: "Goblin", Type: "npc"},
	}
	sceneOpenedIn(stored, live.SceneAction)
	storeSessionAsIs(t, database, queries, sessionID, stored)

	store := NewStore(snapshots, gestureTx, func() string { return "id" }, nil, effects, &events.Bus{})

	started := time.Now()
	_, err := store.NextTurn(t.Context(), sessionID)
	elapsed := time.Since(started)

	if err != nil {
		t.Fatalf("o gesto aninhado não terminou depois de %s: %v\n"+
			"a espera é a marca do impasse: o contexto que desce do gesto tem de levá-lo, "+
			"para o `Do` de dentro REUSAR a transação aberta (`journal.GestureTx`)", elapsed, err)
	}
	// O CONTROLE: sem esta contagem, um caminho que nunca chamasse a porta
	// passaria verde sem ter aninhado nada.
	if effects.nested == 0 {
		t.Fatal("o controle falhou: a ficha nunca foi escrita, então nada aninhou")
	}
	if elapsed > time.Second {
		t.Errorf("o gesto levou %s, e o trabalho é de milissegundos — este é o "+
			"tempo de quem esperou a trava, não o de quem reusou a transação", elapsed)
	}
}

// storeSessionAsIs grava a sessão direto na coluna e a gênese dela, como o boot deixa a sessão de antes do diário: a
// montagem do caso, e não um gesto.
func storeSessionAsIs(t *testing.T, database db.Pools, queries *sqlcgen.Queries, sessionID int64, state *live.SessionRuntimeState) {
	t.Helper()
	blob, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("serializar a sessão da montagem: %v", err)
	}
	if err := queries.ResetSessionTracker(t.Context(), sqlcgen.ResetSessionTrackerParams{
		RuntimeState: string(blob), UpdatedAt: "2026-01-01T00:00:00Z", ID: sessionID,
	}); err != nil {
		t.Fatalf("gravar a sessão da montagem: %v", err)
	}
	// Montada de novo por cima de uma gênese, a história recomeça: a de antes não é desta sessão.
	if _, err := database.Writes.Exec(`DELETE FROM facts WHERE sessionId = ?`, sessionID); err != nil {
		t.Fatalf("recomeçar a linha do tempo da sessão da montagem: %v", err)
	}
	if err := NewBoot(journal.NewGestureTx(database)).RecordMissingGeneses(t.Context()); err != nil {
		t.Fatalf("gravar a gênese da sessão da montagem: %v", err)
	}
}

// benchGestureTx é a transação do gesto sobre um banco de bancada vazio, para os casos que guardam a sessão num
// retrato de mentira: o gesto abre e fecha de verdade, e o retrato não passa pelo banco.
func benchGestureTx(t *testing.T) journal.GestureTx {
	t.Helper()
	pools, err := db.OpenPools(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir o banco da bancada: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	return journal.NewGestureTx(pools)
}

// benchWithASession monta um banco de verdade com uma sessão gravável: o
// retrato tem chave estrangeira até o dono, então a linha da mesa precisa da
// campanha, e a campanha precisa da conta.
func benchWithASession(t *testing.T) (db.Pools, *sqlcgen.Queries, int64) {
	t.Helper()
	pools, err := db.OpenPools(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir o banco da bancada: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	queries := sqlcgen.New(pools.Writes)
	now := dbvalue.NowISO()
	owner, err := queries.CreateUser(t.Context(), sqlcgen.CreateUserParams{
		Email: "mestre@t20.local", Passwordhash: "x", Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("criar o dono da mesa: %v", err)
	}
	campaign, err := queries.CreateCampaign(t.Context(), sqlcgen.CreateCampaignParams{
		Ownerid: owner.ID, Name: "A Tormenta", Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("criar a campanha: %v", err)
	}
	session, err := queries.CreateSession(t.Context(), sqlcgen.CreateSessionParams{
		Campaignid: campaign.ID, Sessionnumber: 1, Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("criar a sessão: %v", err)
	}
	return pools, queries, session.ID
}
