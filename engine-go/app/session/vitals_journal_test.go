package session

import (
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// OS VITAIS E OS DADOS DO SANGRAMENTO DEIXAM UM FATO POR DECISÃO: a correção grava a iniciativa e o PV, e o PV
// fixado ou somado vira o valor a que a linha chegou (`entry-vitals-set`) quando ela é de NPC. Quem tem ficha guarda o
// PV nela, e a sessão não ganha fato: o d20 do sangramento grava o teste, e o d6 só o fim dele.
func TestTheVitalsAndTheBleedingDiceLeaveOneFactPerDecisionThatReplaysToTheStoredSession(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	gestureTx := journal.NewGestureTx(database)
	kaelIsDying(t, gestureTx)
	store := storeOverSheets(NewSnapshots(gestureTx), gestureTx, alwaysID("id"))
	ctx := journal.WithActor(t.Context(), ownerID)

	land := landsIn(t)
	// O Ogro ganha barra de PV: a correção não inventa poço para a linha que não tem.
	land(store.UpdateInitiativeEntry(ctx, sessionID, "b", live.EntryPatch{HpMax: live.PtrInt64(30)}))
	land(store.CorrectEntry(ctx, sessionID, "b", 12, 5))
	land(store.DeltaVitals(ctx, sessionID, "b", live.PtrInt64(-2), nil, 0))
	land(store.CorrectEntry(ctx, sessionID, "a", 17, -1))
	land(store.DeltaCharacterVitals(ctx, sessionID, kaelID, live.PtrInt64(-1), nil, 0))
	// A vez passa ao Kael, que entra sangrando, e o d20 falha: a Constituição dele é 0.
	land(store.NextTurn(ctx, sessionID))
	land(store.RollBleedingD20(ctx, sessionID, 5))
	land(store.RollBleedingD6(ctx, sessionID, 3))

	timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID,
		"session-genesis",
		"entry-patched",
		// A correção do Ogro, o delta dele e a iniciativa do Kael.
		"entry-patched", "entry-vitals-set", "entry-vitals-set", "entry-patched",
		"turn-passed", "first-turn-begun", "upkeep-paid", "bleeding-check-opened",
		"bleeding-check-rolled",
		"bleeding-damage-rolled")
}
