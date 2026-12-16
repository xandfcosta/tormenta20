package live

import (
	"fmt"
	"slices"
)

// OS FATOS DO TESTE ESTENDIDO. A regra (`OpenExtendedTest`, `MarkExtendedTest`, `UndoExtendedMark`,
// `CloseExtendedTest`) confere e DECIDE o fato; o `applyTo` é o único lugar que muda o estado, no gesto e ao refazer
// a linha do tempo, e por isso as duas coisas não têm como divergir.
//
// Quem muda a lista troca a FATIA (ver `ExtendedTest`).

// ExtendedTestOpened é o teste estendido que o mestre abriu, como ficou montado: o id sorteado e, na contagem de
// cada um, a fila de quando abriu.
type ExtendedTestOpened struct {
	Test ExtendedTest `json:"test"`
}

func (ExtendedTestOpened) FactKind() string { return "extended-test-opened" }

// applyTo recusa o id de um teste já aberto, além da regra (decisão do dono): a linha do tempo nunca tem dois testes
// com o mesmo endereço.
func (f ExtendedTestOpened) applyTo(st *SessionRuntimeState) error {
	if st.ExtendedTestByID(f.Test.ID) != nil {
		return fmt.Errorf("o teste estendido %q já está aberto, e um teste novo precisa de um id novo", f.Test.ID)
	}
	st.ExtendedTests = append(slices.Clone(st.ExtendedTests), f.Test)
	return nil
}

// ExtendedTestMarked é a marca que o mestre pôs no teste, com o número dela na ordem de todas as marcas da mesa.
type ExtendedTestMarked struct {
	ExtendedTestID string       `json:"testId"`
	Mark           ExtendedMark `json:"mark"`
}

func (ExtendedTestMarked) FactKind() string { return "extended-test-marked" }

func (f ExtendedTestMarked) applyTo(st *SessionRuntimeState) error {
	if st.ExtendedTestByID(f.ExtendedTestID) == nil {
		return fmt.Errorf("a marca é do teste estendido %q, que não está aberto", f.ExtendedTestID)
	}
	st.ExtendedSeq = f.Mark.Seq
	replaceTest(st, f.ExtendedTestID, func(next *ExtendedTest) { next.Marks = append(slices.Clone(next.Marks), f.Mark) })
	return nil
}

// ExtendedMarkUndone é a marca desfeita: o teste e a POSIÇÃO dela na lista. A posição, e não o número, porque a
// marca gravada antes da numeração tem número zero, e duas delas seriam a mesma.
type ExtendedMarkUndone struct {
	ExtendedTestID string `json:"testId"`
	Index          int    `json:"index"`
}

func (ExtendedMarkUndone) FactKind() string { return "extended-mark-undone" }

func (f ExtendedMarkUndone) applyTo(st *SessionRuntimeState) error {
	test := st.ExtendedTestByID(f.ExtendedTestID)
	if test == nil {
		return fmt.Errorf("a marca desfeita é do teste estendido %q, que não está aberto", f.ExtendedTestID)
	}
	if f.Index < 0 || f.Index >= len(test.Marks) {
		return fmt.Errorf("a marca desfeita é a %d de %q, e o teste tem %d marcas", f.Index, f.ExtendedTestID, len(test.Marks))
	}
	replaceTest(st, f.ExtendedTestID, func(next *ExtendedTest) {
		next.Marks = slices.Delete(slices.Clone(next.Marks), f.Index, f.Index+1)
	})
	return nil
}

// ExtendedTestClosed é o teste estendido que o mestre encerrou.
type ExtendedTestClosed struct {
	ExtendedTestID string `json:"testId"`
}

func (ExtendedTestClosed) FactKind() string { return "extended-test-closed" }

func (f ExtendedTestClosed) applyTo(st *SessionRuntimeState) error {
	if st.ExtendedTestByID(f.ExtendedTestID) == nil {
		return fmt.Errorf("o teste estendido encerrado %q não está aberto", f.ExtendedTestID)
	}
	st.ExtendedTests = slices.DeleteFunc(slices.Clone(st.ExtendedTests), func(t ExtendedTest) bool { return t.ID == f.ExtendedTestID })
	return nil
}
