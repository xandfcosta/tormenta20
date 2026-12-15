package live

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// A LINHA DO TEMPO DA FILA REFAZ A SESSÃO QUE OS GESTOS DEIXARAM.
//
// A sessão começa no meio da rodada 2, com alguém na vez — o que já existia
// antes do diário, e que só a gênese conhece. Cada gesto decide o fato contra o
// estado da hora, o fato muda o estado, e a linha do tempo atravessa o JSON
// como atravessaria o banco. Refeita desde a gênese, ela tem de dar a mesma
// sessão, byte a byte.
func TestTheQueueFactsReplayToTheSessionTheGesturesLeft(t *testing.T) {
	before := EmptyRuntimeState()
	before.Initiative = []InitiativeEntry{
		{ID: "a", Label: "Kael", Initiative: 18, Type: "character", CharacterID: PtrInt64(1)},
		{ID: "b", Label: "Ogro", Initiative: 12, Type: "npc"},
	}
	must(appliedTo(before)(StartScene(before, SceneAction)))
	before.Round, before.TurnIndex = 2, 1

	session := CloneState(before)
	timeline := []SessionFact{SessionGenesis{State: *CloneState(before)}}
	record := func(facts []SessionFact, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("decidir o fato: %v", err)
		}
		for _, fact := range facts {
			if err := ApplySessionFact(session, fact); err != nil {
				t.Fatalf("aplicar o fato %s: %v", fact.FactKind(), err)
			}
		}
		timeline = append(timeline, facts...)
	}
	drawn := 0
	newID := func() string { drawn++; return fmt.Sprintf("sorteado-%d", drawn) }

	record(JoinQueue(session, InitiativeEntry{Label: "Ogro", Initiative: 15, Type: "npc"}, newID))
	record(JoinQueueAsCharacter(session, InitiativeEntry{Label: "Kael", Initiative: 9, Type: "character", CharacterID: PtrInt64(1)}, newID))
	record(JoinQueueAsCharacter(session, InitiativeEntry{Label: "Lin", Initiative: 11, Type: "character", CharacterID: PtrInt64(2)}, newID))
	hp := int64(3)
	record(PatchEntry(session, "b", EntryPatch{HpCurrent: &hp}))
	record(LeaveQueue(session, "a"))

	// O CONTROLE: sem as decisões acontecerem, a comparação abaixo passaria
	// com uma linha do tempo que não testou nada.
	var labels []string
	for _, entry := range session.Initiative {
		labels = append(labels, entry.Label)
	}
	if got := strings.Join(labels, ", "); got != "Ogro 2, Ogro, Lin" {
		t.Fatalf("a fila depois dos gestos é %q, e o roteiro espera %q: o segundo Ogro ganha número, "+
			"o Kael rerrolado sai da fila depois", got, "Ogro 2, Ogro, Lin")
	}

	var decoded []SessionFact
	for _, fact := range timeline {
		payload, err := json.Marshal(fact)
		if err != nil {
			t.Fatalf("serializar o fato %s: %v", fact.FactKind(), err)
		}
		back, err := DecodeSessionFact(fact.FactKind(), payload)
		if err != nil {
			t.Fatalf("ler de volta o fato %s (%s): %v", fact.FactKind(), payload, err)
		}
		decoded = append(decoded, back)
	}
	replayed, err := ReplaySession(decoded)
	if err != nil {
		t.Fatalf("refazer a linha do tempo: %v", err)
	}
	want, _ := json.Marshal(session)
	got, _ := json.Marshal(replayed)
	if string(got) != string(want) {
		t.Errorf("a linha do tempo refeita não dá a sessão que os gestos deixaram\nrefeita:  %s\ngravada:  %s", got, want)
	}
}

// Sem a gênese, a linha do tempo não diz de onde partiu: refazê-la a partir de
// uma sessão vazia daria um estado que nunca existiu.
func TestATimelineThatDoesNotStartAtTheGenesisIsRefused(t *testing.T) {
	_, err := ReplaySession([]SessionFact{EntryLeft{EntryID: "a"}})
	if err == nil {
		t.Fatal("refazer uma linha do tempo que começa em entry-left deveria ser recusado: falta a gênese")
	}
}

func TestAnUnknownFactKindIsRefusedByName(t *testing.T) {
	_, err := DecodeSessionFact("entry-exploded", []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "entry-exploded") {
		t.Fatalf("o kind desconhecido tem de ser recusado com o nome dele, e veio %v", err)
	}
}

// O Seq é a ordem de ENTREGA, e não do jogo: gravado, ele entraria em toda
// gênese, e a linha do tempo guardaria um número que só vale para o processo
// que o carimbou.
func TestTheDeliveryOrderStaysOutOfTheStoredSession(t *testing.T) {
	st := EmptyRuntimeState()
	st.Seq = 7
	stored, _ := json.Marshal(SessionGenesis{State: *st})
	if strings.Contains(string(stored), "Seq") || strings.Contains(string(stored), ":7") {
		t.Errorf("a gênese gravou a ordem de entrega: %s", stored)
	}
}

// must é a montagem que não pode falhar: a regra decide sobre o mesmo estado em que o fato se aplica, então a recusa
// é defeito dela, e o pânico diz qual.
func must(err error) {
	if err != nil {
		panic(err)
	}
}
