package db

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// RowState é o estado de uma família (`RowFamily`) refeito em memória: as linhas de cada tabela, pela chave. A chave
// e a linha estão na forma CANÔNICA do JSON (as colunas em ordem alfabética), para o estado refeito e o lido do banco
// se compararem pelo conteúdo, e não pela ordem em que alguém escreveu as colunas.
//
// Ele aplica a mesma `RowChange` que o `RowFamily.Write` grava nas tabelas: é por isso que refazer e projetar ficam
// iguais por construção.
type RowState struct {
	Rows map[string]map[string]string
}

// Start troca o estado inteiro pelas linhas do fato que traz o estado todo: a gênese, o nascimento, o retrato.
func (s *RowState) Start(rows []Row) error {
	s.Rows = map[string]map[string]string{}
	for _, row := range rows {
		key, err := canonicalJSON(row.Key)
		if err != nil {
			return err
		}
		body, err := canonicalJSON(row.Row)
		if err != nil {
			return err
		}
		s.put(row.Table, key, body)
	}
	return nil
}

func (s *RowState) put(table, key, row string) {
	if s.Rows == nil {
		s.Rows = map[string]map[string]string{}
	}
	if s.Rows[table] == nil {
		s.Rows[table] = map[string]string{}
	}
	s.Rows[table][key] = row
}

// Apply é a mudança de linha no estado refeito, como o `RowFamily.Write` a faz nas tabelas.
func (s *RowState) Apply(change RowChange) error {
	key := canonicalRow(change.Key)
	switch change.Op {
	case RowPut:
		s.put(change.Table, key, canonicalRow(change.Columns))
	case RowPatch:
		stored, exists := s.Rows[change.Table][key]
		if !exists {
			return fmt.Errorf("a linha %s de %s não existe no estado refeito", key, change.Table)
		}
		var row map[string]any
		if err := json.Unmarshal([]byte(stored), &row); err != nil {
			return fmt.Errorf("ler a linha %s de %s no estado refeito: %w", key, change.Table, err)
		}
		maps.Copy(row, change.Columns)
		s.put(change.Table, key, canonicalRow(row))
	case RowDelete:
		delete(s.Rows[change.Table], key)
	case RowDeleteWhere:
		for rowKey, stored := range s.Rows[change.Table] {
			var row map[string]any
			if err := json.Unmarshal([]byte(stored), &row); err != nil {
				return fmt.Errorf("ler a linha %s de %s no estado refeito: %w", rowKey, change.Table, err)
			}
			matches := true
			for column, value := range change.Key {
				// Pela forma em JSON, para o 5 do fato casar com o 5 lido da linha.
				matches = matches && canonicalRow(map[string]any{"v": value}) == canonicalRow(map[string]any{"v": row[column]})
			}
			if matches {
				delete(s.Rows[change.Table], rowKey)
			}
		}
	default:
		return fmt.Errorf("a mudança %d da linha %s de %s não é RowPut, RowPatch, RowDelete nem RowDeleteWhere",
			change.Op, key, change.Table)
	}
	return nil
}

// Clone é uma cópia do estado que muda sem mexer neste: o comando decide sobre ela, aplicando o que já decidiu, e a
// ficha refeita que a gravação confere fica como foi refeita.
//
//	working := state.Clone()
func (s *RowState) Clone() RowState {
	rows := make(map[string]map[string]string, len(s.Rows))
	for table, byKey := range s.Rows {
		rows[table] = maps.Clone(byKey)
	}
	return RowState{Rows: rows}
}

// Snapshot é o estado inteiro como linhas, na forma canônica em que ele as guarda, em ordem de tabela e de chave:
// o mesmo estado dá sempre o mesmo retrato.
func (s *RowState) Snapshot() []Row {
	var rows []Row
	for _, table := range slices.Sorted(maps.Keys(s.Rows)) {
		for _, key := range slices.Sorted(maps.Keys(s.Rows[table])) {
			rows = append(rows, Row{Table: table, Key: json.RawMessage(key), Row: json.RawMessage(s.Rows[table][key])})
		}
	}
	return rows
}

