package table

import (
	"fmt"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/book"
	"t20engine/domain/live"
)

// O PERIGO COMPLEXO na mesa (ver GLOSSARY, **perigo complexo aberto**): o Abrir da página Perigos, a faixa do perigo
// aberto que as duas sessões veem — o relógio e as contagens; o que a ficha prevê só chega ao mestre — e os gestos
// do relógio no cartão Marcar. As marcas são as do teste estendido (`extended_tally.go`).

// complexHazardRoutes pendura os gestos: abrir pela página Perigos (com o tamanho, na jornada), e somar, tirar e
// encerrar o perigo aberto, que vai no caminho como `{aberto}` — o id do que está aberto, e não o do catálogo.
func (s Scene) complexHazardRoutes(r chi.Router) {
	r.Post(sessionPattern+"/"+string(pageHazards)+"/{perigo}/abrir", s.gmCommand(opensTheComplexHazard))
	r.Post(sessionPattern+"/"+string(pageHazards)+"/{perigo}/abrir/{tamanho}", s.gmCommand(opensTheComplexHazard))
	base := sessionPattern + "/perigo-complexo/{aberto}"
	adjusts := func(rounds int) func(Scene, commandCtx) (*live.SessionRuntimeState, error) {
		return func(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
			return st.deps.Sessions().AdjustHazardClock(c.R.Context(), c.SessionID, chi.URLParam(c.R, "aberto"), rounds)
		}
	}
	r.Post(base+"/mais-uma-rodada", s.gmCommand(adjusts(+1)))
	r.Post(base+"/menos-uma-rodada", s.gmCommand(adjusts(-1)))
	r.Post(base+"/encerrar", s.gmCommand(func(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
		return st.deps.Sessions().CloseComplexHazard(c.R.Context(), c.SessionID, chi.URLParam(c.R, "aberto"))
	}))
}

func opensTheComplexHazard(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
	return st.deps.Sessions().OpenComplexHazard(c.R.Context(), c.SessionID,
		chi.URLParam(c.R, "perigo"), chi.URLParam(c.R, "tamanho"), st.deps.RollDie)
}

// complexRows são as linhas "Complexos" da página Perigos: uma por perigo, e uma por tamanho na jornada, que abre
// já com os sucessos exigidos.
func complexRows() []hazardRow {
	var rows []hazardRow
	for _, h := range book.Hazards() {
		c := h.Complex
		if c == nil {
			continue
		}
		sheet := []string{"ND " + book.CRWritten(c.ND)}
		if k := c.Clock; k != nil && k.Dice != "" {
			sheet = append(sheet, k.Dice+" rodadas, rolado ao abrir")
		} else if k != nil {
			sheet = append(sheet, fmt.Sprintf("%d rodadas", k.Rounds))
		}
		if len(c.Lengths) == 0 {
			rows = append(rows, hazardRow{
				Name: h.Name, Meta: strings.Join(append(sheet, countersWritten(*c)), " · "),
				Verb: "Abrir", Aria: "Abrir " + h.Name, Post: fmt.Sprintf("%s/%s/abrir", pageHazards, h.ID),
			})
			continue
		}
		for _, l := range c.Lengths {
			name := h.Name + " · " + l.Name
			rows = append(rows, hazardRow{
				Name: name, Meta: strings.Join(append(sheet, plural(l.Required, "1 teste", fmt.Sprintf("%d testes", l.Required)), l.Note), " · "),
				Verb: "Abrir", Aria: "Abrir " + name, Post: fmt.Sprintf("%s/%s/abrir/%s", pageHazards, h.ID, l.ID),
			})
		}
	}
	return rows
}

// countersWritten diz o que o perigo conta, como a linha da página o resume.
func countersWritten(c book.HazardComplex) string {
	names := make([]string, 0, len(c.Counters))
	each := false
	for _, n := range c.Counters {
		names = append(names, n.Name)
		each = each || n.Each
	}
	if each {
		return "cada um da fila conta " + strings.Join(names, ", ")
	}
	return "conta " + strings.Join(names, ", ")
}

// openTally é o que está aberto na mesa, uma faixa cada: um perigo complexo com os testes dele, ou um teste avulso.
type openTally struct {
	// Clock é o relógio do perigo, nil no avulso; Remaining as rodadas que faltam nele.
	Clock     *live.HazardClock
	Remaining int
	Tests     []live.ExtendedTest
}

// openTalliesOf são os abertos do estado: os perigos primeiro, cada um com os testes dele, e os avulsos depois.
func openTalliesOf(st *live.SessionRuntimeState) []openTally {
	var open []openTally
	for _, c := range st.HazardClocks {
		item := openTally{Clock: &c, Remaining: c.Remaining(st)}
		for _, t := range st.ExtendedTests {
			if t.Hazard == c.ID {
				item.Tests = append(item.Tests, t)
			}
		}
		open = append(open, item)
	}
	for _, t := range st.ExtendedTests {
		if t.Hazard == "" {
			open = append(open, openTally{Tests: []live.ExtendedTest{t}})
		}
	}
	return open
}

// Ticks diz se o perigo tem relógio a mostrar: a jornada não tem.
func (o openTally) Ticks() bool {
	return o.Clock != nil && (o.Clock.Rounds != 0 || o.Clock.Dice != "")
}

// Title é o nome do aberto: o perigo, ou o teste avulso.
func (o openTally) Title() string {
	if o.Clock != nil {
		return o.Clock.Hazard
	}
	return o.Tests[0].Name
}

