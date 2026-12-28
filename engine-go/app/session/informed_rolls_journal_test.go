package session

import (
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// AS ROLAGENS INFORMADAS DEIXAM UM FATO POR FAIXA — o teste, a magia, o perigo, o disparo —, e o disparo do encanto
// deixa também a vez da rodada que ele gasta. O PM sai da ficha e fica na linha do tempo dela. O Kael dispara fora da
// vez dele, e por isso não paga a ação padrão.
func TestTheInformedRollsLeaveOneFactPerKindThatReplaysToTheStoredSession(t *testing.T) {
	_, database, _, sessionID, ownerID := journaledStore(t)
	gestureTx := journal.NewGestureTx(database)
	store := storeOverSheets(NewSnapshots(gestureTx), gestureTx, alwaysID("id"))
	ctx := journal.WithActor(t.Context(), ownerID)

	land := landsIn(t)
	land(store.RecordRoll(ctx, sessionID, live.SkillTestRoll{Who: "Kael", Skill: "Percepção", Total: 17}))
	land(store.RecordRoll(ctx, sessionID, live.SpellCastRoll{Who: "Kael", Source: "Curar Ferimentos"}))
	land(store.RecordRoll(ctx, sessionID, live.HazardRoll{Hazard: "Fosso", Kind: "armadilha"}))
	land(store.FireBlast(ctx, sessionID, live.BlastRoll{
		Who: "Kael", Name: "Bola de fogo", AttackerEntryID: "a", TargetEntryID: "b",
		BoostID: "flamejante", PM: 2, CharacterID: 1,
	}))

	timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID,
		"session-genesis", "skill-test-rolled", "spell-cast-rolled", "hazard-rolled",
		"blast-fired", "once-per-round-used")
}
