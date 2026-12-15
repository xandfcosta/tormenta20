package db

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"t20engine/infra/db/sqlcgen"
)

// RowOp é o que uma mudança faz com a linha.
type RowOp int

const (
	// RowPut põe a linha inteira, nova ou por cima da que havia na mesma chave.
	RowPut RowOp = iota
	// RowPatch troca só algumas colunas de uma linha que existe.
	RowPatch
	// RowDelete apaga a linha, se ela existir.
	RowDelete
)

// RowChange é uma mudança numa linha de uma tabela da ficha, dita como DADO. O fato da ficha a decide, e duas
// coisas a aplicam sem conhecer fato nenhum: a projeção nas tabelas (`WriteCharacterRows`) e a ficha refeita em
// memória. É por ela ser dado que as duas não têm como dizer coisas diferentes.
//
// As colunas vão pelo nome do esquema, como a gênese as lê (`CharacterRows`).
type RowChange struct {
	Op    RowOp
	Table string
	// Key são as colunas da chave primária, com os valores da linha.
	Key map[string]any
	// Columns é a linha inteira, chave incluída, no RowPut; as colunas que mudam no RowPatch; nada no RowDelete.
	Columns map[string]any
}

// PutRow põe a linha inteira em `table`; `key` nomeia as colunas da chave primária dentro dela.
//
//	db.PutRow("character_damage", map[string]any{"characterId": 7, "hpDamage": 4, "mpSpent": 0}, "characterId")
func PutRow(table string, row map[string]any, key ...string) RowChange {
	keyValues := make(map[string]any, len(key))
	for _, column := range key {
		keyValues[column] = row[column]
	}
	return RowChange{Op: RowPut, Table: table, Key: keyValues, Columns: row}
}

// PatchRow troca `columns` na linha de `table` que tem a chave `key`.
func PatchRow(table string, key, columns map[string]any) RowChange {
	return RowChange{Op: RowPatch, Table: table, Key: key, Columns: columns}
}

// DeleteRow apaga a linha de `table` que tem a chave `key`.
func DeleteRow(table string, key map[string]any) RowChange {
	return RowChange{Op: RowDelete, Table: table, Key: key}
}

// WriteCharacterRows aplica as mudanças às tabelas da ficha, por `conn` (a transação do gesto). As tabelas e as
// colunas vêm do ESQUEMA, como na gênese, e por isso tabela nova da ficha não pede código aqui.
//
// Ele recusa, com o nome do que está errado, a mudança que a ficha refeita aplicaria diferente: tabela que não é
// da ficha, chave que não é a primária, coluna que não existe, e o RowPut sem a linha inteira, porque a coluna
// esquecida ficaria com o padrão do banco e faltaria na ficha refeita. E recusa o RowPatch de uma linha que não
// existe, que no banco não faria nada e na memória não teria o que trocar.
func WriteCharacterRows(ctx context.Context, conn sqlcgen.DBTX, changes ...RowChange) error {
	shapes := map[string]sheetShape{}
	for _, change := range changes {
		shape, known := shapes[change.Table]
		if !known {
			if !IsSheetTable(change.Table) {
				return fmt.Errorf("a tabela %s não é da ficha, e a mudança de linha só grava as da ficha", change.Table)
			}
			var err error
			if shape, err = sheetShapeOf(ctx, conn, change.Table); err != nil {
				return err
			}
			shapes[change.Table] = shape
		}
		if err := writeRow(ctx, conn, shape, change); err != nil {
			return err
		}
	}
	return nil
}

func writeRow(ctx context.Context, conn sqlcgen.DBTX, shape sheetShape, change RowChange) error {
	keyColumns := slices.Sorted(maps.Keys(change.Key))
	if !slices.Equal(keyColumns, slices.Sorted(slices.Values(shape.key))) {
		return fmt.Errorf("a chave %v não é a de %s, que é %v", keyColumns, shape.table, shape.key)
	}
	columns := slices.Sorted(maps.Keys(change.Columns))
	for _, column := range columns {
		if !slices.Contains(shape.columns, column) {
			return fmt.Errorf("a coluna %s não existe em %s, que tem %v", column, shape.table, shape.columns)
		}
	}
	where, whereArgs := keyClause(keyColumns, change.Key)
	switch change.Op {
	case RowPut:
		if missing := slices.DeleteFunc(slices.Clone(shape.columns), func(c string) bool {
			return slices.Contains(columns, c)
		}); len(missing) > 0 {
			return fmt.Errorf("a linha posta em %s não traz as colunas %v: o RowPut leva a linha inteira", shape.table,
				missing)
		}
		args := make([]any, len(columns))
		for i, column := range columns {
			args[i] = change.Columns[column]
		}
		_, err := conn.ExecContext(ctx, fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) %s", shape.table,
			strings.Join(columns, ", "), strings.TrimSuffix(strings.Repeat("?, ", len(columns)), ", "),
			strings.Join(keyColumns, ", "), onConflict(columns, keyColumns)), args...)
		if err != nil {
			return fmt.Errorf("pôr a linha %v em %s: %w", change.Key, shape.table, err)
		}
	case RowPatch:
		sets := make([]string, len(columns))
		args := make([]any, 0, len(columns)+len(whereArgs))
		for i, column := range columns {
			if _, isKey := change.Key[column]; isKey {
				return fmt.Errorf("o RowPatch de %s troca a coluna %s, que é da chave", shape.table, column)
			}
			sets[i] = column + " = ?"
			args = append(args, change.Columns[column])
		}
		result, err := conn.ExecContext(ctx, fmt.Sprintf("UPDATE %s SET %s WHERE %s", shape.table,
			strings.Join(sets, ", "), where), append(args, whereArgs...)...)
		if err != nil {
			return fmt.Errorf("trocar %v na linha %v de %s: %w", columns, change.Key, shape.table, err)
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			return fmt.Errorf("trocar %v na linha %v de %s alcançou %d linhas (%v), e devia alcançar uma", columns,
				change.Key, shape.table, n, err)
		}
	case RowDelete:
		if _, err := conn.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE %s", shape.table, where),
			whereArgs...); err != nil {
			return fmt.Errorf("apagar a linha %v de %s: %w", change.Key, shape.table, err)
		}
	default:
		return fmt.Errorf("a mudança %d da linha %v de %s não é RowPut, RowPatch nem RowDelete", change.Op, change.Key,
			shape.table)
	}
	return nil
}

func keyClause(keyColumns []string, key map[string]any) (string, []any) {
	terms := make([]string, len(keyColumns))
	args := make([]any, len(keyColumns))
	for i, column := range keyColumns {
		terms[i] = column + " = ?"
		args[i] = key[column]
	}
	return strings.Join(terms, " AND "), args
}

// onConflict é o que o RowPut faz com a linha que já existia: troca as colunas que não são da chave, e nada
// quando a linha é toda chave (a condição posta duas vezes continua uma linha).
func onConflict(columns, keyColumns []string) string {
	var sets []string
	for _, column := range columns {
		if !slices.Contains(keyColumns, column) {
			sets = append(sets, column+" = excluded."+column)
		}
	}
	if len(sets) == 0 {
		return "DO NOTHING"
	}
	return "DO UPDATE SET " + strings.Join(sets, ", ")
}
