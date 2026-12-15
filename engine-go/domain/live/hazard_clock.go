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

// OpenTally é o que está aberto na mesa, uma faixa cada: um perigo complexo com os testes dele, ou um teste avulso.
// É a leitura que a tela desenha, e por isso a conta do relógio mora aqui, e não nela.
type OpenTally struct {
	// Clock é o relógio do perigo, nil no avulso; Remaining as rodadas que faltam nele.
	Clock     *HazardClock
	Remaining int
	Tests     []ExtendedTest
}

// OpenTallies são os abertos: os perigos primeiro, cada um com os testes dele e as rodadas que faltam, e os avulsos
// depois. As rodadas que faltam são o relógio de quando abriu, mais o que os sucessos dos testes dele dão ou tiram
// (+1 a cada 2 das paredes, −1 por sucesso do navegar), mais o ajuste do mestre, menos as que passaram. Podem ficar
// negativas: o mestre decide o que isso quer dizer.
//
//	st.OpenTallies()[0].Remaining // 3
func (st *SessionRuntimeState) OpenTallies() []OpenTally {
	var open []OpenTally
	for _, c := range st.HazardClocks {
		item := OpenTally{Clock: &c, Remaining: c.Rounds + c.Adjust - c.Elapsed}
		for _, t := range st.ExtendedTests {
			if t.Hazard == c.ID {
				item.Tests = append(item.Tests, t)
				item.Remaining += t.ClockRounds()
			}
		}
		open = append(open, item)
	}
	for _, t := range st.ExtendedTests {
		if t.Hazard == "" {
			open = append(open, OpenTally{Tests: []ExtendedTest{t}})
		}
	}
	return open
}

// Ticks diz se o aberto tem relógio a mostrar: o avulso e a jornada não têm.
func (o OpenTally) Ticks() bool {
	return o.Clock != nil && (o.Clock.Rounds != 0 || o.Clock.Dice != "")
}

// Title é o nome do aberto: o perigo, ou o teste avulso.
func (o OpenTally) Title() string {
	if o.Clock != nil {
		return o.Clock.Hazard
	}
	return o.Tests[0].Name
}

// ComplexCount é uma contagem que o perigo abre: o teste montado pela ficha, e se ele conta cada um da fila — que
// ganha a fila de agora ao abrir.
type ComplexCount struct {
	Test ExtendedTest
	Each bool
}

// OpenComplexHazard decide o perigo complexo que se abre: o relógio e os testes que a ficha monta, todos com o id do
// perigo, e a fila de agora na contagem de cada um.
//
// Fato: `ComplexHazardOpened`.
func OpenComplexHazard(st *SessionRuntimeState, clock HazardClock, counts []ComplexCount) ([]SessionFact, error) {
	if clock.ID == "" || st.HazardClockByID(clock.ID) != nil {
		return nil, fmt.Errorf("o perigo aberto precisa de um id novo, e veio %q", clock.ID)
	}
	if len(counts) == 0 {
		return nil, fmt.Errorf("%s não tem contagem para abrir", clock.Hazard)
	}
	tests := make([]ExtendedTest, 0, len(counts))
	for _, c := range counts {
		t := c.Test
		t.Hazard = clock.ID
		if c.Each {
			who, err := queueWho(st)
			if err != nil {
				return nil, fmt.Errorf("%s conta cada um da fila: %w", clock.Hazard, err)
			}
			t.Who = who
		}
		tests = append(tests, t)
	}
	return []SessionFact{ComplexHazardOpened{Clock: clock, Tests: tests}}, nil
}

// AdjustHazardClock decide o ajuste que o mestre diz (+1, −1) no relógio do perigo: o fato leva o ajuste que resulta.
//
// Fato: `HazardClockAdjusted`.
func AdjustHazardClock(st *SessionRuntimeState, id string, rounds int) ([]SessionFact, error) {
	clock := st.HazardClockByID(id)
	if clock == nil {
		return nil, fmt.Errorf("o perigo %q não está aberto", id)
	}
	return []SessionFact{HazardClockAdjusted{ClockID: id, Adjust: clock.Adjust + rounds}}, nil
}

// CloseComplexHazard decide encerrar o perigo aberto, com os testes dele.
//
// Fato: `ComplexHazardClosed`.
func CloseComplexHazard(st *SessionRuntimeState, id string) ([]SessionFact, error) {
	if st.HazardClockByID(id) == nil {
		return nil, fmt.Errorf("o perigo %q não está aberto", id)
	}
	return []SessionFact{ComplexHazardClosed{ClockID: id}}, nil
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
