package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// OS INTERRUPTORES, OS USOS E AS POSTURAS MUDAM COM FATO, e só o que muda vira fato. Ligar o que já está ligado
// não aconteceu; a duração que acaba desliga só o que estava ligado; o uso leva a conta como ficou, e o fim da
// duração a zera; a postura em pé leva o interruptor dela, e o descanso derruba as duas. A linha do tempo refaz as
// tabelas da ficha.
func TestTheSwitchesUsesAndStancesChangeWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	inTx := f.s.gestureTx.Queries
	inGesture := func(what string, work func(context.Context) error) {
		t.Helper()
		if err := f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), what, work); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	id := f.charID
	inGesture("ligar o ritual", func(ctx context.Context) error { return sheet.TurnSwitchOn(ctx, inTx(ctx), id, "ritual") })
	inGesture("ligar de novo", func(ctx context.Context) error { return sheet.TurnSwitchOn(ctx, inTx(ctx), id, "ritual") })
	inGesture("ligar o desarmado", func(ctx context.Context) error {
		return sheet.TurnSwitchOn(ctx, inTx(ctx), id, "desarmado")
	})
	inGesture("conjurar gasta o ritual", func(ctx context.Context) error {
		return sheet.TurnSwitchOff(ctx, inTx(ctx), id, "ritual")
	})
	inGesture("a vez acaba", func(ctx context.Context) error {
		return sheet.ExpireSwitches(ctx, inTx(ctx), id, []string{engine.SwitchEndsTurn}, []string{"ritual", "desarmado"})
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
		t.Fatalf("o fim da cena devia deixar todos os interruptores desligados: %v (%v)", on, err)
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "switch-turned-on", "switch-turned-on", "switch-turned-off",
		"switches-expired", "power-used", "power-used", "stance-entered", "stance-entered", "stance-left",
		"stances-dropped", "power-uses-reset"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
