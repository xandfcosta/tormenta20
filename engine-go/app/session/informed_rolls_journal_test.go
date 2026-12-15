package session

import (
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// AS ROLAGENS INFORMADAS DEIXAM UM FATO POR FAIXA — o teste, a magia, o perigo, o disparo —, e o disparo do encanto
// deixa também o que ele cobra: a vez da rodada e o PM, que a linha na fila espelha. O Kael dispara fora da vez
// dele, e por isso não paga a ação padrão.
func TestTheInformedRollsLeaveOneFactPerKindThatReplaysToTheStoredSession(t *testing.T) {
	_, database, queries, sessionID, ownerID := journaledStore(t)
	sheet := &turnSheetDouble{}
	gestureTx := journal.NewGestureTx(database, queries)
	store := NewStore(NewSnapshots(gestureTx), gestureTx, func() string { return "id" }, sheet, sheet, &events.Bus{})
	ctx := journal.WithActor(t.Context(), ownerID)

	steps := []func() error{
		func() error {
			_, err := store.RecordRoll(ctx, sessionID, live.SkillTestRoll{Who: "Kael", Skill: "Percepção", Total: 17})
			return err
		},
		func() error {
			_, err := store.RecordRoll(ctx, sessionID, live.SpellCastRoll{Who: "Kael", Source: "Curar Ferimentos"})
			return err
		},
		func() error {
			_, err := store.RecordRoll(ctx, sessionID, live.HazardRoll{Hazard: "Fosso", Kind: "armadilha"})
			return err
		},
		func() error {
			_, err := store.FireBlast(ctx, sessionID, live.BlastRoll{
				Who: "Kael", Name: "Bola de fogo", AttackerEntryID: "a", TargetEntryID: "b",
				BoostID: "flamejante", PM: 2, CharacterID: 1,
			})
			return err
		},
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds, _ := timelineReplaysToTheStoredSession(t, gestureTx, sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis", "skill-test-rolled", "spell-cast-rolled", "hazard-rolled",
		"blast-fired", "once-per-round-used", "entry-vitals-set",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}
