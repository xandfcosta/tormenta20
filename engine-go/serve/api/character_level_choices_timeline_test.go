package api

import (
	"fmt"
	"slices"
	"testing"

	"t20engine/app"
	"t20engine/infra/journal"
)

// AS ESCOLHAS DE NÍVEL mudam com o fato do gesto — a escolha de poder, a troca, o nível descido, a classe que
// entra, sobe e sai —, e o que a situação das escolhas recalcula pelo catálogo grava o fato dela. A linha do tempo
// refaz as tabelas.
func TestTheLevelChoicesChangeWithTheGestureFactAndThePlacement(t *testing.T) {
	f, id := barbaro(t, 3)
	f.charID = id

	for _, option := range []string{"strength", "wisdom"} {
		if refusal := powerCommand(t, f, id, barbarianIncrease+option, ""); refusal != "" {
			t.Fatalf("escolher %s: %q", option, refusal)
		}
	}
	strength := levelPickRow(t, f, id, "strength")
	if refusal := swapRow(t, f, id, strength.ID, barbarianIncreaseID+"/dexterity"); refusal != "" {
		t.Fatalf("trocar: %q", refusal)
	}
	commands, player := f.s.characterCommands(), app.Caller{ID: f.player}
	asPlayer := journal.WithActor(t.Context(), f.player)
	done := func(what string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
	done("descer de nível", commands.ChangeLevel(asPlayer, player, id, "Bárbaro", -1))
	done("entrar no guerreiro", commands.EnterClass(asPlayer, player, id, "Guerreiro"))
	done("subir o guerreiro", commands.ChangeLevel(asPlayer, player, id, "Guerreiro", +1))
	done("descer o guerreiro", commands.ChangeLevel(asPlayer, player, id, "Guerreiro", -1))
	done("tirar o guerreiro", commands.ChangeLevel(asPlayer, player, id, "Guerreiro", -1))
	// A linha nova nasce na decisão com um id provisório, e a gravação o troca pelo da tabela. O provisório que
	// chegasse ao banco não quebraria nada de imediato: o próximo id cunhado seria o dele mais um, e todo id dali em
	// diante pareceria provisório.
	if provisional := countRows(t, f.s, fmt.Sprintf(
		"SELECT COUNT(*) FROM character_level_choices WHERE characterId = %d AND id >= %d", id, int64(1)<<50,
	)); provisional > 0 {
		t.Errorf("%d escolhas de nível foram gravadas com o id provisório da decisão", provisional)
	}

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
