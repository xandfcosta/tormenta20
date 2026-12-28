package sheet

import (
	"slices"
	"testing"

	"t20engine/domain/engine"
)

// O SANGRANDO QUE O MESTRE MARCOU ATRAVESSA O GASTO DE MANA, e a cura o tira (p236).
func TestSpendingManaKeepsTheBleedingAndHealingStopsIt(t *testing.T) {
	kael := trainee(t, warriorAt(5)...)
	shifts := func(hp, mp int64) []string {
		t.Helper()
		dto := sheetNow(t, kael)
		if _, err := kael.ShiftVitals(&dto, &hp, &mp, 0); err != nil {
			t.Fatalf("somar %d PV e %d PM: %v", hp, mp, err)
		}
		return sheetNow(t, kael).ActiveConditions
	}
	shifts(-3, 0)
	if err := kael.ChangeConditions([]string{engine.ConditionBleeding}, nil); err != nil {
		t.Fatalf("pôr o Sangrando: %v", err)
	}

	if now := shifts(0, -1); !slices.Contains(now, engine.ConditionBleeding) {
		t.Errorf("gastar 1 PM tirou o Sangrando que o mestre marcou: %v", now)
	}
	if now := shifts(1, 0); slices.Contains(now, engine.ConditionBleeding) {
		t.Errorf("curar 1 PV deixou o Sangrando: %v", now)
	}
}
