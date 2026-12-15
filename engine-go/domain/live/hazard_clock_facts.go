package live

import (
	"fmt"
	"slices"
)

// OS FATOS DO PERIGO COMPLEXO ABERTO, decididos pela regra (`OpenComplexHazard`, `AdjustHazardClock`,
// `CloseComplexHazard`); o `applyTo` é o único lugar que muda o estado (ver os fatos do teste estendido).

// ComplexHazardOpened é o perigo complexo aberto: o relógio, com o dado já rolado, e os testes estendidos que a ficha
// monta, já com o id do perigo e a fila de quando abriu.
type ComplexHazardOpened struct {
	Clock HazardClock    `json:"clock"`
	Tests []ExtendedTest `json:"tests"`
}

func (ComplexHazardOpened) FactKind() string { return "complex-hazard-opened" }

// applyTo recusa o id de um relógio ou de um teste já aberto, além da regra (ver `ExtendedTestOpened.applyTo`).
func (f ComplexHazardOpened) applyTo(st *SessionRuntimeState) error {
	if st.HazardClockByID(f.Clock.ID) != nil {
		return fmt.Errorf("o perigo %q já está aberto, e um perigo novo precisa de um id novo", f.Clock.ID)
	}
	for _, t := range f.Tests {
		if st.ExtendedTestByID(t.ID) != nil {
			return fmt.Errorf("o teste estendido %q de %s já está aberto, e um teste novo precisa de um id novo", t.ID, f.Clock.Hazard)
		}
	}
	st.ExtendedTests = append(slices.Clone(st.ExtendedTests), f.Tests...)
	st.HazardClocks = append(slices.Clone(st.HazardClocks), f.Clock)
	return nil
}

// HazardClockAdjusted é o relógio do perigo ajustado pelo mestre, com o ajuste que resultou (o total, e não a soma
// pedida).
type HazardClockAdjusted struct {
	ClockID string `json:"clockId"`
	Adjust  int    `json:"adjust"`
}

func (HazardClockAdjusted) FactKind() string { return "hazard-clock-adjusted" }

func (f HazardClockAdjusted) applyTo(st *SessionRuntimeState) error {
	if st.HazardClockByID(f.ClockID) == nil {
		return fmt.Errorf("o relógio ajustado é do perigo %q, que não está aberto", f.ClockID)
	}
	clocks := slices.Clone(st.HazardClocks)
	for i := range clocks {
		if clocks[i].ID == f.ClockID {
			clocks[i].Adjust = f.Adjust
		}
	}
	st.HazardClocks = clocks
	return nil
}

// ComplexHazardClosed é o perigo que o mestre encerrou, e com ele os testes estendidos dele.
type ComplexHazardClosed struct {
	ClockID string `json:"clockId"`
}

func (ComplexHazardClosed) FactKind() string { return "complex-hazard-closed" }

func (f ComplexHazardClosed) applyTo(st *SessionRuntimeState) error {
	if st.HazardClockByID(f.ClockID) == nil {
		return fmt.Errorf("o perigo encerrado %q não está aberto", f.ClockID)
	}
	st.HazardClocks = slices.DeleteFunc(slices.Clone(st.HazardClocks), func(c HazardClock) bool { return c.ID == f.ClockID })
	st.ExtendedTests = slices.DeleteFunc(slices.Clone(st.ExtendedTests), func(t ExtendedTest) bool { return t.Hazard == f.ClockID })
	return nil
}
