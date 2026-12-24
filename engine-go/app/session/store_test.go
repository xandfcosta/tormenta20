package session

import (
	"context"
	"errors"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
)

// snapshotsDouble é o retrato de mentira: ele guarda uma mesa e pode recusar a
// gravação, que é o caso que importa aqui.
type snapshotsDouble struct {
	stored     *live.SessionRuntimeState
	refuse     error
	mutations  int
	readsAsked int
}

func (d *snapshotsDouble) Read(context.Context, int64) (*live.SessionRuntimeState, error) {
	d.readsAsked++
	return live.CloneState(d.stored), nil
}

func (d *snapshotsDouble) Load(context.Context, int64) (*RebuiltSession, error) {
	return &RebuiltSession{Live: live.DetachedState(d.stored)}, nil
}

// Record aplica sobre uma CÓPIA, como o retrato de verdade: o que o gesto escreve só vira mesa depois de gravado.
// Sem fato, não grava, como ele.
func (d *snapshotsDouble) Record(_ context.Context, _ int64, decidedOn *RebuiltSession,
	facts []live.SessionFact) (*live.SessionRuntimeState, error) {
	draft := live.DetachedState(decidedOn.Live)
	if len(facts) == 0 {
		return draft, nil
	}
	d.mutations++
	if err := live.AppliedTo(draft)(facts, nil); err != nil {
		return nil, err
	}
	if d.refuse != nil {
		return nil, d.refuse
	}
	d.stored = draft
	return live.DetachedState(draft), nil
}

// stateOf lê a mesa e FALHA ALTO quando a leitura é recusada.
func stateOf(t *testing.T, store *Store, sessionID int64) *live.SessionRuntimeState {
	t.Helper()
	state, err := store.State(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("ler a mesa da sessão %d: %v", sessionID, err)
	}
	return state
}

// storeWithDouble é o store sobre o retrato de mentira: o gesto abre e fecha de verdade, num banco de bancada,
// e a sessão mora no dublê.
func storeWithDouble(t *testing.T, d *snapshotsDouble) *Store {
	t.Helper()
	return NewStore(d, benchGestureTx(t), func() string { return "id" }, &turnEffectsDouble{}, &events.Bus{})
}

// A GRAVAÇÃO QUE FALHA RECUSA O COMANDO E NÃO DEIXA RASTRO NA MESA.
//
// O caso é de DECISÃO: o que se prende é o ramo em volta da gravação. Com a
// gravação saindo depois — como era antes da ALE-371 —, a linha entrava na fila
// que a mesa lê e o disco a recusava em silêncio.
func TestAWriteThatFailsRefusesTheCommandAndLeavesTheTableAsItWas(t *testing.T) {
	double := &snapshotsDouble{stored: live.EmptyRuntimeState()}
	store := storeWithDouble(t, double)

	// O CONTROLE: com o retrato aceitando, a mesma chamada entra na fila.
	if _, err := store.AddInitiativeEntry(context.Background(), 7, live.InitiativeEntry{Label: "Ogro", Type: "npc"}); err != nil {
		t.Fatalf("o controle falhou: %v", err)
	}
	if len(stateOf(t, store, 7).Initiative) != 1 {
		t.Fatalf("o controle falhou: o ogro não entrou na fila")
	}

	double.refuse = errors.New("o disco encheu")
	_, err := store.AddInitiativeEntry(context.Background(), 7, live.InitiativeEntry{Label: "Goblin", Type: "npc"})
	if err == nil {
		t.Fatal("a gravação falhou e o comando passou")
	}
	if !errors.Is(err, double.refuse) {
		t.Errorf("a recusa perdeu a causa pelo caminho: %v", err)
	}
	queue := stateOf(t, store, 7).Initiative
	if len(queue) != 1 || queue[0].Label != "Ogro" {
		t.Errorf("a fila que a mesa lê ficou %+v, e o goblin nunca foi gravado", queue)
	}
}

// A MUTAÇÃO PARTE DO QUE ESTÁ GRAVADO, e não do cache: quem responde "como está
// a mesa agora" para uma mudança é o retrato.
func TestEveryMutationStartsFromTheStoredTable(t *testing.T) {
	double := &snapshotsDouble{stored: live.EmptyRuntimeState()}
	store := storeWithDouble(t, double)

	for range 3 {
		if _, err := store.AddInitiativeEntry(context.Background(), 7, live.InitiativeEntry{Label: "NPC", Type: "npc"}); err != nil {
			t.Fatalf("pôr na fila: %v", err)
		}
	}
	if double.mutations != 3 {
		t.Errorf("três comandos deram %d gravações", double.mutations)
	}
	if len(double.stored.Initiative) != 3 {
		t.Errorf("o retrato gravado tem %d linhas, e os três comandos entraram nele",
			len(double.stored.Initiative))
	}
}

// restartsIn recomeça o combate sem mapa ao lado.
func restartsIn(ctx context.Context, store *Store, sessionID int64) (*live.SessionRuntimeState, error) {
	return store.RestartCombat(ctx, sessionID, func(*live.SessionRuntimeState) (Beside, error) {
		return func(context.Context) error { return nil }, nil
	})
}
