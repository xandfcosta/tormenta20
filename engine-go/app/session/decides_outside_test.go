package session

import (
	"context"
	"slices"
	"testing"
	"time"

	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// O GESTO DECIDE FORA DA TRANSAÇÃO E DECIDE DE NOVO QUANDO A SESSÃO ANDA (ADR 0014 e 0015).
//
// A primeira decisão é interrompida por outro gesto que grava na MESMA sessão. Decidindo dentro da transação, o de
// fora seguraria a trava de escrita e o interruptor esperaria o `busy_timeout` por ela; decidindo fora e sem
// conferir a posição, o de fora gravaria por cima do que o interruptor fez. Os dois têm de pousar.
func TestAGestureDecidesAgainWhenTheSessionMovesMeanwhile(t *testing.T) {
	store, _, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	var seen []int
	after, err := store.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			seen = append(seen, len(s.Initiative))
			if len(seen) == 1 {
				joinsMeanwhile(t, ctx, store, sessionID)
			}
			return live.JoinQueue(s, live.InitiativeEntry{Label: "Urso", Type: "npc"}, func() string { return "urso" })
		})
	if err != nil {
		t.Fatalf("o gesto interrompido: %v", err)
	}

	// A mesa da montagem tem dois; a segunda decisão vê os dois e o Lobo.
	if want := []int{2, 3}; !slices.Equal(seen, want) {
		t.Errorf("o gesto decidiu sobre filas de %v combatentes, e devia decidir sobre %v", seen, want)
	}
	var labels []string
	for _, entry := range after.Initiative {
		labels = append(labels, entry.Label)
	}
	for _, want := range []string{"Kael", "Ogro", "Lobo", "Urso"} {
		if !slices.Contains(labels, want) {
			t.Errorf("a fila ficou %v, e falta %s", labels, want)
		}
	}
}

// joinsMeanwhile põe o Lobo na fila de outro pedido, no meio da decisão de um gesto, e reprova se ele tiver de esperar:
// a decisão que segura a transação faz todo outro escritor da mesa esperar por ela.
func joinsMeanwhile(t *testing.T, ctx context.Context, store *Store, sessionID int64) {
	t.Helper()
	joined := make(chan error, 1)
	go func() {
		_, err := store.AddInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Lobo", Type: "npc"})
		joined <- err
	}()
	select {
	case err := <-joined:
		if err != nil {
			t.Errorf("o gesto que entrou no meio da decisão foi recusado: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Error("o gesto que entrou no meio da decisão ficou esperando: ela segura a transação ou a trava da sessão")
	}
}

// movingSheets são as fichas de um giro em que outro gesto entra no meio da decisão, e em que a primeira gravação
// acha a ficha já mudada.
type movingSheets struct {
	turnEffectsDouble
	meanwhile func()
	opened    int
	recorded  int
}

func (m *movingSheets) OpenSheets() live.GestureSheets {
	m.opened++
	return m
}

func (m *movingSheets) ExpireTurnEffects(ctx context.Context, charID int64) error {
	if m.opened == 1 && len(m.expired) == 0 {
		m.meanwhile()
	}
	return m.turnEffectsDouble.ExpireTurnEffects(ctx, charID)
}

func (m *movingSheets) Record(context.Context) error {
	m.recorded++
	if m.recorded == 1 {
		return journal.ErrTimelineMoved
	}
	return nil
}

// A VEZ TAMBÉM DECIDE FORA, com as fichas dela: o gesto que entra no meio não espera, e a ficha que andou manda
// refazer a decisão inteira sobre fichas abertas de novo.
func TestTheTurnDecidesAgainWhenASheetMovesMeanwhile(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	gestureTx := journal.NewGestureTx(database)
	sheets := &movingSheets{}
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "lobo" }, noSheets{}, sheets, &events.Bus{})
	sheets.meanwhile = func() { joinsMeanwhile(t, ctx, store, sessionID) }

	after, err := store.NextTurn(ctx, sessionID)
	if err != nil {
		t.Fatalf("passar a vez: %v", err)
	}
	// A vez era do Ogro, o último da fila de dois: quem decidiu antes do Lobo entrar daria a vez ao Kael.
	if entry := after.EntryOnTurn(); entry == nil || entry.Label != "Lobo" {
		t.Errorf("a vez foi para %+v, e devia ir para o Lobo, que entrou no meio da decisão", entry)
	}
	if sheets.opened < 2 {
		t.Errorf("as fichas foram abertas %d vez: a decisão refeita usou a ficha que já tinha andado", sheets.opened)
	}
}

// strikingSheets é a ficha que leva a pancada, com outro gesto entrando no meio da decisão.
type strikingSheets struct {
	turnEffectsDouble
	meanwhile func()
	struck    int
}

func (k *strikingSheets) OpenSheets() live.GestureSheets { return k }

func (k *strikingSheets) ShiftVitals(context.Context, int64, *int64, *int64, int64) (*int64, *int64, error) {
	k.struck++
	if k.struck == 1 {
		k.meanwhile()
	}
	return live.PtrInt64(11), live.PtrInt64(4), nil
}

// A PANCADA NUMA FICHA DA FILA DECIDE FORA, e a sessão que andou no meio a refaz: a linha espelhada é a da fila nova.
func TestAStrikeDecidesAgainWhenTheSessionMovesMeanwhile(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	gestureTx := journal.NewGestureTx(database)
	sheets := &strikingSheets{}
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "lobo" }, noSheets{}, sheets, &events.Bus{})
	sheets.meanwhile = func() { joinsMeanwhile(t, ctx, store, sessionID) }

	after, err := store.DeltaVitals(ctx, sessionID, "a", live.PtrInt64(-3), nil, 0)
	if err != nil {
		t.Fatalf("ferir o Kael: %v", err)
	}
	if sheets.struck != 2 {
		t.Errorf("a pancada se decidiu %d vezes; queria duas, a segunda sobre a fila com o Lobo", sheets.struck)
	}
	kael := after.Initiative[live.FindEntryIndex(after, "a")]
	if len(after.Initiative) != 3 || live.DerefOr(kael.HpCurrent, 0) != 11 {
		t.Errorf("a fila ficou com %d e o Kael com %d PV; queria os três, e ele com os 11 da ficha",
			len(after.Initiative), live.DerefOr(kael.HpCurrent, 0))
	}
}
