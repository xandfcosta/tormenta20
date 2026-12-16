package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// O DRUIDA NA FORMA PRIMAL QUE CAI INCONSCIENTE volta à forma dele (p62-63) com as duas formas desfeitas: o fato
// apaga a segunda antes da primeira, porque a chave estrangeira a levaria junto e a ficha refeita não.
func TestThePrimalDruidFallingUnconsciousLosesBothForms(t *testing.T) {
	f := newSceneFixture(t)
	q := sqlcgen.New(f.s.db)
	ctx := context.Background()
	if err := q.SaveCharacterWildShape(ctx, sqlcgen.SaveCharacterWildShapeParams{
		Characterid: f.charID, Form: "felino", Tier: "basica", Damagetype: "corte",
	}); err != nil {
		t.Fatal(err)
	}
	if err := q.SaveCharacterWildShapePrimal(ctx, sqlcgen.SaveCharacterWildShapePrimalParams{
		Characterid: f.charID, Secondform: "urso",
	}); err != nil {
		t.Fatal(err)
	}
	playerGestureOf(t, f)("cair inconsciente", func(ctx context.Context) error {
		return sheet.ChangeConditions(ctx, f.s.gestureTx.Queries(ctx), f.charID, []string{"inconsciente"}, nil)
	})
	if shape, _ := q.GetCharacterWildShape(ctx, f.charID); len(shape) > 0 {
		t.Errorf("a forma selvagem ficou depois da inconsciência: %v", shape)
	}
	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	if !slices.Contains(kinds, "wild-shape-reverted") {
		t.Fatalf("a linha do tempo não tem a forma desfeita: %v", kinds)
	}
}
