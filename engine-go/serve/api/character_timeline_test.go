package api

import (
	"encoding/json"
	"fmt"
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

	stored, err := db.CharacterRows(t.Context(), f.s.db, f.charID)
	if err != nil {
		t.Fatal(err)
	}
	inDatabase := map[string][]string{}
	for _, row := range stored {
		inDatabase[row.Table] = append(inDatabase[row.Table], canonicalRow(t, row.Row))
	}
	replayed := map[string][]string{}
	for table, rows := range state.Rows {
		for _, row := range rows {
			replayed[table] = append(replayed[table], row)
		}
	}
	for _, tables := range []map[string][]string{inDatabase, replayed} {
		for table := range tables {
			slices.Sort(tables[table])
		}
	}
	for table := range mergedKeys(inDatabase, replayed) {
		if !slices.Equal(inDatabase[table], replayed[table]) {
			t.Errorf("a ficha refeita da linha do tempo diverge do banco em %s:\nbanco:   %v\nrefeita: %v",
				table, inDatabase[table], replayed[table])
		}
	}
}

func canonicalRow(t *testing.T, raw json.RawMessage) string {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(value)
	return string(body)
}

func mergedKeys(a, b map[string][]string) map[string]bool {
	keys := map[string]bool{}
	for k := range a {
		keys[k] = true
	}
	for k := range b {
		keys[k] = true
	}
	return keys
}
