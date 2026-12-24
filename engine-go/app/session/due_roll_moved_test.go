package session

import (
	"slices"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// O DADO DA VEZ SE ROLA NA VEZ DE QUEM ESTÁ MARCADO: se a vez passou enquanto ele rolava, a mesa recusa, em vez de pôr
// na faixa o dado de um turno que já acabou.
func TestTheDueRollIsRefusedWhenTheTurnPassedMeanwhile(t *testing.T) {
	store, _, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	state, err := store.State(ctx, sessionID)
	if err != nil {
		t.Fatalf("ler a sessão: %v", err)
	}
	onTurn := state.EntryOnTurn()
	if onTurn == nil || onTurn.CharacterID != nil {
		t.Fatalf("a bancada devia ter um NPC na vez, e tem %+v", onTurn)
	}
	if _, err := store.UpdateInitiativeEntry(ctx, sessionID, onTurn.ID, live.EntryPatch{Conditions: &[]string{"em-chamas"}}); err != nil {
		t.Fatalf("pôr o %s em chamas: %v", onTurn.Label, err)
	}
	passed := false

	_, err = store.RollDue(ctx, sessionID, onTurn.ID, 0, nil, ownerID, func(int) (int, error) {
		if !passed {
			passed = true
			if _, err := store.NextTurn(ctx, sessionID); err != nil {
				t.Fatalf("passar a vez no meio: %v", err)
			}
		}
		return 3, nil
	})

	if !passed {
		t.Fatalf("o dado não foi rolado, e o resto não mede nada: %v", err)
	}
	if err == nil {
		t.Error("a vez passou no meio, e o dado dela foi aceito")
	}
	after, err := store.State(ctx, sessionID)
	if err != nil {
		t.Fatalf("reler a sessão: %v", err)
	}
	if after.LastSpellCast != nil {
		t.Errorf("a faixa ficou com o dado de um turno que acabou: %+v", *after.LastSpellCast)
	}
	if !slices.ContainsFunc(after.Initiative, func(e live.InitiativeEntry) bool { return e.ID == onTurn.ID }) {
		t.Error("o combatente sumiu da fila")
	}
}
