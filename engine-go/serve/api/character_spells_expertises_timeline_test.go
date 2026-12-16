package api

import (
	"context"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/sheet"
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
		{"treinar a iniciativa", func(ctx context.Context) error {
			return sheet.ToggleExpertiseTraining(ctx, inTx(ctx), id, "Iniciativa")
		}},
		{"trocar o atributo", func(ctx context.Context) error {
			return sheet.SetExpertiseAttribute(ctx, inTx(ctx), id, "Iniciativa", "wisdom")
		}},
		{"inventar o ferreiro", func(ctx context.Context) error {
			return sheet.AddCustomExpertise(ctx, inTx(ctx), id, "Ferreiro", "strength")
		}},
		{"apagar o ferreiro", func(ctx context.Context) error {
			return sheet.RemoveCustomExpertise(ctx, inTx(ctx), id, "Ferreiro")
		}},
	}
	for _, step := range steps {
		inGesture(step.what, step.work)
	}
	for refusal, work := range map[string]func(context.Context) error{
		"já está no grimório": func(ctx context.Context) error {
			_, err := sheet.LearnSpell(ctx, inTx(ctx), id, "bola-de-fogo")
			return err
		},
		"é uma perícia do livro": func(ctx context.Context) error {
			return sheet.RemoveCustomExpertise(ctx, inTx(ctx), id, "Iniciativa")
		},
		"não é desta ficha": func(ctx context.Context) error {
			return sheet.SetExpertiseAttribute(ctx, inTx(ctx), id, "Navegação", "wisdom")
		},
	} {
		err := f.s.gestureTx.Do(t.Context(), refusal, work)
		if err == nil || !strings.Contains(err.Error(), refusal) {
			t.Errorf("devia recusar com %q, e deu %v", refusal, err)
		}
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	want := []string{"character-genesis", "spell-learned", "spell-learned", "spell-memorized", "spell-forgotten",
		"expertise-training-set", "expertise-attribute-set", "custom-expertise-added", "custom-expertise-removed"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
