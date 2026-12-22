package api

import (
	"context"
	"slices"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// O GRIMÓRIO E AS PERÍCIAS MUDAM COM FATO, um por decisão, e a linha do tempo refaz as tabelas. Esquecer o que não
// se sabe não aconteceu; aprender o que já se sabe, trocar o atributo da perícia que a ficha não tem e apagar uma
// do livro recusam.
func TestTheSpellbookAndTheExpertisesChangeWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	inGesture := playerGestureOf(t, f)
	inTx := f.s.gestureTx.Queries
	id := f.charID
	var fireball int64
	steps := []struct {
		what string
		work func(context.Context) error
	}{
		{"aprender a bola de fogo", func(ctx context.Context) (err error) {
			fireball, err = sheet.LearnSpell(ctx, inTx(ctx), id, "bola-de-fogo")
			return err
		}},
		{"aprender a luz", func(ctx context.Context) (err error) {
			_, err = sheet.LearnSpell(ctx, inTx(ctx), id, "luz")
			return err
		}},
		{"memorizar", func(ctx context.Context) error { return sheet.SetSpellMemorized(ctx, inTx(ctx), id, fireball, true) }},
		{"esquecer a luz", func(ctx context.Context) error { return sheet.ForgetSpell(ctx, inTx(ctx), id, "luz") }},
		{"esquecer de novo", func(ctx context.Context) error { return sheet.ForgetSpell(ctx, inTx(ctx), id, "luz") }},
	}
	for _, step := range steps {
		inGesture(step.what, step.work)
	}
	commands, player := f.s.characterCommands(), app.Caller{ID: f.player}
	asPlayer := journal.WithActor(t.Context(), f.player)
	done := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	refused := func(refusal string, err error) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), refusal) {
			t.Errorf("devia recusar com %q, e deu %v", refusal, err)
		}
	}
	done("treinar a iniciativa", commands.ToggleTraining(asPlayer, player, id, "Iniciativa"))
	done("trocar o atributo", commands.SwapAttribute(asPlayer, player, id, "Iniciativa", "wisdom"))
	done("inventar o ferreiro", commands.AddCraft(asPlayer, player, id, "Ferreiro", "strength"))
	refused("esta ficha já tem", commands.AddCraft(asPlayer, player, id, "Ferreiro", "wisdom"))
	done("apagar o ferreiro", commands.RemoveCraft(asPlayer, player, id, "Ferreiro"))
	refused("já está no grimório", f.s.gestureTx.Do(t.Context(), "aprender de novo", func(ctx context.Context) error {
		_, err := sheet.LearnSpell(ctx, inTx(ctx), id, "bola-de-fogo")
		return err
	}))
	refused("é uma perícia do livro", commands.RemoveCraft(asPlayer, player, id, "Iniciativa"))
	refused("não é desta ficha", commands.SwapAttribute(asPlayer, player, id, "Navegação", "wisdom"))

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "spell-learned", "spell-learned", "spell-memorized", "spell-forgotten",
		"expertise-training-set", "expertise-attribute-set", "custom-expertise-added", "custom-expertise-removed"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
