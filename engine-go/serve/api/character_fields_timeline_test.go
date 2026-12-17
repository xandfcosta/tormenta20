package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// OS CAMPOS DA FICHA mudam com fato: os atributos, o dinheiro, as proficiências e as escolhas em coluna, só as
// que mudaram. O valor igual ao gravado não aconteceu.
func TestTheSheetFieldsChangeWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	row := func(ctx context.Context) sqlcgen.Character {
		r, err := f.s.gestureTx.Queries(ctx).GetCharacter(ctx, f.charID)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	q := func(ctx context.Context) *sqlcgen.Queries { return f.s.gestureTx.Queries(ctx) }
	khalmyr, origin := "khalmyr", `["a"]`

	inGesture("mudar a força", func(ctx context.Context) error {
		attrs := sheet.AttributesOf(row(ctx))
		attrs.Strength = 4
		return sheet.SetAttributes(ctx, q(ctx), f.charID, attrs)
	})
	inGesture("a mesma força", func(ctx context.Context) error {
		return sheet.SetAttributes(ctx, q(ctx), f.charID, sheet.AttributesOf(row(ctx)))
	})
	inGesture("receber dinheiro", func(ctx context.Context) error { return sheet.SetTibar(ctx, q(ctx), f.charID, 250) })
	inGesture("o mesmo dinheiro", func(ctx context.Context) error { return sheet.SetTibar(ctx, q(ctx), f.charID, 250) })
	inGesture("proficiências", func(ctx context.Context) error {
		return sheet.SetProficiencies(ctx, q(ctx), f.charID, []string{"escudos"})
	})
	inGesture("devoção e origem", func(ctx context.Context) error {
		return sheet.SetSheetChoices(ctx, q(ctx), f.charID, sheet.SheetChoicesSet{God: &khalmyr, OriginChoices: &origin})
	})
	inGesture("a mesma devoção", func(ctx context.Context) error {
		return sheet.SetSheetChoices(ctx, q(ctx), f.charID, sheet.SheetChoicesSet{God: &khalmyr})
	})
	stored := row(context.Background())
	if stored.Strength != 4 || stored.Tibar != 250 || stored.God.String != "khalmyr" || stored.Originchoices != origin {
		t.Errorf("a ficha gravada ficou força %d, T$ %v, deus %q, origem %q", stored.Strength, stored.Tibar,
			stored.God.String, stored.Originchoices)
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "attributes-set", "tibar-set", "proficiencies-set", "sheet-choices-set"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
