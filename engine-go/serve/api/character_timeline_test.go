package api

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"

	"t20engine/domain/sheet"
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
	if _, err := f.s.db.ExecContext(t.Context(), `INSERT INTO character_wild_shape (characterId, form, tier, damageType)
		VALUES (?, 'feroz', 'normal', 'corte')`, f.charID); err != nil {
		t.Fatal(err)
	}
	for _, condition := range []string{"atordoado", "inconsciente", "atordoado"} {
		if rec := f.requests(t, f.player, http.MethodPost,
			fmt.Sprintf("/personagens/%d/efeitos/condicao/%s", f.charID, condition), ""); rec.Code != http.StatusOK {
			t.Fatalf("tocar %s pela ficha deu %d: %s", condition, rec.Code, rec.Body.String())
		}
	}

	recorded, err := journal.TimelineOf(t.Context(), f.s.queries, journal.CharacterTimeline(f.charID))
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	state := sheet.CharacterState{}
	for _, fact := range recorded {
		kinds = append(kinds, fact.Kind)
		if fact.ActorID != f.player {
			t.Errorf("o fato %s diz que quem fez foi a conta %d, e foi o jogador %d", fact.Kind, fact.ActorID, f.player)
		}
		decoded, err := sheet.DecodeCharacterFact(fact.Kind, fact.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if err := sheet.ApplyCharacterFact(&state, decoded); err != nil {
			t.Fatalf("aplicar o fato %s: %v", fact.Kind, err)
		}
	}
	want := []string{"character-genesis", "condition-marked", "condition-marked", "wild-shape-reverted", "condition-cleared"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("a linha do tempo tem %v, e os três toques dão %v", kinds, want)
	}

	// O banco passa pela mesma gênese, para as duas fichas se compararem na forma canônica dela.
	stored, err := db.CharacterRows(t.Context(), f.s.db, f.charID)
	if err != nil {
		t.Fatal(err)
	}
	inDatabase := sheet.CharacterState{}
	if err := sheet.ApplyCharacterFact(&inDatabase, sheet.CharacterGenesis{Rows: stored}); err != nil {
		t.Fatal(err)
	}
	for table := range mergedTables(inDatabase.Rows, state.Rows) {
		if !maps.Equal(inDatabase.Rows[table], state.Rows[table]) {
			t.Errorf("a ficha refeita da linha do tempo diverge do banco em %s:\nbanco:   %v\nrefeita: %v",
				table, slices.Sorted(maps.Values(inDatabase.Rows[table])), slices.Sorted(maps.Values(state.Rows[table])))
		}
	}
}

func mergedTables(a, b map[string]map[string]string) map[string]bool {
	tables := map[string]bool{}
	for table := range a {
		tables[table] = true
	}
	for table := range b {
		tables[table] = true
	}
	return tables
}
