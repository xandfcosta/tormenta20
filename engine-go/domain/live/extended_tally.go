package live

import (
	"fmt"
	"slices"
	"strings"
)

// O TESTE ESTENDIDO (ver GLOSSARY, **teste estendido**, e o `CLAUDE.md`, "O que ele NÃO faz"): a tarefa da p222-223
// que se vence acumulando os sucessos exigidos antes de três falhas. Na mesa ele é um CONTADOR que o mestre abre e
// alimenta: o jogador rola a perícia como em qualquer teste, sem CD nem veredito, e o mestre marca cada resultado.
// O app soma e diz o que o livro prevê ao chegar lá — o exigido alcançado, ou a falha total —, e não compara a
// rolagem com CD nem aplica nada.

// ExtendedFailureLimit são as falhas que fazem a falha total (p222).
const ExtendedFailureLimit = 3

// As marcas que o mestre põe no contador: o sucesso, o sucesso que conta dois (o por 10 ou mais da avalanche,
// p320) e a falha.
const (
	ExtendedSuccess = "sucesso"
	ExtendedDouble  = "duplo"
	ExtendedFailure = "falha"
)

// markSaid é a marca como a tela a diz, para a recusa falar a língua do botão.
var markSaid = map[string]string{ExtendedSuccess: "sucesso", ExtendedDouble: "sucesso que conta dois", ExtendedFailure: "falha"}

// Os desfechos que o livro prevê para um contador, vazios enquanto ele corre.
const (
	ExtendedReached      = "alcancado"
	ExtendedTotalFailure = "falha-total"
)

// ExtendedTest é um teste estendido aberto na mesa: o que é, os sucessos exigidos, de quem é a contagem e as marcas.
// Abrem-se quantos o mestre quiser (`SessionRuntimeState.ExtendedTests`), e o perigo complexo aberto abre vários de uma
// vez, já montados pela ficha (ver GLOSSARY, **perigo complexo aberto**).
//
// Quem muda a lista troca a FATIA, e não o que ela aponta: o `CloneState` é raso, e a marca posta no rascunho de uma
// gravação que falhou ficaria no estado de antes.
type ExtendedTest struct {
	// ID é o endereço do teste nos gestos, e Hazard o perigo complexo aberto a que ele pertence, vazio no avulso.
	ID     string `json:"id"`
	Hazard string `json:"hazard,omitempty"`
	Name   string `json:"name"`
	// Action é a ação da ficha escrita ("Força CD 30"), vazia no avulso.
	Action string `json:"action,omitempty"`
	// Required são os sucessos exigidos; zero numa contagem que o livro não fecha (a avalanche, as paredes).
	Required int `json:"required"`
	// NoFailureLimit diz que três falhas não fazem a falha total: o livro só a dá ao teste estendido de verdade.
	NoFailureLimit bool `json:"noFailureLimit,omitempty"`
	// Accepts são as marcas que a contagem aceita; vazio aceita as três, como o avulso.
	Accepts []string `json:"accepts,omitempty"`
	// ClockStep é o que os sucessos fazem com o relógio do perigo (+1 a cada 2 das paredes, −1 por sucesso do
	// navegar), e Bands as faixas do desfecho por sucessos (a avalanche) — só do mestre.
	ClockStep *ExtendedClockStep `json:"clockStep,omitempty"`
	Bands     []ExtendedBand     `json:"bands,omitempty"`
	// Who são as linhas da fila que têm contagem própria, como estavam ao abrir; vazio no teste do grupo, que
	// tem uma contagem só.
	Who []ExtendedWho `json:"who,omitempty"`
	// Marks são as marcas que o mestre pôs: a contagem sai delas, e desfazer é tirar a última de todas (`Seq`).
	Marks []ExtendedMark `json:"marks,omitempty"`
}

// ExtendedClockStep é o efeito da contagem no relógio: a cada Every sucessos, Rounds rodadas.
type ExtendedClockStep struct {
	Every  int `json:"every"`
	Rounds int `json:"rounds"`
}

// ExtendedBand é uma faixa do desfecho: até UpTo sucessos (zero: o resto), o que a ficha prevê.
type ExtendedBand struct {
	UpTo int    `json:"upTo,omitempty"`
	Says string `json:"says"`
}

// ExtendedWho é uma linha da fila com contagem própria: o id e o nome de quando o teste abriu.
type ExtendedWho struct {
	EntryID string `json:"entryId"`
	Label   string `json:"label"`
}

