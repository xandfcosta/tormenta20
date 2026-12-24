package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O DRUIDA NA FORMA PRIMAL QUE CAI INCONSCIENTE volta à forma dele (p62-63) com as duas formas desfeitas: o fato
// apaga a segunda antes da primeira, porque a chave estrangeira a levaria junto e a ficha refeita não.
func TestThePrimalDruidFallingUnconsciousLosesBothForms(t *testing.T) {
	f := newSceneFixture(t)
	q := sqlcgen.New(f.s.pools.Writes)
	ctx := context.Background()
	inGesture := playerGestureOf(t, f)
	inGesture("assumir a forma primal", func(ctx context.Context) error {
		return sheetDecided(f.s, f.charID, wildShapeTaken(engine.WildShape{Form: "felino", Tier: "basica", DamageType: "corte", Second: "urso"}))(ctx)
	})
	inGesture("cair inconsciente", sheetDecided(f.s, f.charID, func(d *sheet.Decision, _ *sheet.CharacterDTO) error {
		return d.ChangeConditions([]string{"inconsciente"}, nil)
	}))
	if shape, _ := q.GetCharacterWildShape(ctx, f.charID); len(shape) > 0 {
		t.Errorf("a forma selvagem ficou depois da inconsciência: %v", shape)
	}
	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	if !slices.Contains(kinds, "wild-shape-reverted") {
		t.Fatalf("a linha do tempo não tem a forma desfeita: %v", kinds)
	}
}

// A FORMA ASSUMIDA, TROCADA E DESFEITA muda com fato: a forma nova sem segunda forma apaga a de antes, e voltar ao
// normal fora da forma não aconteceu.
func TestTheWildShapeIsTakenAndLeftWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	take := func(shape engine.WildShape) func(context.Context) error {
		return func(ctx context.Context) error {
			return sheetDecided(f.s, f.charID, wildShapeTaken(shape))(ctx)
		}
	}
	inGesture("assumir a primal", take(engine.WildShape{Form: "felino", Tier: "basica", DamageType: "corte",
		Second: "urso", WeaponFrom: "urso"}))
	inGesture("trocar para uma forma só", take(engine.WildShape{Form: "lobo", Tier: "basica", DamageType: "perfuracao"}))
	q := sqlcgen.New(f.s.pools.Writes)
	if shape, _ := q.GetCharacterWildShape(context.Background(), f.charID); len(shape) != 1 || shape[0].Form != "lobo" {
		t.Errorf("a forma gravada devia ser o lobo, e é %v", shape)
	}
	if primal, _ := q.GetCharacterWildShapePrimal(context.Background(), f.charID); len(primal) > 0 {
		t.Errorf("a forma só, sem segunda forma, deixou a segunda de antes valendo: %v", primal)
	}
	playerLeavesTheWildShape(t, f, "voltar ao normal")
	playerLeavesTheWildShape(t, f, "voltar de novo")

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "wild-shape-taken", "wild-shape-taken", "wild-shape-left"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}

// playerLeavesTheWildShape volta o personagem do jogador ao normal pelo caso de uso, como a aba Efeitos.
func playerLeavesTheWildShape(t *testing.T, f sceneFixture, what string) {
	t.Helper()
	err := f.s.characterCommands().LeaveWildShape(journal.WithActor(t.Context(), f.player), app.Caller{ID: f.player}, f.charID)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}

// wildShapeTaken é a decisão de assumir a forma `shape` sem custo: a bancada mede a linha do tempo da forma, e o
// PM e a regra do livro são do comando (`character.Commands.TakeWildShape`).
func wildShapeTaken(shape engine.WildShape) func(*sheet.Decision, *sheet.CharacterDTO) error {
	return func(d *sheet.Decision, dto *sheet.CharacterDTO) error { return d.TakeWildShape(dto, shape, 0) }
}
