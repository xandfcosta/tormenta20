package session

import (
	"context"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/live"
)

// O ABRIR DO PERIGO COMPLEXO (ver GLOSSARY, **perigo complexo aberto**): o que a ficha do catálogo diz, a mesa monta.

func openedComplex(t *testing.T, hazardID, lengthID string) *live.SessionRuntimeState {
	t.Helper()
	st := live.EmptyRuntimeState()
	st.Initiative = []live.InitiativeEntry{{ID: "g", Label: "Guerreiro"}, {ID: "o", Label: "Ogro"}}
	store := storeWithDouble(&snapshotsDouble{stored: st})
	state, err := store.OpenComplexHazard(context.Background(), 7, hazardID, lengthID, threes)
	if err != nil {
		t.Fatalf("abrir %s %s: %v", hazardID, lengthID, err)
	}
	return state
}

func testNamed(st *live.SessionRuntimeState, name string) live.ExtendedTest {
	for _, t := range st.ExtendedTests {
		if t.Name == name {
			return t
		}
	}
	return live.ExtendedTest{}
}

func TestTheCrushingRoomOpensWithItsClockAndItsThreeCounts(t *testing.T) {
	st := openedComplex(t, "sala-esmagadora", "")
	if len(st.HazardClocks) != 1 || st.HazardClocks[0].Rounds != 3 || !strings.Contains(st.HazardClocks[0].Foresees, "10d6") {
		t.Fatalf("a sala abriu o relógio %+v; want 3 rodadas, com o 10d6 da 4ª que a ficha prevê", st.HazardClocks)
	}
	door := testNamed(st, "Derrubar Porta")
	if door.Required != 3 || !door.NoFailureLimit || door.Action != "Derrubar Porta · Força CD 30" || door.Hazard != st.HazardClocks[0].ID {
		t.Errorf("a porta abriu %+v; want 3 sucessos de Força CD 30, sem falha total, no relógio da sala", door)
	}
	walls := testNamed(st, "Segurar Paredes")
	if walls.ClockStep == nil || walls.ClockStep.Every != 2 || walls.ClockStep.Rounds != 1 {
		t.Errorf("as paredes abriram %+v; want +1 rodada a cada 2 sucessos", walls.ClockStep)
	}
}

func TestTheStormRollsItsClockAndSailingTakesRounds(t *testing.T) {
	st := openedComplex(t, "tempestade-em-alto-mar", "")
	clock := st.HazardClocks[0]
	// 1d6+6 com o dado que tira 3.
	if clock.Rounds != 9 || clock.Dice != "1d6+6" || len(clock.Rolls) != 1 {
		t.Fatalf("a tempestade abriu %+v; want 9 rodadas do 1d6+6", clock)
	}
	sail := testNamed(st, "Navegar")
	if sail.ClockStep == nil || sail.ClockStep.Rounds != -1 || !slices.Equal(sail.Accepts, []string{live.ExtendedSuccess}) {
		t.Errorf("o navegar abriu %+v; want −1 rodada por sucesso, e só o sucesso", sail)
	}
}

func TestTheAvalancheCountsEachOneOfTheQueue(t *testing.T) {
	st := openedComplex(t, "avalanche", "")
	run := testNamed(st, "Correr ou Carregar Outro")
	if len(run.Who) != 2 || len(run.Bands) != 3 || !slices.Equal(run.Accepts, []string{live.ExtendedSuccess, live.ExtendedDouble}) {
		t.Errorf("a avalanche abriu %+v; want cada um da fila, as três faixas, e o sucesso e o que conta dois", run)
	}
	if run.Action != "Correr · Atletismo CD 20 ou Carregar Outro · Atletismo CD 25" {
		t.Errorf("as ações da avalanche se escrevem %q", run.Action)
	}
	if st.HazardClocks[0].Rounds != 5 {
		t.Errorf("o relógio da avalanche abriu com %d; want 5", st.HazardClocks[0].Rounds)
	}
}

func TestTheJourneyAsksItsLength(t *testing.T) {
	st := openedComplex(t, "jornada-pelos-ermos", "media")
	march := testNamed(st, "Avançar")
	if march.Required != 5 || march.NoFailureLimit || st.HazardClocks[0].Rounds != 0 || st.HazardClocks[0].Hazard != "Jornada pelos Ermos · média" {
		t.Errorf("a jornada média abriu %+v com o relógio %+v; want 5 sucessos com falha total, e sem relógio", march, st.HazardClocks[0])
	}
	store := storeWithDouble(&snapshotsDouble{stored: live.EmptyRuntimeState()})
	for _, c := range []struct{ hazard, length, says string }{
		{"jornada-pelos-ermos", "", "tamanho"},
		{"sala-esmagadora", "longa", "não tem tamanho"},
		{"fosso-camuflado", "", "não está no catálogo"},
	} {
		if _, err := store.OpenComplexHazard(context.Background(), 7, c.hazard, c.length, threes); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("abrir %q %q devolveu %v; want a recusa que diz %q", c.hazard, c.length, err, c.says)
		}
	}
}
