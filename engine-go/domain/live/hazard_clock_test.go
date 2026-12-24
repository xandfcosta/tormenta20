package live

import (
	"encoding/json"
	"strings"
	"testing"
)

// O PERIGO COMPLEXO ABERTO (ver GLOSSARY): o relógio anda com a rodada da fila e com a conta que a ficha manda, e o
// que a ficha prevê é só do mestre.

func openRoom(t *testing.T, st *SessionRuntimeState) {
	t.Helper()
	clock := HazardClock{ID: "sala", Hazard: "Sala Esmagadora", ND: 9, Objective: "Abrir a porta.", Foresees: "Na 4ª rodada, 10d6.", Rounds: 3}
	tests := []ComplexCount{
		{Test: ExtendedTest{ID: "porta", Name: "Derrubar Porta", Required: 3, NoFailureLimit: true}},
		{Test: ExtendedTest{ID: "paredes", Name: "Segurar Paredes", NoFailureLimit: true, ClockStep: &ExtendedClockStep{Every: 2, Rounds: 1}}},
	}
	if err := AppliedTo(st)(OpenComplexHazard(st, clock, tests)); err != nil {
		t.Fatal(err)
	}
}

func TestTheClockCountsTheQueueRoundsAndWhatTheWallsGive(t *testing.T) {
	st := EmptyRuntimeState()
	st.Scene = &Scene{Kind: SceneAction}
	st.Initiative = []InitiativeEntry{{ID: "a", Label: "Anão"}, {ID: "o", Label: "Ogro"}}
	st.TurnIndex, st.Round = 0, 1
	openRoom(t, st)
	clock := func() int { return st.OpenTallies()[0].Remaining }
	if clock() != 3 {
		t.Fatalf("a sala abre com %d rodadas; want 3", clock())
	}
	// SEGURAR PAREDES: cada dois sucessos dão mais uma rodada; um só, nada.
	markOn(t, st, "paredes", "", ExtendedSuccess)
	if clock() != 3 {
		t.Errorf("um sucesso nas paredes deixou o relógio em %d; want 3", clock())
	}
	markOn(t, st, "paredes", "", ExtendedSuccess)
	if clock() != 4 {
		t.Errorf("dois sucessos nas paredes deixaram o relógio em %d; want 4", clock())
	}
	// A RODADA DA FILA virando gasta uma; voltar a vez através da virada a devolve.
	must(AppliedTo(st)(PassTurn(st)))
	must(AppliedTo(st)(PassTurn(st)))
	if st.Round != 2 || clock() != 3 {
		t.Fatalf("na rodada %d o relógio está em %d; want 3 na rodada 2", st.Round, clock())
	}
	must(AppliedTo(st)(TakeTurnBack(st)))
	if clock() != 4 {
		t.Errorf("voltar a vez para a rodada 1 deixou o relógio em %d; want 4", clock())
	}
	// O AJUSTE DO MESTRE.
	if err := AppliedTo(st)(AdjustHazardClock(st, "sala", -1)); err != nil || clock() != 3 {
		t.Errorf("tirar uma rodada à mão deu %v e %d; want 3", err, clock())
	}
	// A PORTA não tem falha total: o livro só conta os três sucessos.
	markOn(t, st, "porta", "", ExtendedFailure, ExtendedFailure, ExtendedFailure, ExtendedFailure)
	if got := st.ExtendedTestByID("porta").TallyOf(""); got.Outcome != "" {
		t.Errorf("quatro falhas na porta deram o desfecho %q; want nenhum, o livro não fecha a porta por falha", got.Outcome)
	}
}

func TestTheClockStandsStillOutsideTheActionScene(t *testing.T) {
	st := EmptyRuntimeState()
	st.Scene = &Scene{Kind: SceneExploration}
	st.Initiative = []InitiativeEntry{{ID: "a", Label: "Anão"}}
	st.TurnIndex, st.Round = 0, 1
	openRoom(t, st)
	must(AppliedTo(st)(PassTurn(st)))
	if got := st.OpenTallies()[0].Remaining; got != 3 {
		t.Errorf("fora de cena de ação a vez passou e o relógio foi a %d; want 3, só à mão", got)
	}
}

