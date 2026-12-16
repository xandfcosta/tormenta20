package api

import (
	"slices"
	"testing"
)

// O CARIMBO PURO NÃO É MUDANÇA DA FICHA: a regra da mesa que muda a conta e o pagamento da manobra carimbam o
// updatedAt para a ficha aberta se repedir, sem nenhuma coluna de dado mudar, e o guarda não pede fato por isso.
// Basta outra coluna mudar junto para ele pedir de novo.
func TestAStampAloneIsNotASheetChangeForTheJournal(t *testing.T) {
	columns := []string{"id", "name", "updatedAt"}
	before := []any{int64(7), "Lin", "2026-12-01T10:00:00.000Z"}

	stamped := unjournaledCommit{}
	stamped.see("characters", columns, before, []any{int64(7), "Lin", "2026-12-01T10:05:00.000Z"}, false)
	if got := stamped.unjournaled(); len(got) != 0 {
		t.Errorf("o carimbo sozinho pediu fato: %v", got)
	}

	renamed := unjournaledCommit{}
	renamed.see("characters", columns, before, []any{int64(7), "Lina", "2026-12-01T10:05:00.000Z"}, false)
	if got := renamed.unjournaled(); !slices.Equal(got, []string{"characters"}) {
		t.Errorf("o nome mudado junto do carimbo devia pedir fato, e deu %v", got)
	}
}
