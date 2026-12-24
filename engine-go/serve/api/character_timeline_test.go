package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"t20engine/app/character"
	"t20engine/infra/db"
	"t20engine/infra/journal"
)

// A LINHA DO TEMPO DO PERSONAGEM REFAZ A FICHA DO BANCO.
//
// Os gestos de condição passam pelas rotas de verdade — o toque na ficha, o Inconsciente que desfaz a forma
// selvagem, o toque que tira —, e a linha do tempo que eles deixaram, aplicada da gênese em diante, tem de dar as
// mesmas linhas que as tabelas da ficha têm. É a prova de que a aplicação em memória (`ApplyCharacterFact`) e a
// projeção nas tabelas dizem a mesma coisa, e de que o fato diz quem fez o gesto.
func TestTheCharacterTimelineReplaysToTheStoredSheet(t *testing.T) {
	f := newSceneFixture(t)
	// A forma selvagem gravada ANTES do diário é parte da gênese, e é ela que o Inconsciente desfaz.
	if _, err := f.s.pools.Writes.ExecContext(t.Context(), `INSERT INTO character_wild_shape (characterId, form, tier, damageType)
		VALUES (?, 'feroz', 'normal', 'corte')`, f.charID); err != nil {
		t.Fatal(err)
	}
	restartTimelineOf(t, f.s, f.charID)
	for _, condition := range []string{"atordoado", "inconsciente", "atordoado"} {
		if rec := f.requests(t, f.player, http.MethodPost,
			fmt.Sprintf("/personagens/%d/efeitos/condicao/%s", f.charID, condition), ""); rec.Code != http.StatusOK {
			t.Fatalf("tocar %s pela ficha deu %d: %s", condition, rec.Code, rec.Body.String())
		}
	}

	kinds := characterTimelineReplaysToTheStoredSheet(t, f, func(actor int64, kind string) {
		if kind == "character-genesis" {
			return
		}
		if actor != f.player {
			t.Errorf("o fato %s diz que quem fez foi a conta %d, e foi o jogador %d", kind, actor, f.player)
		}
	})
	want := []string{"character-genesis", "condition-marked", "condition-marked", "wild-shape-reverted", "condition-cleared"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem %v, e os três toques dão %v", kinds, want)
	}
}

// characterTimelineReplaysToTheStoredSheet aplica a linha do tempo do personagem da gênese em diante e a compara
// com as tabelas da ficha, na forma canônica da gênese. Devolve os kinds, e confere quem fez cada fato pela
// função que recebe.
// playerGestureOf abre, a cada chamada, um gesto com o jogador da fixture como ator, e reprova com o nome do passo
// que falhou: é como os testes de linha do tempo da ficha gravam cada decisão.
func playerGestureOf(t *testing.T, f sceneFixture) func(what string, work func(context.Context) error) {
	return func(what string, work func(context.Context) error) {
		t.Helper()
		if err := f.s.gestureTx.Do(journal.WithActor(t.Context(), f.player), what, work); err != nil {
			t.Fatalf("%s: %v", what, err)
		}
	}
}

func characterTimelineReplaysToTheStoredSheet(t *testing.T, f sceneFixture, actorIs func(actor int64, kind string)) []string {
	t.Helper()
	recorded, err := journal.TimelineOf(t.Context(), f.s.fixtureWrites(), journal.CharacterTimeline(f.charID))
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	rebuilt := character.NewRebuiltSheet()
	for _, fact := range recorded {
		kinds = append(kinds, fact.Kind)
		actorIs(fact.ActorID, fact.Kind)
		decoded, err := character.DecodeSheetFact(fact.Kind, fact.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if err := character.ApplySheetFact(rebuilt, decoded, fact.RecordedAt); err != nil {
			t.Fatalf("aplicar o fato %s: %v", fact.Kind, err)
		}
	}

	// O banco passa pela mesma gênese, para as duas fichas se compararem na forma canônica dela.
	stored, err := db.SheetRows.Rows(t.Context(), f.s.pools.Writes, f.charID)
	if err != nil {
		t.Fatal(err)
	}
	inDatabase := character.NewRebuiltSheet()
	if err := character.ApplySheetFact(inDatabase, character.CharacterGenesis{Rows: stored}, ""); err != nil {
		t.Fatal(err)
	}
	want, got := sheetFields(t, inDatabase), sheetFields(t, rebuilt)
	for field := range want {
		if want[field] != got[field] {
			t.Errorf("a ficha refeita da linha do tempo diverge do banco em %s:\nbanco:   %s\nrefeita: %s",
				field, want[field], got[field])
		}
	}
	return kinds
}

// sheetFields é a ficha campo a campo, em JSON. A lista vazia e a nula são a mesma: a ficha que perdeu o último item
// tem a primeira, e a que nunca teve um, a segunda.
func sheetFields(t *testing.T, state *character.RebuiltSheet) map[string]string {
	t.Helper()
	text, err := json.Marshal(state.CharacterState)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(text, &fields); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for field, value := range fields {
		out[field] = strings.ReplaceAll(strings.ReplaceAll(string(value), ":[]", ":null"), "[]", "null")
	}
	return out
}
