package db

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// expectedSheetTriggers são os três gatilhos que uma tabela da ficha tem de ter, pelo nome.
func expectedSheetTriggers(shape SheetShape) map[string]string {
	table, columns, key := shape.Table, shape.Columns, shape.Key
	insert := fmt.Sprintf("INSERT INTO sheet_rows (tbl, op, characterId, keyJson, oldKeyJson, rowJson, oldJson) "+
		"VALUES ('%s', '%%s', %%s, %%s, %%s, %%s, %%s);", table)
	return map[string]string{
		table + "_journal_insert": fmt.Sprintf("CREATE TRIGGER %s_journal_insert AFTER INSERT ON %s BEGIN\n  %s\nEND", table, table,
			fmt.Sprintf(insert, "insert", shape.HeroOf("NEW"), JSONOf("NEW", key), "NULL", JSONOf("NEW", columns), "NULL")),
		table + "_journal_update": fmt.Sprintf("CREATE TRIGGER %s_journal_update AFTER UPDATE ON %s BEGIN\n  %s\nEND", table, table,
			fmt.Sprintf(insert, "update", shape.HeroOf("NEW"), JSONOf("NEW", key), JSONOf("OLD", key), JSONOf("NEW", columns), JSONOf("OLD", columns))),
		table + "_journal_delete": fmt.Sprintf("CREATE TRIGGER %s_journal_delete AFTER DELETE ON %s BEGIN\n  %s\nEND", table, table,
			fmt.Sprintf(insert, "delete", shape.HeroOf("OLD"), JSONOf("OLD", key), JSONOf("OLD", key), "NULL", JSONOf("OLD", columns))),
	}
}

var spaces = regexp.MustCompile(`\s+`)

// TODA TABELA DA FICHA TEM OS TRÊS GATILHOS DO DIÁRIO, e eles levam TODA coluna dela. A ficha vira fato pelas
// linhas que os gatilhos copiam para a espera (`sheet_rows`): a tabela sem gatilho grava a ficha sem história, e
// a coluna nova que o gatilho não leva some do passado. A falha traz o SQL pronto para uma migração nova.
func TestEverySheetTableHasItsTriggers(t *testing.T) {
	database, err := Open(t.TempDir() + "/gatilhos.db")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	shapes, err := SheetShapes(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}
	if len(shapes) == 0 {
		t.Fatal("nenhuma tabela da ficha no esquema: o guarda ficou cego")
	}
	for _, shape := range shapes {
		table := shape.Table
		for name, want := range expectedSheetTriggers(shape) {
			var got string
			err := database.QueryRow(`SELECT sql FROM sqlite_master WHERE type = 'trigger' AND name = ?`, name).Scan(&got)
			if err == nil && spaces.ReplaceAllString(got, " ") == spaces.ReplaceAllString(strings.TrimSuffix(want, ";"), " ") {
				continue
			}
			drop := ""
			if err == nil {
				drop = "DROP TRIGGER " + name + ";\n"
			}
			t.Errorf("o gatilho %s da ficha falta ou não leva toda coluna de %s. Numa migração nova, entre "+
				"`-- +goose StatementBegin` e `-- +goose StatementEnd`:\n%s%s;", name, table, drop, want)
		}
	}
}
