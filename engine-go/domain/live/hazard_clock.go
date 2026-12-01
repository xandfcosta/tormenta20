package live

import (
	"fmt"
	"slices"
)

// O PERIGO COMPLEXO ABERTO (ver GLOSSARY, **perigo complexo aberto**): o relógio de rodadas e os testes estendidos
// que a ficha monta, abertos juntos. O relógio anda com a rodada da fila — cada rodada nova em cena de ação gasta
// uma (`tickHazardClocks`) — e o mestre o ajusta à mão. A conta que a ficha manda fazer nele (as paredes dão
// rodadas, o navegar tira) é do app; o que acontece quando ele zera, quem diz é o mestre.

// HazardClock é o relógio de um perigo complexo aberto.
type HazardClock struct {
	// ID é o endereço do perigo aberto nos gestos e nos testes dele (`ExtendedTest.Hazard`).
	ID     string  `json:"id"`
	Hazard string  `json:"hazard"`
	ND     float64 `json:"nd"`
	// Objective é o objetivo da ficha, que todos leem; Foresees o que ela prevê, só do mestre.
	Objective string `json:"objective"`
	Foresees  string `json:"foresees,omitempty"`
	// Rounds é o relógio de quando abriu: o número da ficha, ou o dado rolado (Dice, com Rolls); zero num perigo sem
	// relógio (a jornada).
	Rounds int    `json:"rounds"`
	Dice   string `json:"dice,omitempty"`
	Rolls  []int  `json:"rolls,omitempty"`
	// Elapsed são as rodadas da fila que passaram desde que abriu, e Adjust o que o mestre somou ou tirou à mão.
	Elapsed int `json:"elapsed,omitempty"`
	Adjust  int `json:"adjust,omitempty"`
}

// HazardClockByID acha o perigo aberto pelo id, ou nil.
func (st *SessionRuntimeState) HazardClockByID(id string) *HazardClock {
	for i := range st.HazardClocks {
		if st.HazardClocks[i].ID == id {
			return &st.HazardClocks[i]
		}
	}
	return nil
}

// Remaining são as rodadas que faltam: o relógio de quando abriu, mais o que os sucessos dos testes dele dão ou
// tiram, mais o ajuste do mestre, menos as que passaram. Pode ficar negativo: o mestre decide o que isso quer dizer.
//
//	st.HazardClockByID("sala").Remaining(st) // 3
func (c HazardClock) Remaining(st *SessionRuntimeState) int {
	return c.Rounds + c.StepRounds(st) + c.Adjust - c.Elapsed
}

// StepRounds é o que os sucessos dos testes deste perigo fazem com o relógio: +1 a cada 2 das paredes, −1 por
// sucesso do navegar.
func (c HazardClock) StepRounds(st *SessionRuntimeState) int {
	total := 0
	for _, t := range st.ExtendedTests {
		if t.Hazard == c.ID {
			total += t.ClockRounds()
		}
	}
	return total
}

// ComplexCount é uma contagem que o perigo abre: o teste montado pela ficha, e se ele conta cada um da fila — que
// ganha a fila de agora ao abrir.
type ComplexCount struct {
	Test ExtendedTest
	Each bool
}

// OpenComplexHazard abre o perigo complexo: o relógio e os testes que a ficha monta, todos com o id do perigo.
func OpenComplexHazard(st *SessionRuntimeState, clock HazardClock, counts []ComplexCount) error {
	if clock.ID == "" || st.HazardClockByID(clock.ID) != nil {
		return fmt.Errorf("o perigo aberto precisa de um id novo, e veio %q", clock.ID)
	}
	if len(counts) == 0 {
		return fmt.Errorf("%s não tem contagem para abrir", clock.Hazard)
	}
	opened := slices.Clone(st.ExtendedTests)
	for _, c := range counts {
		t := c.Test
		t.Hazard = clock.ID
		if c.Each {
			who, err := queueWho(st)
			if err != nil {
				return fmt.Errorf("%s conta cada um da fila: %w", clock.Hazard, err)
			}
			t.Who = who
		}
		opened = append(opened, t)
	}
	st.ExtendedTests = opened
	st.HazardClocks = append(slices.Clone(st.HazardClocks), clock)
	return nil
}

// AdjustHazardClock soma ao relógio do perigo as rodadas que o mestre diz (+1, −1).
func AdjustHazardClock(st *SessionRuntimeState, id string, rounds int) error {
	if st.HazardClockByID(id) == nil {
		return fmt.Errorf("o perigo %q não está aberto", id)
	}
	clocks := slices.Clone(st.HazardClocks)
	for i := range clocks {
		if clocks[i].ID == id {
			clocks[i].Adjust += rounds
		}
	}
	st.HazardClocks = clocks
	return nil
}

// CloseComplexHazard encerra o perigo aberto, com os testes dele.
func CloseComplexHazard(st *SessionRuntimeState, id string) error {
	if st.HazardClockByID(id) == nil {
		return fmt.Errorf("o perigo %q não está aberto", id)
	}
	st.HazardClocks = slices.DeleteFunc(slices.Clone(st.HazardClocks), func(c HazardClock) bool { return c.ID == id })
	st.ExtendedTests = slices.DeleteFunc(slices.Clone(st.ExtendedTests), func(t ExtendedTest) bool { return t.Hazard == id })
	return nil
}

// tickHazardClocks gasta (ou devolve, ao voltar a vez) uma rodada de cada relógio aberto: é a rodada da fila que
// virou. Só a cena de ação vira rodada (`AdvanceTurn`), e por isso fora dela o relógio fica parado sem trava aqui.
func tickHazardClocks(st *SessionRuntimeState, rounds int) {
	if len(st.HazardClocks) == 0 {
		return
	}
	clocks := slices.Clone(st.HazardClocks)
	for i := range clocks {
		clocks[i].Elapsed += rounds
	}
	st.HazardClocks = clocks
}

// forPlayers são os testes e os relógios como o jogador os vê: o relógio e as contagens, sem o que a ficha prevê —
// as faixas da avalanche e o fim do relógio são do mestre (decisão do dono).
func forPlayers(tests []ExtendedTest, clocks []HazardClock) ([]ExtendedTest, []HazardClock) {
	seen := slices.Clone(tests)
	for i := range seen {
		seen[i].Bands = nil
	}
	shown := slices.Clone(clocks)
	for i := range shown {
		shown[i].Foresees = ""
	}
	return seen, shown
}
