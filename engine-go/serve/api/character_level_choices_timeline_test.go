package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// AS ESCOLHAS DE NÍVEL mudam com o fato do gesto — a escolha de poder, a troca, o nível descido, a classe que
// entra, sobe e sai —, e o que a situação das escolhas recalcula pelo catálogo grava o fato dela. A linha do tempo
// refaz as tabelas.
func TestTheLevelChoicesChangeWithTheGestureFactAndThePlacement(t *testing.T) {
	f, id := barbaro(t, 3)
	f.charID = id
	inGesture := playerGestureOf(t, f)
	plays := f.s.characterPlays()
	row := func(ctx context.Context) sqlcgen.Character {
		r, err := f.s.gestureTx.Queries(ctx).GetCharacter(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}

	for _, option := range []string{"strength", "wisdom"} {
		if refusal := powerCommand(t, f, id, barbarianIncrease+option, ""); refusal != "" {
			t.Fatalf("escolher %s: %q", option, refusal)
		}
	}
	strength := levelPickRow(t, f, id, "strength")
	if refusal := swapRow(t, f, id, strength.ID, barbarianIncreaseID+"/dexterity"); refusal != "" {
		t.Fatalf("trocar: %q", refusal)
	}
	inGesture("descer de nível", func(ctx context.Context) error {
		dto, err := sheet.Load(ctx, f.s.gestureTx.Queries(ctx), f.s.catalogs, row(ctx))
		if err != nil {
			return err
		}
		loss, _ := sheet.LastLevelOf(dto)
		return plays.LowerLastLevel(ctx, row(ctx), loss)
	})
	inGesture("entrar no guerreiro", func(ctx context.Context) error { return plays.EnterClass(ctx, row(ctx), "Guerreiro") })
	inGesture("subir o guerreiro", func(ctx context.Context) error { return plays.LevelClass(ctx, row(ctx), "Guerreiro", 2) })
	inGesture("descer o guerreiro", func(ctx context.Context) error { return plays.LevelClass(ctx, row(ctx), "Guerreiro", 1) })
	inGesture("tirar o guerreiro", func(ctx context.Context) error { return plays.LeaveClass(ctx, row(ctx), "Guerreiro") })

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	for _, kind := range []string{"power-choices-set", "level-choice-swapped", "level-lowered", "class-entered",
		"class-level-set", "class-left", "level-choices-placed"} {
		if !slices.Contains(kinds, kind) {
			t.Errorf("a linha do tempo não tem %s: %v", kind, kinds)
		}
	}
}

// A SITUAÇÃO DO BOOT grava o fato só na ficha que ela mudou: a que veio sem as automáticas ganha um, e rodar de
// novo não grava nada.
func TestTheBootPlacementRecordsAFactOnlyWhereItChangedTheSheet(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Recruta", "Bárbaro", 2, 0, 0)
	timeline := func() []string {
		recorded, err := journal.TimelineOf(t.Context(), f.s.fixtureWrites(), journal.CharacterTimeline(id))
		if err != nil {
			t.Fatal(err)
		}
		var kinds []string
		for _, fact := range recorded {
			kinds = append(kinds, fact.Kind)
		}
		return kinds
	}
	for range 2 {
		if err := f.s.SyncLevelChoices(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if got := timeline(); !slices.Equal(got, []string{"character-genesis", "level-choices-placed"}) {
		t.Fatalf("o boot, duas vezes, deixou a linha do tempo %v", got)
	}
	f.charID = id
	characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
}
