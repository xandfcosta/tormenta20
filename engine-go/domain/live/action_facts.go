package live

import (
	"fmt"
	"slices"
)

// OS FATOS DA AÇÃO NO TURNO, um por decisão: o que sobrou do turno, a marca de uma vez por rodada, em quem a vez
// mirou, o movimento a mais. O `applyTo` é o único lugar que muda o estado (ver os fatos do teste estendido), e
// quem muda a cena troca o ponteiro por uma cópia (`changedScene`).
//
// A CONTA do que sobra não mora aqui: a economia de ação é regra do motor (`engine.TurnBudget`), que o regime não
// alcança (ver `boundary_test.go`). Quem cobra faz a conta e passa o resultado à regra.

// TurnActionsSpent é o que sobrou do turno de quem está na vez depois de um gasto: a padrão, a de movimento e a de
// movimento a mais.
type TurnActionsSpent struct {
	StandardLeft      bool `json:"standardLeft"`
	MovementLeft      bool `json:"movementLeft"`
	ExtraMovementLeft bool `json:"extraMovementLeft"`
}

func (TurnActionsSpent) FactKind() string { return "turn-actions-spent" }

func (f TurnActionsSpent) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o gasto de ação", func(scene *Scene) error {
		scene.StandardLeft, scene.MovementLeft, scene.ExtraMovementLeft = f.StandardLeft, f.MovementLeft, f.ExtraMovementLeft
		return nil
	})
}

// SpendTurnActions decide o que sobra do turno, com a conta já feita por quem cobra. O gasto que não tira nada (a
// ação livre) não tem o que decidir, e a lista vem vazia.
//
// Fato: `TurnActionsSpent`.
func SpendTurnActions(st *SessionRuntimeState, standardLeft, movementLeft, extraMovementLeft bool) ([]SessionFact, error) {
	if !st.InScene() {
		return nil, fmt.Errorf("o gasto de ação é do turno, e não há cena aberta")
	}
	s := st.Scene
	if s.StandardLeft == standardLeft && s.MovementLeft == movementLeft && s.ExtraMovementLeft == extraMovementLeft {
		return nil, nil
	}
	return []SessionFact{TurnActionsSpent{
		StandardLeft: standardLeft, MovementLeft: movementLeft, ExtraMovementLeft: extraMovementLeft,
	}}, nil
}

// OncePerRoundUsed é o gasto de "uma vez por rodada" que a linha fez na rodada dela — o 2 PM de um encanto
// (p335-336), a Fúria.
type OncePerRoundUsed struct {
	EntryID string `json:"entryId"`
	Key     string `json:"key"`
}

func (OncePerRoundUsed) FactKind() string { return "once-per-round-used" }

func (f OncePerRoundUsed) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o gasto de uma vez por rodada", func(scene *Scene) error {
		used := f.EntryID + "|" + f.Key
		if slices.Contains(scene.OncePerRoundUsed, used) {
			return fmt.Errorf("a linha %q já gastou %q nesta rodada", f.EntryID, f.Key)
		}
		scene.OncePerRoundUsed = append(slices.Clone(scene.OncePerRoundUsed), used)
		return nil
	})
}

// UseOncePerRound decide o gasto `key` de uma vez por rodada da linha. Fora de cena não há rodada, e o já gasto
// não tem o que gastar: nos dois casos a lista vem vazia, e quem recusa o segundo é quem chama, com a frase dele
// (`UsedOncePerRound`).
//
// Fato: `OncePerRoundUsed`.
func UseOncePerRound(st *SessionRuntimeState, entryID, key string) ([]SessionFact, error) {
	if !st.InScene() || UsedOncePerRound(st, entryID, key) {
		return nil, nil
	}
	return []SessionFact{OncePerRoundUsed{EntryID: entryID, Key: key}}, nil
}

// TargetAimed é em quem a vez mirou: anula o -5 de atirar em quem está em combate corpo a corpo, "neste turno" e
// "contra aquele alvo" (p234).
type TargetAimed struct {
	By string `json:"by"`
	At string `json:"at"`
}

func (TargetAimed) FactKind() string { return "target-aimed" }

func (f TargetAimed) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "a mira", func(scene *Scene) error {
		scene.AimedBy, scene.AimedAt = f.By, f.At
		return nil
	})
}

// AimAt decide a mira de quem está na vez no alvo. Só quem está na vez mira, e o alvo tem de estar na fila.
//
// Fato: `TargetAimed`.
func AimAt(st *SessionRuntimeState, attackerEntry, targetEntry string) ([]SessionFact, error) {
	if onTurn := st.EntryOnTurn(); onTurn == nil || onTurn.ID != attackerEntry {
		return nil, fmt.Errorf("só quem está na vez mira")
	}
	if FindEntryIndex(st, targetEntry) < 0 {
		return nil, fmt.Errorf("o alvo %q saiu da fila: escolha outro na barra", targetEntry)
	}
	if !st.InScene() {
		return nil, nil
	}
	return []SessionFact{TargetAimed{By: attackerEntry, At: targetEntry}}, nil
}

// ExtraMovementGiven é a ação de movimento a mais que o turno de quem está na vez recebeu — a ajuda do escudeiro
// (p54).
type ExtraMovementGiven struct{}

func (ExtraMovementGiven) FactKind() string { return "extra-movement-given" }

func (ExtraMovementGiven) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o movimento a mais", func(scene *Scene) error {
		if scene.ExtraMovementLeft {
			return fmt.Errorf("o turno já tem a ação de movimento a mais")
		}
		scene.ExtraMovementLeft = true
		return nil
	})
}

// GiveExtraMovement decide a ação de movimento a mais no turno de quem está na vez. Fora de cena não há turno, e o
// turno que já a tem não recebe outra: nos dois casos a lista vem vazia, e quem recusa a segunda é quem chama.
//
// Fato: `ExtraMovementGiven`.
func GiveExtraMovement(st *SessionRuntimeState) ([]SessionFact, error) {
	if !st.InScene() || st.Scene.ExtraMovementLeft {
		return nil, nil
	}
	return []SessionFact{ExtraMovementGiven{}}, nil
}
