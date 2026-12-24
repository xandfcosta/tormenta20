package session

import (
	"context"
	"slices"
	"testing"
	"time"

	"t20engine/app/character"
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

// joinsMeanwhile põe o Lobo na fila de outro pedido, no meio da decisão de um gesto.
func joinsMeanwhile(t *testing.T, ctx context.Context, store *Store, sessionID int64) {
	t.Helper()
	landsMeanwhile(t, "o Lobo", func() error {
		_, err := store.JoinQueue(ctx, sessionID, live.InitiativeEntry{Label: "Lobo", Type: "npc"})
		return err
	})
}

// landsMeanwhile roda `gesture` de outro pedido no meio da decisão de um gesto, e reprova se ele tiver de esperar: a
// decisão que segura a transação faz todo outro escritor da mesa esperar por ela.
func landsMeanwhile(t *testing.T, what string, gesture func() error) {
	t.Helper()
	landed := make(chan error, 1)
	go func() { landed <- gesture() }()
	select {
	case err := <-landed:
		if err != nil {
			t.Errorf("%s, no meio da decisão, foi recusado: %v", what, err)
		}
	case <-time.After(2 * time.Second):
		t.Errorf("%s, no meio da decisão, ficou esperando: ela segura a transação ou a trava da sessão", what)
	}
}

// QUEM GIRA A VEZ TAMBÉM DECIDE FORA: o gesto que entra no meio não espera, e a vez se decide de novo sobre a fila que
// ele deixou.
func TestTheTurnDecidesAgainWhenTheSessionMovesMeanwhile(t *testing.T) {
	store, _, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)

	decided := 0
	after, err := store.turnGesture(ctx, sessionID, func(d *draftDecisions, _ *character.OpenSheets) error {
		if decided++; decided == 1 {
			joinsMeanwhile(t, ctx, store, sessionID)
		}
		return d.take(live.PassTurn(d.draft))
	})
	if err != nil {
		t.Fatalf("passar a vez: %v", err)
	}
	// A vez era do Ogro, o último da fila de dois: quem decidiu antes do Lobo entrar daria a vez ao Kael.
	if entry := after.EntryOnTurn(); entry == nil || entry.Label != "Lobo" {
		t.Errorf("a vez foi para %+v, e devia ir para o Lobo, que entrou no meio da decisão", entry)
	}
}

// A PANCADA NUMA FICHA DA FILA DECIDE DE NOVO QUANDO A FICHA ANDA, sobre a ficha aberta outra vez: a outra pancada,
// que entrou no meio, não se perde. Ela só mexe na ficha, e a sessão não ganha fato nenhum que a denuncie.
func TestAStrikeDecidesAgainWhenTheSheetMovesMeanwhile(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	gestureTx := journal.NewGestureTx(database)
	full := kaelNow(t, gestureTx).HpCurrent

	var seen []int64
	_, err := store.decideWithSheets(ctx, sessionID, events.VitalsChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			_, dto, err := sheets.Sheet(ctx, kaelID)
			if err != nil {
				return nil, err
			}
			seen = append(seen, dto.HpCurrent)
			if len(seen) == 1 {
				landsMeanwhile(t, "a pancada", func() error {
					_, err := store.DeltaVitals(ctx, sessionID, "a", live.PtrInt64(-2), nil, 0)
					return err
				})
			}
			return shiftsTheEntry(ctx, s, sheets, "a", live.PtrInt64(-3), nil, 0)
		})
	if err != nil {
		t.Fatalf("ferir o Kael: %v", err)
	}
	if want := []int64{full, full - 2}; !slices.Equal(seen, want) {
		t.Errorf("a pancada se decidiu sobre %v PV, e devia ser sobre %v", seen, want)
	}
	if now := kaelNow(t, gestureTx).HpCurrent; now != full-5 {
		t.Errorf("o Kael ficou com %d de %d PV; as duas pancadas tiram 5", now, full)
	}
}

// A PANCADA TAMBÉM SE REFAZ QUANDO A SESSÃO ANDA, mesmo sem fato da sessão a gravar: o PV mora na ficha.
func TestAStrikeDecidesAgainWhenTheSessionMovesMeanwhile(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	gestureTx := journal.NewGestureTx(database)
	full := kaelNow(t, gestureTx).HpCurrent

	struck := 0
	after, err := store.decideWithSheets(ctx, sessionID, events.VitalsChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			if struck++; struck == 1 {
				joinsMeanwhile(t, ctx, store, sessionID)
			}
			return shiftsTheEntry(ctx, s, sheets, "a", live.PtrInt64(-3), nil, 0)
		})
	if err != nil {
		t.Fatalf("ferir o Kael: %v", err)
	}
	if struck != 2 {
		t.Errorf("a pancada se decidiu %d vezes; queria duas, a segunda sobre a fila com o Lobo", struck)
	}
	kael := after.Initiative[live.FindEntryIndex(after, "a")]
	if len(after.Initiative) != 3 || kael.HpCurrent != nil {
		t.Errorf("a fila ficou com %d e o Kael com %v PV; queria os três, e ele sem PV na linha",
			len(after.Initiative), kael.HpCurrent)
	}
	if now := kaelNow(t, gestureTx).HpCurrent; now != full-3 {
		t.Errorf("o Kael ficou com %d de %d PV: a pancada refeita caiu uma vez só", now, full)
	}
}