// ExtendedMark é uma marca do mestre: de quem (vazio no grupo), qual, e o número dela na ordem de todas as marcas
// da mesa (`Seq`), para desfazer a última de qualquer teste.
type ExtendedMark struct {
	EntryID string `json:"entryId,omitempty"`
	Kind    string `json:"kind"`
	Seq     int    `json:"seq,omitempty"`
}

// ExtendedTally é uma contagem: os sucessos, as falhas e o desfecho que o livro prevê, vazio enquanto corre.
type ExtendedTally struct {
	Successes int
	Failures  int
	Outcome   string
}

// TallyOf é a contagem de uma linha, ou a do grupo com o id vazio.
//
//	test.TallyOf("") // {Successes: 3, Failures: 1}
func (t ExtendedTest) TallyOf(entryID string) ExtendedTally {
	var tally ExtendedTally
	for _, m := range t.Marks {
		if m.EntryID != entryID {
			continue
		}
		switch m.Kind {
		case ExtendedSuccess:
			tally.Successes++
		case ExtendedDouble:
			tally.Successes += 2
		case ExtendedFailure:
			tally.Failures++
		}
	}
	switch {
	case t.Required > 0 && tally.Successes >= t.Required:
		tally.Outcome = ExtendedReached
	case !t.NoFailureLimit && tally.Failures >= ExtendedFailureLimit:
		tally.Outcome = ExtendedTotalFailure
	}
	return tally
}

// BandOf é o que a ficha prevê para estes sucessos, ou vazio sem faixas: a primeira faixa cujo UpTo os cobre, ou a
// do resto.
func (t ExtendedTest) BandOf(successes int) string {
	for _, b := range t.Bands {
		if b.UpTo == 0 || successes <= b.UpTo {
			return b.Says
		}
	}
	return ""
}

// ClockRounds são as rodadas que os sucessos desta contagem dão ao relógio, ou tiram dele: zero sem efeito.
func (t ExtendedTest) ClockRounds() int {
	if t.ClockStep == nil || t.ClockStep.Every < 1 {
		return 0
	}
	return t.TallyOf("").Successes / t.ClockStep.Every * t.ClockStep.Rounds
}

// accepts diz se a contagem aceita a marca.
func (t ExtendedTest) accepts(kind string) bool {
	return len(t.Accepts) == 0 || slices.Contains(t.Accepts, kind)
}

// ExtendedTestByID acha o teste aberto pelo id, ou nil.
func (st *SessionRuntimeState) ExtendedTestByID(id string) *ExtendedTest {
	for i := range st.ExtendedTests {
		if st.ExtendedTests[i].ID == id {
			return &st.ExtendedTests[i]
		}
	}
	return nil
}

// OpenExtendedTest decide o teste estendido avulso que se abre com o id dado. `each` dá uma contagem a cada linha
// da fila de agora.
func OpenExtendedTest(st *SessionRuntimeState, id, name string, required int, each bool) (ExtendedTestOpened, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return ExtendedTestOpened{}, fmt.Errorf("diga o que é o teste estendido (\"Escalar um paredão\")")
	}
	if required < 1 {
		return ExtendedTestOpened{}, fmt.Errorf("os sucessos exigidos são %d; o livro pede 3, 5 ou 7 (p223)", required)
	}
	test := ExtendedTest{ID: id, Name: name, Required: required}
	if each {
		who, err := queueWho(st)
		if err != nil {
			return ExtendedTestOpened{}, err
		}
		test.Who = who
	}
	return ExtendedTestOpened{Test: test}, nil
}

// queueWho é a fila de agora, como as contagens de cada um a guardam.
func queueWho(st *SessionRuntimeState) ([]ExtendedWho, error) {
	if len(st.Initiative) == 0 {
		return nil, fmt.Errorf("a contagem de cada um é por linha da fila, e a fila está vazia")
	}
	who := make([]ExtendedWho, 0, len(st.Initiative))
	for _, e := range st.Initiative {
		who = append(who, ExtendedWho{EntryID: e.ID, Label: e.Label})
	}
	return who, nil
}

