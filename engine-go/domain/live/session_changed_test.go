package live

import (
	"encoding/json"
	"testing"
)

func richSession() *SessionRuntimeState {
	st := EmptyRuntimeState()
	st.Initiative = []InitiativeEntry{
		{ID: "a", Label: "Kael", Initiative: 18, Type: "character", CharacterID: PtrInt64(1)},
		{ID: "b", Label: "Ogro", Initiative: 12, Type: "npc"},
	}
	StartScene(st, SceneAction)
	st.Round, st.TurnIndex = 1, 0
	st.HazardClocks = []HazardClock{{ID: "h", Elapsed: 1}}
	return st
}

func sameSession(t *testing.T, got, want *SessionRuntimeState) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Errorf("o fato não refez o depois do gesto:\nrefeito: %s\ndepois:  %s", g, w)
	}
}

// O fato do resultado, aplicado ao antes, dá o depois — inclusive quando o gesto muda a cena POR DENTRO, que é
// onde uma cópia rasa dividiria o ponteiro com o antes e o fato sairia vazio.
func TestTheResultFactTakesTheSessionFromBeforeToAfter(t *testing.T) {
	gestures := map[string]func(*SessionRuntimeState){
		"cena por dentro":      func(s *SessionRuntimeState) { s.Scene.MovementLeft = false },
		"parte que some":       func(s *SessionRuntimeState) { s.HazardClocks = nil },
		"parte que aparece":    func(s *SessionRuntimeState) { s.ExtendedSeq = 3 },
		"fim da cena":          func(s *SessionRuntimeState) { s.Scene = nil },
		"linha da fila mexida": func(s *SessionRuntimeState) { s.Initiative[1].HpCurrent = PtrInt64(4) },
	}
	for name, gesture := range gestures {
		t.Run(name, func(t *testing.T) {
			before := richSession()
			after := DetachedState(before)
			gesture(after)
			fact, changed, err := DiffSession(name, before, after)
			if err != nil || !changed {
				t.Fatalf("o gesto mudou a sessão e o fato saiu changed=%v, err=%v", changed, err)
			}
			if err := ApplySessionFact(before, fact); err != nil {
				t.Fatal(err)
			}
			sameSession(t, before, after)
		})
	}
}

func TestAGestureThatChangesNothingHasNoFact(t *testing.T) {
	before := richSession()
	if _, changed, err := DiffSession("nada", before, DetachedState(before)); changed || err != nil {
		t.Errorf("a sessão não mudou, e o fato saiu changed=%v, err=%v", changed, err)
	}
}

// O fato só carrega o que mudou: o resto da sessão não se repete em cada linha do diário.
func TestTheResultFactCarriesOnlyThePartsThatChanged(t *testing.T) {
	before := richSession()
	after := DetachedState(before)
	after.Round = 2
	fact, _, _ := DiffSession("rodada", before, after)
	if len(fact.Parts) != 1 || string(fact.Parts["round"]) != "2" {
		t.Errorf("a rodada mudou sozinha, e o fato levou %v", fact.Parts)
	}
}
