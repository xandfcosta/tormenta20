package session

import (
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
	started := time.Now()
	after, err := store.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			seen = append(seen, len(s.Initiative))
			if len(seen) == 1 {
				interrupted := make(chan error, 1)
				go func() {
					_, err := store.AddInitiativeEntry(ctx, sessionID, live.InitiativeEntry{Label: "Lobo", Type: "npc"})
					interrupted <- err
				}()
				select {
				case err := <-interrupted:
					if err != nil {
						t.Errorf("o gesto que entrou no meio da decisão foi recusado: %v", err)
					}
				case <-time.After(2 * time.Second):
					t.Errorf("o gesto que entrou no meio da decisão ficou esperando: a decisão segura a transação "+
						"ou a trava da sessão (%s)", time.Since(started))
				}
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