func TestTheAvalancheCountsEachOneAndForeseesTheZone(t *testing.T) {
	st := EmptyRuntimeState()
	st.Initiative = []InitiativeEntry{{ID: "g", Label: "Guerreiro"}, {ID: "o", Label: "Ogro"}}
	bands := []ExtendedBand{{UpTo: 2, Says: "16d6 e soterrado"}, {UpTo: 4, Says: "8d6"}, {Says: "ileso"}}
	run := ExtendedTest{ID: "correr", Name: "Correr ou Carregar Outro", NoFailureLimit: true,
		Accepts: []string{ExtendedSuccess, ExtendedDouble}, Bands: bands}
	if err := AppliedTo(st)(OpenComplexHazard(st, HazardClock{ID: "av", Hazard: "Avalanche", Rounds: 5, Foresees: "No fim da 5ª rodada."}, []ComplexCount{{Test: run, Each: true}})); err != nil {
		t.Fatal(err)
	}
	if who := st.ExtendedTestByID("correr").Who; len(who) != 2 {
		t.Fatalf("a avalanche conta %+v; want cada um da fila de agora", who)
	}
	markOn(t, st, "correr", "g", ExtendedDouble, ExtendedSuccess)
	test := *st.ExtendedTestByID("correr")
	if got := test.BandOf(test.TallyOf("g").Successes); got != "8d6" {
		t.Errorf("três sucessos do Guerreiro preveem %q; want 8d6, a zona de deslizamento", got)
	}
	if got := test.BandOf(test.TallyOf("o").Successes); got != "16d6 e soterrado" {
		t.Errorf("nenhum sucesso do Ogro prevê %q; want 16d6 e soterrado", got)
	}
	if err := AppliedTo(st)(MarkExtendedTest(st, "correr", "g", ExtendedFailure)); err == nil || !strings.Contains(err.Error(), "não conta") {
		t.Errorf("a falha na avalanche devolveu %v; want a recusa: a avalanche não conta falha", err)
	}
	// O QUE A FICHA PREVÊ é do mestre: o jogador vê o relógio e as contagens, sem as faixas e sem o fim.
	for _, inScene := range []bool{true, false} {
		if inScene {
			st.Scene = &Scene{Kind: SceneAction}
		} else {
			st.Scene = nil
		}
		seen := redactForViewer(st, nil)
		if len(seen.ExtendedTests) != 1 || seen.ExtendedTests[0].Bands != nil || len(seen.HazardClocks) != 1 || seen.HazardClocks[0].Foresees != "" {
			t.Errorf("em cena %v o jogador recebeu %+v e %+v; want as contagens e o relógio, sem o que a ficha prevê",
				inScene, seen.ExtendedTests, seen.HazardClocks)
		}
	}
	if st.ExtendedTestByID("correr").Bands == nil || st.HazardClockByID("av").Foresees == "" {
		t.Error("redigir para o jogador apagou o que o mestre vê")
	}
}

func TestUndoTakesTheLastMarkOfAnyTestAndCloseTakesTheHazardWithItsTests(t *testing.T) {
	st := EmptyRuntimeState()
	openRoom(t, st)
	if err := AppliedTo(st)(OpenExtendedTest(st, "ritual", "Ritual", 7, false)); err != nil {
		t.Fatal(err)
	}
	markOn(t, st, "porta", "", ExtendedSuccess)
	markOn(t, st, "ritual", "", ExtendedSuccess)
	markOn(t, st, "porta", "", ExtendedSuccess)
	if err := AppliedTo(st)(UndoExtendedMark(st)); err != nil {
		t.Fatal(err)
	}
	if porta, ritual := st.ExtendedTestByID("porta").TallyOf(""), st.ExtendedTestByID("ritual").TallyOf(""); porta.Successes != 1 || ritual.Successes != 1 {
		t.Errorf("desfazer deixou a porta com %d e o ritual com %d; want a última marca, a da porta, tirada", porta.Successes, ritual.Successes)
	}
	if err := AppliedTo(st)(CloseComplexHazard(st, "sala")); err != nil {
		t.Fatal(err)
	}
	if len(st.HazardClocks) != 0 || len(st.ExtendedTests) != 1 || st.ExtendedTests[0].ID != "ritual" {
		t.Errorf("encerrar a sala deixou %+v e %+v; want só o ritual aberto", st.HazardClocks, st.ExtendedTests)
	}
}

// A SESSÃO GRAVADA ANTES DA LISTA guardava um teste só, em `extendedTest`: ele entra na lista, e as marcas dele
// continuam desfazíveis.
func TestTheTestSavedBeforeTheListJoinsIt(t *testing.T) {
	var st SessionRuntimeState
	saved := `{"initiative":[],"round":0,"turnIndex":-1,"extendedTest":{"name":"Jornada","required":5,"marks":[{"kind":"sucesso"}]}}`
	if err := json.Unmarshal([]byte(saved), &st); err != nil {
		t.Fatal(err)
	}
	st.AdoptLegacyExtendedTest()
	if len(st.ExtendedTests) != 1 || st.ExtendedTests[0].Name != "Jornada" || st.ExtendedTests[0].ID == "" || st.LegacyExtendedTest != nil {
		t.Fatalf("o teste de antes ficou %+v (e o campo antigo %+v); want a Jornada na lista, com id", st.ExtendedTests, st.LegacyExtendedTest)
	}
	if err := AppliedTo(&st)(UndoExtendedMark(&st)); err != nil || st.ExtendedTests[0].TallyOf("").Successes != 0 {
		t.Errorf("desfazer a marca de antes deu %v; want o sucesso dela tirado", err)
	}
}