// MarkExtendedTest decide a marca do mestre na contagem da linha (ou na do grupo, com o id vazio) do teste `testID`,
// com o número dela na ordem de todas as marcas. A contagem que já chegou a um desfecho não recebe mais marca: o que
// vem depois é do mestre.
func MarkExtendedTest(st *SessionRuntimeState, testID, entryID, kind string) (ExtendedTestMarked, error) {
	t := st.ExtendedTestByID(testID)
	if t == nil {
		return ExtendedTestMarked{}, fmt.Errorf("o teste estendido %q não está aberto", testID)
	}
	if kind != ExtendedSuccess && kind != ExtendedDouble && kind != ExtendedFailure {
		return ExtendedTestMarked{}, fmt.Errorf("a marca %q não existe: é %q, %q ou %q", kind, ExtendedSuccess, ExtendedDouble, ExtendedFailure)
	}
	if !t.accepts(kind) {
		said := make([]string, 0, len(t.Accepts))
		for _, a := range t.Accepts {
			said = append(said, markSaid[a])
		}
		return ExtendedTestMarked{}, fmt.Errorf("%s não conta %s: aceita %s", t.Name, markSaid[kind], strings.Join(said, " e "))
	}
	whose := "do grupo"
	if len(t.Who) == 0 && entryID != "" {
		return ExtendedTestMarked{}, fmt.Errorf("%s é do grupo, e a marca veio para a linha %q", t.Name, entryID)
	}
	if len(t.Who) > 0 {
		i := slices.IndexFunc(t.Who, func(w ExtendedWho) bool { return w.EntryID == entryID })
		if i < 0 {
			return ExtendedTestMarked{}, fmt.Errorf("%s conta cada um da fila de quando abriu, e a linha %q não estava nela", t.Name, entryID)
		}
		whose = "de " + t.Who[i].Label
	}
	switch t.TallyOf(entryID).Outcome {
	case ExtendedReached:
		return ExtendedTestMarked{}, fmt.Errorf("a contagem %s em %s já chegou ao exigido", whose, t.Name)
	case ExtendedTotalFailure:
		return ExtendedTestMarked{}, fmt.Errorf("a contagem %s em %s já chegou à falha total", whose, t.Name)
	}
	return ExtendedTestMarked{ExtendedTestID: testID, Mark: ExtendedMark{EntryID: entryID, Kind: kind, Seq: st.ExtendedSeq + 1}}, nil
}

// replaceTest troca o teste por uma cópia mudada, numa fatia nova (ver `ExtendedTest`).
func replaceTest(st *SessionRuntimeState, testID string, change func(*ExtendedTest)) {
	tests := slices.Clone(st.ExtendedTests)
	for i := range tests {
		if tests[i].ID == testID {
			change(&tests[i])
		}
	}
	st.ExtendedTests = tests
}

// UndoExtendedMark decide tirar a última marca de todos os testes abertos: o toque errado no meio da cena não vira
// um sucesso que ninguém tira, em qualquer contagem que ele tenha caído.
func UndoExtendedMark(st *SessionRuntimeState) (ExtendedMarkUndone, error) {
	lastTest, lastMark, lastSeq := "", -1, -1
	for _, t := range st.ExtendedTests {
		for i, m := range t.Marks {
			if m.Seq >= lastSeq {
				lastTest, lastMark, lastSeq = t.ID, i, m.Seq
			}
		}
	}
	if lastMark < 0 {
		return ExtendedMarkUndone{}, fmt.Errorf("não há marca para desfazer")
	}
	return ExtendedMarkUndone{ExtendedTestID: lastTest, Index: lastMark}, nil
}

// CloseExtendedTest decide encerrar o teste estendido `testID`.
func CloseExtendedTest(st *SessionRuntimeState, testID string) (ExtendedTestClosed, error) {
	if st.ExtendedTestByID(testID) == nil {
		return ExtendedTestClosed{}, fmt.Errorf("o teste estendido %q não está aberto", testID)
	}
	return ExtendedTestClosed{ExtendedTestID: testID}, nil
}

// AdoptLegacyExtendedTest põe na lista o teste único que uma sessão gravada antes da lista guardava
// (`extendedTest`), com um id próprio. Quem lê o estado gravado a chama logo depois de ler.
func (st *SessionRuntimeState) AdoptLegacyExtendedTest() {
	if st.LegacyExtendedTest == nil {
		return
	}
	legacy := *st.LegacyExtendedTest
	if legacy.ID == "" {
		legacy.ID = "anterior"
	}
	st.ExtendedTests = append(slices.Clone(st.ExtendedTests), legacy)
	st.LegacyExtendedTest = nil
}
