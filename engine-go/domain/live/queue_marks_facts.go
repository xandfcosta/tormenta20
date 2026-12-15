package live

import (
	"fmt"
	"slices"
)

// OS FATOS DA MARCA NA FILA, decididos pela regra (`MarkEntry`, `UnmarkEntry`); o `applyTo` é o único lugar que muda
// o estado (ver os fatos do teste estendido). Quem muda as marcas de uma linha troca a FATIA, e não o que ela aponta.

// EntryMarked é a marca que o mestre pôs na linha: a da última magia conjurada que deixa marca, com o dado já com os
// aumentos. A marca da mesma origem que a linha já tinha sai.
type EntryMarked struct {
	EntryID string    `json:"entryId"`
	Mark    QueueMark `json:"mark"`
}

func (EntryMarked) FactKind() string { return "entry-marked" }

func (f EntryMarked) applyTo(st *SessionRuntimeState) error {
	entry := findEntry(st, f.EntryID)
	if entry == nil {
		return fmt.Errorf("a marca é da linha %q, que não está na fila", f.EntryID)
	}
	kept := slices.DeleteFunc(slices.Clone(entry.Marks), func(m QueueMark) bool { return m.Source == f.Mark.Source })
	entry.Marks = append(kept, f.Mark)
	return nil
}

// EntryUnmarked é a marca que o mestre tirou da linha: todas as desta origem.
type EntryUnmarked struct {
	EntryID string `json:"entryId"`
	Source  string `json:"source"`
}

func (EntryUnmarked) FactKind() string { return "entry-unmarked" }

func (f EntryUnmarked) applyTo(st *SessionRuntimeState) error {
	entry := findEntry(st, f.EntryID)
	if entry == nil {
		return fmt.Errorf("a marca tirada é da linha %q, que não está na fila", f.EntryID)
	}
	if !slices.ContainsFunc(entry.Marks, func(m QueueMark) bool { return m.Source == f.Source }) {
		return fmt.Errorf("%s não está marcado com %s", entry.Label, f.Source)
	}
	entry.Marks = slices.DeleteFunc(slices.Clone(entry.Marks), func(m QueueMark) bool { return m.Source == f.Source })
	return nil
}
