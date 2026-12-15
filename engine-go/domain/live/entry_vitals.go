package live

import (
	"fmt"
	"slices"
)

// OS VITAIS DA FILA, e a regra deles é o piso do PV.
//
// O PV desce abaixo de zero até o limiar da morte (T20 p236), e o PM não
// (decisão do dono, ALE-366). O limiar é regra do LIVRO e mora no motor, que o
// regime não alcança (ver `boundary_test.go`) — então ele chega aqui como
// PARÂMETRO, calculado por quem conhece os dois: a mesma forma da economia de
// ação, em que o regime guarda e o motor decide.

// EntryVitalsSet são os PV e o PM de uma linha da fila depois de um gesto, já presos ao limite dela. Nulo é "não
// mudou". O delta ("levou 10") também grava aqui o valor a que chegou: refazer a conta ao reler o diário seria
// aplicar a regra de hoje a uma pancada antiga.
type EntryVitalsSet struct {
	EntryID   string `json:"entryId"`
	HpCurrent *int64 `json:"hpCurrent,omitempty"`
	MpCurrent *int64 `json:"mpCurrent,omitempty"`
}

func (EntryVitalsSet) FactKind() string { return "entry-vitals-set" }

func (f EntryVitalsSet) applyTo(st *SessionRuntimeState) error {
	at := FindEntryIndex(st, f.EntryID)
	if at < 0 {
		return fmt.Errorf("os vitais são da linha %q, que não está na fila", f.EntryID)
	}
	setVitalsAt(st, at, f.HpCurrent, f.MpCurrent)
	return nil
}

// setVitalsAt troca os vitais da linha `at` numa cópia da fila: o estado anterior pode estar guardado por quem o
// leu (a cópia do gesto, o diário).
func setVitalsAt(st *SessionRuntimeState, at int, hp, mp *int64) {
	if hp == nil && mp == nil {
		return
	}
	queue := slices.Clone(st.Initiative)
	if hp != nil {
		queue[at].HpCurrent = PtrInt64(*hp)
	}
	if mp != nil {
		queue[at].MpCurrent = PtrInt64(*mp)
	}
	st.Initiative = queue
}

// SetEntryVitals decide PV/PM absolutos numa linha, presos ao máximo quando ele existe e o PV preso ao `hpFloor`.
// O que não muda nada não tem o que decidir, e a lista vem vazia. A escrita no banco é da camada de store.
//
// Fato: `EntryVitalsSet`.
func SetEntryVitals(st *SessionRuntimeState, entryID string, hpCurrent, mpCurrent *int64, hpFloor int64) ([]SessionFact, error) {
	at := FindEntryIndex(st, entryID)
	if at < 0 {
		return nil, fmt.Errorf("a linha %s não está na fila", entryID)
	}
	e := st.Initiative[at]
	set := EntryVitalsSet{EntryID: entryID}
	if hpCurrent != nil {
		if hp := ClampVital(*hpCurrent, e.HpMax, hpFloor); e.HpCurrent == nil || *e.HpCurrent != hp {
			set.HpCurrent = PtrInt64(hp)
		}
	}
	if mpCurrent != nil {
		if mp := ClampVital(*mpCurrent, e.MpMax, 0); e.MpCurrent == nil || *e.MpCurrent != mp {
			set.MpCurrent = PtrInt64(mp)
		}
	}
	if set.HpCurrent == nil && set.MpCurrent == nil {
		return nil, nil
	}
	return []SessionFact{set}, nil
}

// ShiftEntryVitals decide um delta de PV/PM ("sofreu 10 de dano" ⇒ hpDelta -10), e o fato guarda o valor a que
// ele chegou. Atual ausente conta como 0.
//
// Fato: `EntryVitalsSet`.
func ShiftEntryVitals(st *SessionRuntimeState, entryID string, hpDelta, mpDelta *int64, hpFloor int64) ([]SessionFact, error) {
	at := FindEntryIndex(st, entryID)
	if at < 0 {
		return nil, fmt.Errorf("a linha %s não está na fila", entryID)
	}
	e := st.Initiative[at]
	var hp, mp *int64
	if hpDelta != nil {
		hp = PtrInt64(DerefOr(e.HpCurrent, 0) + *hpDelta)
	}
	if mpDelta != nil {
		mp = PtrInt64(DerefOr(e.MpCurrent, 0) + *mpDelta)
	}
	return SetEntryVitals(st, entryID, hp, mp, hpFloor)
}

// PatchEntryVitals e DeltaEntryVitals aplicam na hora o que as duas regras decidem, para os gestos que ainda
// mudam o estado direto (o ataque, os vitais).
func PatchEntryVitals(st *SessionRuntimeState, entryID string, hpCurrent, mpCurrent *int64, hpFloor int64) error {
	return AppliedTo(st)(SetEntryVitals(st, entryID, hpCurrent, mpCurrent, hpFloor))
}

func DeltaEntryVitals(st *SessionRuntimeState, entryID string, hpDelta, mpDelta *int64, hpFloor int64) error {
	return AppliedTo(st)(ShiftEntryVitals(st, entryID, hpDelta, mpDelta, hpFloor))
}

// ClampVital prende um vital entre o piso e o máximo, quando há máximo. O PM
// passa piso 0; o PV passa o limiar da morte.
func ClampVital(value int64, max *int64, floor int64) int64 {
	floored := value
	if floored < floor {
		floored = floor
	}
	if max == nil {
		return floored
	}
	if floored > *max {
		return *max
	}
	return floored
}
