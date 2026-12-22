package api

import (
	"slices"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O GRIMÓRIO E AS PERÍCIAS MUDAM COM FATO, um por decisão, e a linha do tempo refaz as tabelas. Esquecer o que não
// se sabe não aconteceu; aprender o que já se sabe, memorizar sem ser mago, trocar o atributo da perícia que a
// ficha não tem e apagar uma do livro recusam.
func TestTheSpellbookAndTheExpertisesChangeWithAFact(t *testing.T) {
	f := newSceneFixture(t)
	id := f.charID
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
	fireball, err := commands.LearnSpell(asPlayer, player, id, "bola-de-fogo")
	done("aprender a bola de fogo", err)
	_, err = commands.LearnSpell(asPlayer, player, id, "luz")
	done("aprender a luz", err)
	refused("só o mago memoriza", commands.ToggleMemorized(asPlayer, player, id, "bola-de-fogo"))
	done("esquecer a luz", commands.ForgetSpell(asPlayer, player, id, "luz"))
	done("esquecer de novo", commands.ForgetSpell(asPlayer, player, id, "luz"))
	done("treinar a iniciativa", commands.ToggleTraining(asPlayer, player, id, "Iniciativa"))
	done("trocar o atributo", commands.SwapAttribute(asPlayer, player, id, "Iniciativa", "wisdom"))
	_, err = commands.AddCraft(asPlayer, player, id, "Ferreiro", "strength")
	done("inventar o ferreiro", err)
	_, err = commands.AddCraft(asPlayer, player, id, "Ferreiro", "wisdom")
	refused("esta ficha já tem", err)
	done("apagar o ferreiro", commands.RemoveCraft(asPlayer, player, id, "Ferreiro"))
	_, err = commands.LearnSpell(asPlayer, player, id, "bola-de-fogo")
	refused("já está no grimório", err)
	refused("é uma perícia do livro", commands.RemoveCraft(asPlayer, player, id, "Iniciativa"))
	refused("não é desta ficha", commands.SwapAttribute(asPlayer, player, id, "Navegação", "wisdom"))

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(int64, string) {})
	// O ID QUE O APRENDER DEVOLVE é o da linha gravada (ADR 0016), e não o id da decisão.
	spells, err := f.s.fixtureWrites().ListSpellsByCharacter(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(spells, func(s sqlcgen.ListSpellsByCharacterRow) bool {
		return s.ID == fireball && s.Catalogspellid == "bola-de-fogo"
	}) {
		t.Errorf("aprender a bola de fogo devolveu o id %d, e o grimório gravado é %v", fireball, spells)
	}
	want := []string{"character-genesis", "spell-learned", "spell-learned", "spell-forgotten",
		"expertise-training-set", "expertise-attribute-set", "custom-expertise-added", "custom-expertise-removed"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem\n%v\nwant\n%v", kinds, want)
	}
}
