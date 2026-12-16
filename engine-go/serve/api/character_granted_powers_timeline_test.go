package api

import (
	"context"
	"slices"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// OS PODERES CONCEDIDOS mudam com um fato que leva o CONJUNTO, na ordem da escolha; o conjunto igual ao gravado
// não aconteceu, e o repetido entra uma vez.
func TestTheGrantedPowersChangeAsASetWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	set := func(powers ...string) func(context.Context) error {
		return func(ctx context.Context) error {
			return sheet.SetGrantedPowers(ctx, f.s.gestureTx.Queries(ctx), f.charID, powers)
		}
	}
	inGesture("escolher dois", set("dom-da-verdade", "coragem-total", "dom-da-verdade"))
	inGesture("os mesmos de novo", set("dom-da-verdade", "coragem-total"))
	inGesture("trocar a ordem e um", set("espada-justiceira", "dom-da-verdade"))
	got, err := sqlcgen.New(f.s.db).ListCharacterGrantedPowers(context.Background(), f.charID)
	if err != nil || !slices.Equal(got, []string{"espada-justiceira", "dom-da-verdade"}) {
		t.Errorf("os poderes gravados são %v (%v), e deviam ser a última escolha na ordem dela", got, err)
	}
	inGesture("tirar todos", set())

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "granted-powers-set", "granted-powers-set", "granted-powers-set"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
