package session

import (
	"context"
	"errors"
	"strings"
	"testing"

	"t20engine/domain/live"
	"t20engine/infra/journal"
)

// OS GESTOS DO GOLPE DEIXAM UM FATO POR GESTO, só com o que ele decidiu (decisão do dono): a proposta e o recibo
// do que ela pagou, o rolar de novo, a decisão do mestre, a dose, a linha do dano, o dano e o rolado de novo, o ✓
// e o que a decisão abre na vez; e o cancelamento, com um fato por devolução. O Ogro está na vez e ataca o Kael:
// um golpe cancelado, o golpe de agredir que vai até o ✓, o ataque extra que ele abre (cancelado), a manobra da
// mão de uma magia, que cobra o movimento, e a manobra em seguida que ela abre (cancelada).
func TestTheAttackGesturesLeaveOneFactPerGestureThatReplaysToTheStoredSession(t *testing.T) {
	store, database, _, sessionID, ownerID := journaledStore(t)
	ctx := journal.WithActor(t.Context(), ownerID)
	gm := live.Attacker{UserID: ownerID, Role: "gm"}

	strike := live.PendingAttack{
		AttackerEntryID: "b", TargetEntryID: "a", Weapon: "Clava", Roll: 14, Total: 19, ByUserID: ownerID,
		OpensExtra: true, Dose: &live.AttackDose{ItemID: 404, CatalogID: "clava"},
	}
	toRoll := &live.DamageToRoll{Dice: []live.DiceGroup{{Count: 1, Faces: 6}}, Lines: []live.DamageLine{
		{ID: "normal", Label: "normal", Dice: []live.DiceGroup{{Count: 1, Faces: 6}}},
		{ID: "chave", Label: "Chave", Dice: []live.DiceGroup{{Count: 1, Faces: 8}}, Bonus: 1},
	}}
	// O DANO SE MONTA COMO O `app/combat` O MONTA: sobre o golpe lido da mesa. Ele é zero — a RD comeu tudo —, e o
	// ✓ não passa pela ficha do Kael, que esta bancada não tem.
	onTheTable := func() live.PendingAttack {
		state, err := store.State(ctx, sessionID)
		if err != nil || state.PendingAttack == nil {
			t.Fatalf("ler o golpe na mesa: %v", err)
		}
		return *state.PendingAttack
	}
	rollDamage := func() error {
		rolled := onTheTable()
		rolled.Dice, rolled.Faces, rolled.RawDamage, rolled.Absorbed = []int{2}, 8, 3, 3
		_, err := store.RecordAttackDamage(ctx, sessionID, gm, rolled)
		return err
	}
	rerollDamage := func() error {
		rerolled := onTheTable()
		rerolled.Dice, rerolled.DamageRerolledFrom = []int{1}, rerolled.Dice
		_, err := store.RerollAttackDamage(ctx, sessionID, gm, rerolled)
		return err
	}
	hand := live.PendingAttack{
		AttackerEntryID: "b", TargetEntryID: "a", Weapon: "Mão Poderosa", Roll: 11, Total: 18, ByUserID: ownerID,
		Hand: true, Maneuver: &live.ManeuverRoll{},
		FollowUps: []live.FollowUp{{PowerID: "lutador-de-chao", Name: "Derrubar", On: live.RulingSuccess}},
	}

	rerolledDie := strike
	rerolledDie.Roll, rerolledDie.Total, rerolledDie.Dose = 17, 22, nil
	rerolledDie.Rerolls = []live.DieReroll{{Name: "Sortudo"}}
	extra := live.PendingAttack{
		AttackerEntryID: "b", TargetEntryID: "a", Weapon: "Garras", Roll: 9, Total: 13, ByUserID: ownerID,
		ExtraOf: "garras", ExtraLimit: 1,
	}
	followUp := live.PendingAttack{
		AttackerEntryID: "b", TargetEntryID: "a", Weapon: "Derrubar", Roll: 12, Total: 16, ByUserID: ownerID,
		Maneuver: &live.ManeuverRoll{}, FollowUpOf: &hand.FollowUps[0],
	}
	cancel := func() error { _, err := store.CancelAttack(ctx, sessionID, gm); return err }

	steps := []func() error{
		func() error { _, err := store.ProposeAttack(ctx, sessionID, strike); return err },
		func() error { _, err := store.RerollAttack(ctx, sessionID, rerolledDie); return err },
		cancel,
		func() error { _, err := store.ProposeAttack(ctx, sessionID, strike); return err },
		func() error { _, err := store.RuleAttack(ctx, sessionID, gm, live.RulingHit, toRoll); return err },
		func() error { _, err := store.ChooseDamageLine(ctx, sessionID, gm, "chave"); return err },
		rollDamage,
		rerollDamage,
		func() error { _, err := store.CommitAttack(ctx, sessionID, gm, noPieceIsHit); return err },
		func() error { _, err := store.ProposeAttack(ctx, sessionID, extra); return err },
		cancel,
		func() error { _, err := store.ProposeAttack(ctx, sessionID, hand); return err },
		func() error { _, err := store.RuleManeuver(ctx, sessionID, gm, live.RulingSuccess); return err },
		func() error { _, err := store.ProposeAttack(ctx, sessionID, followUp); return err },
		cancel,
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("gesto %d: %v", i+1, err)
		}
	}

	kinds := timelineReplaysToTheStoredSession(t, journal.NewGestureTx(database), sessionID, ownerID)
	want := strings.Join([]string{
		"session-genesis",
		"attack-proposed", "turn-actions-spent", "attack-paid",
		"attack-rerolled",
		"attack-cancelled", "turn-actions-spent",
		"attack-proposed", "turn-actions-spent", "attack-paid",
		"attack-ruled", "attack-dose-spent",
		"damage-line-chosen", "attack-damage-rolled", "attack-damage-rerolled",
		"attack-cleared", "extra-strike-opened",
		"attack-proposed", "extra-strike-taken", "attack-paid",
		"attack-cancelled", "extra-strike-given-back",
		"attack-proposed", "turn-actions-spent", "attack-paid",
		"maneuver-ruled", "follow-up-opened",
		"attack-proposed", "follow-up-taken", "attack-paid",
		"attack-cancelled", "follow-up-opened",
	}, ", ")
	if got := strings.Join(kinds, ", "); got != want {
		t.Errorf("a linha do tempo tem\n%s\nwant\n%s", got, want)
	}
}

// noPieceIsHit é o mapa do golpe contra uma linha da fila: nenhuma peça leva o dano.
func noPieceIsHit(context.Context, string, int) error {
	return errors.New("o golpe contra a linha da fila chegou ao tabuleiro")
}
