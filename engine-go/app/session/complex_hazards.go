package session

import (
	"context"
	"fmt"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// O PERIGO COMPLEXO ABERTO (ver GLOSSARY, **perigo complexo aberto**): o Abrir da página Perigos monta, pela ficha do
// catálogo, o relógio e os testes estendidos do perigo, e os abre juntos. O que se monta mora no catálogo, conferido
// pelo auditor; aqui está só a tradução da ficha para a mesa, o dado do relógio que se rola e os ids.

// OpenComplexHazard abre o perigo complexo `hazardID`, com o tamanho `lengthID` quando a ficha pede um (a jornada).
//
//	state, err := store.OpenComplexHazard(ctx, sessionID, "sala-esmagadora", "", engine.RollDie)
func (st *Store) OpenComplexHazard(
	ctx context.Context, sessionID int64, hazardID, lengthID string, rollDie func(faces int) (int, error),
) (*live.SessionRuntimeState, error) {
	clock, counts, err := complexOpening(hazardID, lengthID, st.newID, rollDie)
	if err != nil {
		return nil, err
	}
	return st.apply(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { return live.OpenComplexHazard(s, clock, counts) })
}

// AdjustHazardClock soma ao relógio do perigo aberto as rodadas que o mestre diz.
func (st *Store) AdjustHazardClock(ctx context.Context, sessionID int64, clockID string, rounds int) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { return live.AdjustHazardClock(s, clockID, rounds) })
}

// CloseComplexHazard encerra o perigo aberto, com os testes dele.
func (st *Store) CloseComplexHazard(ctx context.Context, sessionID int64, clockID string) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.SessionChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { return live.CloseComplexHazard(s, clockID) })
}

// complexOpening traduz a ficha do perigo complexo para a mesa: o relógio, com o dado rolado quando a ficha o dá, e
// um teste estendido por contagem.
func complexOpening(hazardID, lengthID string, newID func() string, rollDie func(int) (int, error)) (live.HazardClock, []live.ComplexCount, error) {
	h, found := book.HazardByID(hazardID)
	if !found || h.Complex == nil {
		return live.HazardClock{}, nil, fmt.Errorf("o perigo complexo %q não está no catálogo", hazardID)
	}
	c := h.Complex
	clock := live.HazardClock{ID: newID(), Hazard: h.Name, ND: c.ND, Objective: c.Objective, Foresees: c.Foresees}
	if k := c.Clock; k != nil {
		clock.Rounds = k.Rounds
		if k.Dice != "" {
			dice, err := engine.ParseDiceSum(k.Dice)
			if err != nil {
				return live.HazardClock{}, nil, fmt.Errorf("o relógio de %s: %w", h.Name, err)
			}
			rolls, total, err := dice.RollOrTake(nil, rollDie)
			if err != nil {
				return live.HazardClock{}, nil, err
			}
			clock.Rounds, clock.Dice, clock.Rolls = total, k.Dice, rolls
		}
	}
	required := 0
	if len(c.Lengths) > 0 {
		var length *book.HazardLength
		for i := range c.Lengths {
			if c.Lengths[i].ID == lengthID {
				length = &c.Lengths[i]
			}
		}
		if length == nil {
			return live.HazardClock{}, nil, fmt.Errorf("%s abre com um tamanho (%s), e o pedido foi %q", h.Name, lengthNames(c.Lengths), lengthID)
		}
		required = length.Required
		clock.Hazard += " · " + length.Name
	} else if lengthID != "" {
		return live.HazardClock{}, nil, fmt.Errorf("%s não tem tamanho para escolher, e o pedido foi %q", h.Name, lengthID)
	}
	counts := make([]live.ComplexCount, 0, len(c.Counters))
	for _, n := range c.Counters {
		test := live.ExtendedTest{
			ID: newID(), Name: n.Name, Action: actionsWritten(*c, n.Actions), Required: n.Required,
			NoFailureLimit: !n.Failures, Accepts: acceptedMarks(n),
		}
		if test.Required == 0 && n.Failures {
			test.Required = required
		}
		if s := n.ClockStep; s != nil {
			test.ClockStep = &live.ExtendedClockStep{Every: s.Every, Rounds: s.Rounds}
		}
		for _, b := range n.Bands {
			test.Bands = append(test.Bands, live.ExtendedBand{UpTo: b.UpTo, Says: b.Says})
		}
		counts = append(counts, live.ComplexCount{Test: test, Each: n.Each})
	}
	return clock, counts, nil
}

// acceptedMarks são as marcas que a contagem aceita, como o mockup aprovado: o sucesso sempre; o que conta dois só
// onde o livro o dá (o por 10 ou mais da avalanche); e a falha onde ela se lê — na contagem que fecha (o exigido ou
// a falha total) e na que dá rodadas, para o mestre ver as tentativas. Na avalanche e no navegar só o sucesso
// mexe em alguma coisa, e o ✗ seria um botão que não faz nada.
func acceptedMarks(n book.HazardCounter) []string {
	marks := []string{live.ExtendedSuccess}
	if n.Double {
		marks = append(marks, live.ExtendedDouble)
	}
	if n.Failures || n.Required > 0 || (n.ClockStep != nil && n.ClockStep.Rounds > 0) {
		marks = append(marks, live.ExtendedFailure)
	}
	return marks
}

// actionsWritten são as ações que a contagem soma, escritas como a tela as escreve, juntas por "ou".
func actionsWritten(c book.HazardComplex, names []string) string {
	written := make([]string, 0, len(names))
	for _, name := range names {
		written = append(written, c.ActionWritten(name))
	}
	return strings.Join(written, " ou ")
}

func lengthNames(lengths []book.HazardLength) string {
	ids := make([]string, 0, len(lengths))
	for _, l := range lengths {
		ids = append(ids, l.ID)
	}
	return strings.Join(ids, ", ")
}
