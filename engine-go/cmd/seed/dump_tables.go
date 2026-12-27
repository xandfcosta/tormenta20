package main

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
)

// notDumped são as tabelas com linha que o despejo deixa de fora, e o porquê de cada uma.
var notDumped = map[string]string{
	"goose_db_version": "o número da migração é do banco que recebe a semente",
}

// refuseRowsLeftOut recusa o despejo que perderia linha: a tabela nova que o elenco preencheu e a `dumpTables` não conhece.
// Sem isto a semente sai sem ela, calada, e a mecânica nova não existe na tela de quem a carrega.
func refuseRowsLeftOut(database *sql.DB) error {
	names, err := tableNames(database)
	if err != nil {
		return err
	}
	var leftOut []string
	for _, name := range names {
		if _, explained := notDumped[name]; explained || slices.Contains(dumpTables, name) {
			continue
		}
		var hasRows bool
		if err := database.QueryRow(fmt.Sprintf("SELECT EXISTS (SELECT 1 FROM %s)", name)).Scan(&hasRows); err != nil {
			return fmt.Errorf("contar as linhas de %s: %w", name, err)
		}
		if hasRows {
			leftOut = append(leftOut, name)
		}
	}
	if len(leftOut) > 0 {
		return fmt.Errorf("o elenco preencheu %s, e o despejo não a leva: acrescente à `dumpTables`, ou ao `notDumped` com o porquê",
			strings.Join(leftOut, ", "))
	}
	return nil
}

func tableNames(database *sql.DB) ([]string, error) {
	rows, err := database.Query("SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return nil, fmt.Errorf("listar as tabelas do banco da semente: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
