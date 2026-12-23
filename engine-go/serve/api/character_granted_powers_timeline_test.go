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
		return choicesWritten(f.s, f.charID, sheet.ChoiceWrite{GrantedPowers: &powers})
	}
	inGesture("escolher dois", set("dom-da-verdade", "coragem-total", "dom-da-verdade"))
	inGesture("os mesmos de novo", set("dom-da-verdade", "coragem-total"))
	inGesture("trocar a ordem e um", set("espada-justiceira", "dom-da-verdade"))
	got, err := sqlcgen.New(f.s.pools.Writes).ListCharacterGrantedPowers(context.Background(), f.charID)
	if err != nil || !slices.Equal(got, []string{"espada-justiceira", "dom-da-verdade"}) {
		t.Errorf("os poderes gravados são %v (%v), e deviam ser a última escolha na ordem dela", got, err)
	}
	inGesture("tirar todos", set())

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	// A primeira escrita situa as escolhas da ficha da bancada, que nasceu sem situar; as outras já a acham situada.
	want := []string{"character-genesis", "granted-powers-set", "level-choices-placed", "granted-powers-set",
		"granted-powers-set"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}

// O CONJUNTO IGUAL CONTINUA IGUAL quando os ids cruzam uma casa decimal: a ficha refeita guarda a linha pela chave
// em texto, que poria o id 10 antes do 9, e a ordem lida tem de ser a da concessão.
func TestTheSameGrantedPowersAcrossADigitAreNotAFact(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	powers := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}
	set := choicesWritten(f.s, f.charID, sheet.ChoiceWrite{GrantedPowers: &powers})
	inGesture("conceder doze", set)
	inGesture("os mesmos doze", set)
	want := []string{"character-genesis", "granted-powers-set", "level-choices-placed"}
	if kinds := timelineKindsOf(t, f); !slices.Equal(kinds, want) {
		t.Fatalf("conceder os mesmos doze virou fato de novo, então a ordem lida não é a da concessão: %v", kinds)
	}
}