// RowsOf lê as linhas de `table` no estado refeito no tipo que o sqlc gera para ela, em ordem da chave em TEXTO: o
// acessor que depende da ordem do id a refaz.
//
//	creatures, err := db.RowsOf[sqlcgen.CampaignCreature](&state.RowState, "campaign_creatures")
func RowsOf[R any](s *RowState, table string) ([]R, error) {
	keys := slices.Sorted(maps.Keys(s.Rows[table]))
	rows := make([]R, 0, len(keys))
	for _, key := range keys {
		var row R
		if err := DecodeRow(s.Rows[table][key], &row); err != nil {
			return nil, fmt.Errorf("ler a linha %s de %s no estado refeito: %w", key, table, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// RowOf lê a linha de `table` com a chave `key` no estado refeito, no tipo que o sqlc gera para ela; `false` quando
// ela não existe.
//
//	npc, found, err := db.RowOf[sqlcgen.CampaignCreature](&state.RowState, "campaign_creatures", map[string]any{"id": 7})
func RowOf[R any](s *RowState, table string, key map[string]any) (R, bool, error) {
	var row R
	stored, found := s.Rows[table][canonicalRow(key)]
	if !found {
		return row, false, nil
	}
	if err := DecodeRow(stored, &row); err != nil {
		return row, true, fmt.Errorf("ler a linha %s de %s no estado refeito: %w", canonicalRow(key), table, err)
	}
	return row, true, nil
}

// DecodeRow põe a linha canônica (`{"characterId": 7, "level": null}`) na struct do sqlc. A coluna casa com a
// etiqueta sem distinguir maiúscula (`characterId` com `characterid`), como no `encoding/json`. O que o
// `encoding/json` não faz sozinho é a coluna que pode ser nula (`sql.NullInt64`, `sql.NullString`): ela recebe o
// valor pelo `Scan` dela, como o banco o entregaria, e o nulo do JSON vira o nulo dela.
func DecodeRow(raw string, out any) error {
	var columns map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &columns); err != nil {
		return err
	}
	byName := make(map[string]json.RawMessage, len(columns))
	for name, value := range columns {
		byName[strings.ToLower(name)] = value
	}
	target := reflect.ValueOf(out).Elem()
	for i := range target.NumField() {
		name, _, _ := strings.Cut(target.Type().Field(i).Tag.Get("json"), ",")
		value, present := byName[strings.ToLower(name)]
		if !present {
			continue
		}
		field := target.Field(i).Addr().Interface()
		scanner, nullable := field.(sql.Scanner)
		if !nullable {
			if err := json.Unmarshal(value, field); err != nil {
				return fmt.Errorf("a coluna %s (%s): %w", name, value, err)
			}
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(value))
		decoder.UseNumber()
		var plain any
		if err := decoder.Decode(&plain); err != nil {
			return fmt.Errorf("a coluna %s (%s): %w", name, value, err)
		}
		if number, isNumber := plain.(json.Number); isNumber {
			plain = number.String()
		}
		if err := scanner.Scan(plain); err != nil {
			return fmt.Errorf("a coluna %s (%s): %w", name, value, err)
		}
	}
	return nil
}

// canonicalJSON reescreve um objeto JSON com as chaves em ordem alfabética, que é a forma do `json.Marshal` de
// um mapa.
func canonicalJSON(raw json.RawMessage) (string, error) {
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("ler a linha %s: %w", raw, err)
	}
	body, err := json.Marshal(value)
	return string(body), err
}

// canonicalRow é a chave ou a linha de uma mudança, na forma do `canonicalJSON`. O mapa de texto e número não tem
// o que falhar ao virar JSON.
func canonicalRow(columns map[string]any) string {
	body, _ := json.Marshal(columns)
	return string(body)
}
