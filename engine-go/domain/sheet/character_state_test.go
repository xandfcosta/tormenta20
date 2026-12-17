package sheet

import (
	"database/sql"
	"testing"

	"t20engine/infra/db/sqlcgen"
)

// A COLUNA QUE PODE SER NULA sai da ficha refeita com o valor, e o nulo do JSON sai nulo: o nível da escolha de
// nível é nulo nas escolhas da criação e um número nas do nível.
func TestTheRebuiltSheetReadsNullableColumns(t *testing.T) {
	state := &CharacterState{ID: 7, Rows: map[string]map[string]string{"character_level_choices": {
		`{"id":1}`: `{"characterId":7,"estimated":0,"id":1,"kind":"class","level":null,"pick":"","ref":"Guerreiro"}`,
		`{"id":2}`: `{"characterId":7,"estimated":1,"id":2,"kind":"power","level":3,"pick":"x","ref":"Guerreiro"}`,
	}}}
	rows, err := rowsOf[sqlcgen.CharacterLevelChoice](state, "character_level_choices")
	if err != nil {
		t.Fatal(err)
	}
	want := []sqlcgen.CharacterLevelChoice{
		{ID: 1, Characterid: 7, Kind: "class", Ref: "Guerreiro"},
		{ID: 2, Characterid: 7, Level: sql.NullInt64{Int64: 3, Valid: true}, Kind: "power", Ref: "Guerreiro", Pick: "x",
			Estimated: 1},
	}
	if len(rows) != len(want) || rows[0] != want[0] || rows[1] != want[1] {
		t.Fatalf("as escolhas refeitas são\n%+v\nwant\n%+v", rows, want)
	}
}