// clockSaid é a conta do relógio, decomposta: "rodadas restantes · 3 do relógio +1 de Segurar Paredes −1 passada".
func clockSaid(o openTally, st []live.ExtendedTest) string {
	c := o.Clock
	parts := []string{fmt.Sprintf("%d do relógio", c.Rounds)}
	if c.Dice != "" {
		parts[0] = fmt.Sprintf("%d do %s", c.Rounds, writtenRoll(c.Dice, c.Rolls, "", false))
	}
	for _, t := range st {
		if r := t.ClockRounds(); r != 0 {
			parts = append(parts, signed(int64(r))+" de "+t.Name)
		}
	}
	if c.Elapsed != 0 {
		parts = append(parts, signed(int64(-c.Elapsed))+" "+plural(abs(c.Elapsed), "passada", "passadas"))
	}
	if c.Adjust != 0 {
		parts = append(parts, signed(int64(c.Adjust))+" do mestre")
	}
	said := plural(o.Remaining, "rodada restante", "rodadas restantes") + " · " + strings.Join(parts, " ")
	if o.Remaining <= 0 {
		said += " · o relógio acabou"
	}
	return said
}

// countSaid é a contagem de uma linha do perigo: os sucessos (de quantos, quando há exigido), as falhas, o que os
// sucessos fazem com o relógio, o desfecho e a faixa que a ficha prevê — que só o estado do mestre traz.
func countSaid(t live.ExtendedTest, entryID string) string {
	tally := t.TallyOf(entryID)
	var parts []string
	if t.Required > 0 {
		parts = append(parts, fmt.Sprintf("%d de %d sucessos", tally.Successes, t.Required))
	} else {
		parts = append(parts, plural(tally.Successes, "1 sucesso", fmt.Sprintf("%d sucessos", tally.Successes)))
	}
	switch {
	case !t.NoFailureLimit:
		parts = append(parts, fmt.Sprintf("%d de %d falhas", tally.Failures, live.ExtendedFailureLimit))
	case tally.Failures > 0:
		parts = append(parts, plural(tally.Failures, "1 falha", fmt.Sprintf("%d falhas", tally.Failures)))
	}
	if r := t.ClockRounds(); r != 0 {
		parts = append(parts, signed(int64(r))+" "+plural(abs(r), "rodada", "rodadas"))
	}
	switch tally.Outcome {
	case live.ExtendedReached:
		parts = append(parts, "chegou")
	case live.ExtendedTotalFailure:
		parts = append(parts, "falha total")
	}
	if band := t.BandOf(tally.Successes); band != "" {
		parts = append(parts, band)
	}
	return strings.Join(parts, " · ")
}

// countShort é a contagem como o cartão Marcar a escreve, ao lado dos botões: "1/3", "2 · +1 rodada", "1/3 · 1 falha".
// A conta inteira está na faixa; aqui ela teria de caber numa linha com as marcas, a 390px.
func countShort(t live.ExtendedTest, entryID string) string {
	tally := t.TallyOf(entryID)
	said := fmt.Sprint(tally.Successes)
	if t.Required > 0 {
		said = fmt.Sprintf("%d/%d", tally.Successes, t.Required)
	}
	if tally.Failures > 0 {
		said += " · " + plural(tally.Failures, "1 falha", fmt.Sprintf("%d falhas", tally.Failures))
	}
	if r := t.ClockRounds(); r != 0 {
		said += " · " + signed(int64(r)) + " " + plural(abs(r), "rodada", "rodadas")
	}
	switch tally.Outcome {
	case live.ExtendedReached:
		said += " · chegou"
	case live.ExtendedTotalFailure:
		said += " · falha total"
	}
	return said
}

// markRow é uma linha do cartão Marcar: de quem é a contagem, quanto ela tem, e uma marca por botão — só as que a
// contagem aceita, enquanto ela não chegou a um desfecho.
type markRow struct {
	Title, Meta string
	Marks       []markButton
}

type markButton struct {
	Glyph, Aria, Post string
}

// markGlyphs são as marcas na ordem dos botões, com o glifo e o nome acessível.
var markGlyphs = []struct{ Kind, Glyph, Aria string }{
	{live.ExtendedSuccess, "✓", "Sucesso"},
	{live.ExtendedDouble, "✓✓", "Sucesso que conta dois"},
	{live.ExtendedFailure, "✗", "Falha"},
}

// markRowsOf são as linhas do teste no Marcar: uma no do grupo, uma por linha da fila no de cada um.
func markRowsOf(t live.ExtendedTest) []markRow {
	who := t.Who
	if len(who) == 0 {
		who = []live.ExtendedWho{{}}
	}
	rows := make([]markRow, 0, len(who))
	for _, w := range who {
		row := markRow{Title: t.Name, Meta: countShort(t, w.EntryID)}
		of := " em " + t.Name
		if w.EntryID != "" {
			row.Title, of = w.Label, " de "+w.Label
		}
		if t.TallyOf(w.EntryID).Outcome == "" {
			for _, g := range markGlyphs {
				if len(t.Accepts) == 0 || slices.Contains(t.Accepts, g.Kind) {
					row.Marks = append(row.Marks, markButton{Glyph: g.Glyph, Aria: g.Aria + of, Post: extendedMark(t.ID, w.EntryID, g.Kind)})
				}
			}
		}
		rows = append(rows, row)
	}
	return rows
}

// testTitle é a linha da contagem do grupo na faixa: a ação da ficha, com a perícia e a CD, ou o nome.
func testTitle(t live.ExtendedTest) string {
	if t.Action != "" {
		return t.Action
	}
	return t.Name
}
