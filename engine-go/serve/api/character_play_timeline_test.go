package api

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// OS SITUACIONAIS, OS USOS E AS POSTURAS MUDAM COM FATO, e só o que muda vira fato. Ligar o que já está ligado
// não aconteceu; a duração que acaba desliga só o que estava ligado; o uso leva a conta como ficou, e o fim da
// duração a zera; a postura em pé leva o situacional dela, e o descanso derruba as duas. A linha do tempo refaz as
// tabelas da ficha.
func TestTheConditionalsUsesAndStancesChangeWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	inTx := f.s.gestureTx.Queries
	inGesture := func(what string, work func(context.Context) error) {
		t.Helper()
		if err := f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), what, work); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	id := f.charID
	inGesture("ligar o ritual", func(ctx context.Context) error { return sheet.TurnConditionalOn(ctx, inTx(ctx), id, "ritual") })
	inGesture("ligar de novo", func(ctx context.Context) error { return sheet.TurnConditionalOn(ctx, inTx(ctx), id, "ritual") })
	powerAttack := engine.FlagGroupID("ataque-poderoso")
	inGesture("ligar o ataque poderoso", func(ctx context.Context) error {
		return sheet.TurnConditionalOn(ctx, inTx(ctx), id, powerAttack)
	})
	inGesture("conjurar gasta o ritual", func(ctx context.Context) error {
		return sheet.TurnConditionalOff(ctx, inTx(ctx), id, "ritual")
	})
	inGesture("a vez acaba", func(ctx context.Context) error {
		return sheet.ExpireConditionals(ctx, inTx(ctx), id, []string{engine.SwitchEndsTurn},
			[]string{"ritual", powerAttack})
	})
	inGesture("usar o poder", func(ctx context.Context) error { return sheet.UsePower(ctx, inTx(ctx), id, "furia", "scene") })
	inGesture("usar de novo", func(ctx context.Context) error { return sheet.UsePower(ctx, inTx(ctx), id, "furia", "scene") })
	uses, err := f.s.queries.ListCharacterPowerUses(t.Context(), id)
	if err != nil || len(uses) != 1 || uses[0].Used != 2 {
		t.Fatalf("dois usos de cena deviam contar 2: %+v (%v)", uses, err)
	}
	inGesture("entrar na fúria", func(ctx context.Context) error { return sheet.EnterStance(ctx, inTx(ctx), id, "furia", 1, 2) })
	inGesture("entrar na guarda", func(ctx context.Context) error { return sheet.EnterStance(ctx, inTx(ctx), id, "guarda", 0, 0) })
	inGesture("sair da guarda", func(ctx context.Context) error { return sheet.LeaveStance(ctx, inTx(ctx), id, "guarda") })
	inGesture("sair de novo", func(ctx context.Context) error { return sheet.LeaveStance(ctx, inTx(ctx), id, "guarda") })
	inGesture("a cena acaba", func(ctx context.Context) error {
		if err := sheet.DropStances(ctx, inTx(ctx), id); err != nil {
			return err
		}
		return sheet.ResetPowerUses(ctx, inTx(ctx), id, "scene")
	})
	if on, err := f.s.queries.ListCharacterConditionals(t.Context(), id); err != nil || len(on) != 0 {
		t.Fatalf("o fim da cena devia deixar todos os situacionais desligados: %v (%v)", on, err)
	}

	var payload string
	if err := f.s.db.QueryRow(`SELECT payload FROM facts WHERE characterId = ? AND kind = 'conditionals-expired'`,
		id).Scan(&payload); err != nil {
		t.Fatalf("ler o fato do fim da vez: %v", err)
	}
	var expired sheet.ConditionalsExpired
	if err := json.Unmarshal([]byte(payload), &expired); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(expired.Conditionals, []string{powerAttack}) {
		t.Fatalf("o fim da vez devia expirar só o que estava ligado: %v", expired.Conditionals)
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "conditional-turned-on", "conditional-turned-on", "conditional-turned-off",
		"conditionals-expired", "power-used", "power-used", "stance-entered", "stance-entered", "stance-left",
		"stances-dropped", "power-uses-reset"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
