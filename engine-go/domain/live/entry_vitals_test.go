package live

import "testing"

// OS VITAIS DECIDIDOS GRAVAM O VALOR A QUE CHEGARAM, já no limite da linha: o delta não guarda o "levou 10", e o
// que não muda nada não decide nada.
func TestTheEntryVitalsFactKeepsTheValueTheyReached(t *testing.T) {
	st := &SessionRuntimeState{Initiative: []InitiativeEntry{
		{ID: "o", Label: "Ogro", HpCurrent: PtrInt64(20), HpMax: PtrInt64(30), MpCurrent: PtrInt64(2), MpMax: PtrInt64(4)},
	}}

	facts, err := ShiftEntryVitals(st, "o", PtrInt64(-50), PtrInt64(9), -15)
	if err != nil {
		t.Fatal(err)
	}
	if len(facts) != 1 {
		t.Fatalf("o delta decidiu %d fatos, e é um", len(facts))
	}
	set := facts[0].(EntryVitalsSet)
	if *set.HpCurrent != -15 || *set.MpCurrent != 4 {
		t.Errorf("levar 50 com 20 PV e piso -15 dá -15, e ganhar 9 PM com máximo 4 dá 4; o fato gravou PV %d e PM %d",
			*set.HpCurrent, *set.MpCurrent)
	}
	if err := AppliedTo(st)(facts, nil); err != nil {
		t.Fatal(err)
	}

	if again, err := SetEntryVitals(st, "o", PtrInt64(-15), PtrInt64(4), -15); err != nil || len(again) != 0 {
		t.Errorf("fixar os vitais no que já são não muda nada, e decidiu %v (%v)", again, err)
	}
	if _, err := SetEntryVitals(st, "x", PtrInt64(1), nil, 0); err == nil {
		t.Error("a linha que não está na fila não tem vitais a decidir")
	}
}
