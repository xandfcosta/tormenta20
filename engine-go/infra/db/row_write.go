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
	// RowDeleteWhere apaga todas as linhas que têm os valores pedidos em algumas colunas: os encantos do item 5.
	RowDeleteWhere
)

// RowChange é uma mudança numa linha de uma tabela de uma família (`RowFamily`), dita como DADO. O fato a decide, e
// duas coisas a aplicam sem conhecer fato nenhum: a projeção nas tabelas (`RowFamily.Write`) e o estado refeito em
// memória (`RowState.Apply`). É por ela ser dado que as duas não têm como dizer coisas diferentes.
//
// As colunas vão pelo nome do esquema, como a gênese as lê (`RowFamily.Rows`).
type RowChange struct {
	Op    RowOp
	Table string
	// Key são as colunas da chave primária, com os valores da linha; no RowDeleteWhere, as colunas que escolhem as
	// linhas a apagar.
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

// DeleteRowsWhere apaga as linhas de `table` que têm os valores de `match`. É o apagar de quem sai com o que pende
// dele, cada tabela dita no fato, na ordem dos netos para o pai.
//
//	db.DeleteRowsWhere("character_item_doses", map[string]any{"itemId": 5})
func DeleteRowsWhere(table string, match map[string]any) RowChange {
	return RowChange{Op: RowDeleteWhere, Table: table, Key: match}
}

// Write aplica as mudanças às tabelas da família, por `conn` (a transação do comando). As tabelas e as colunas vêm
// do ESQUEMA, como na gênese, e por isso tabela nova da família não pede código aqui.
//
// Ele recusa, com o nome do que está errado, a mudança que o estado refeito aplicaria diferente: tabela que não é
// da família, chave que não é a primária, coluna que não existe, e o RowPut sem a linha inteira, porque a coluna
// esquecida ficaria com o padrão do banco e faltaria no estado refeito. E recusa o RowPatch de uma linha que não
// existe, que no banco não faria nada e na memória não teria o que trocar.
func (f RowFamily) Write(ctx context.Context, conn sqlcgen.DBTX, changes ...RowChange) error {
	shapes := map[string]rowShape{}
	for _, change := range changes {
		shape, known := shapes[change.Table]
		if !known {
			if !f.owns(change.Table) {
				return fmt.Errorf("a tabela %s não é da %s, e a mudança de linha dela só grava as da %s", change.Table,
					f.name, f.name)
			}
			var err error
			if shape, err = f.shapeOf(ctx, conn, change.Table); err != nil {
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

func writeRow(ctx context.Context, conn sqlcgen.DBTX, shape rowShape, change RowChange) error {
	keyColumns := slices.Sorted(maps.Keys(change.Key))
	if change.Op == RowDeleteWhere {
		if len(keyColumns) == 0 {
			return fmt.Errorf("o apagar por chave parcial em %s veio sem coluna nenhuma, e apagaria a tabela inteira",
				shape.table)
		}
		for _, column := range keyColumns {
			if !slices.Contains(shape.columns, column) {
				return fmt.Errorf("a coluna %s não existe em %s, que tem %v", column, shape.table, shape.columns)
			}
		}
	} else if !slices.Equal(keyColumns, slices.Sorted(slices.Values(shape.key))) {
		return fmt.Errorf("a chave %v não é a de %s, que é %v", keyColumns, shape.table, shape.key)
	}
	columns := slices.Sorted(maps.Keys(change.Columns))
	for _, column := range columns {
		if !slices.Contains(shape.columns, column) {
			return fmt.Errorf("a coluna %s não existe em %s, que tem %v", column, shape.table, shape.columns)
		}
	}
	where, whereArgs := keyClause("", keyColumns, change.Key)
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
	case RowDelete, RowDeleteWhere:
		if err := refuseTheCascade(ctx, conn, shape, keyColumns, change.Key); err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE %s", shape.table, where),
			whereArgs...); err != nil {
			return fmt.Errorf("apagar a linha %v de %s: %w", change.Key, shape.table, err)
		}
	default:
		return fmt.Errorf("a mudança %d da linha %v de %s não é RowPut, RowPatch, RowDelete nem RowDeleteWhere",
			change.Op, change.Key, shape.table)
	}
	return nil
}

// refuseTheCascade recusa apagar as linhas para as quais outra aponta por chave estrangeira: o banco levaria a
// outra junto (ou a deixaria órfã), e o estado refeito, que só conhece a lista do fato, não. O fato que apaga o pai
// apaga antes os filhos, e quem aponta vem do esquema, como as colunas.
//
// A conta é pelas linhas que o apagar ALCANÇA, e não pela chave dele: é assim que ela vale para o apagar por chave
// parcial e para o filho que aponta por chave composta (a escolha do encanto aponta para item e encanto juntos).
func refuseTheCascade(ctx context.Context, conn sqlcgen.DBTX, shape rowShape, keyColumns []string,
	key map[string]any,
) error {
	rows, err := conn.QueryContext(ctx, `SELECT m.name, f.id, f."from", COALESCE(f."to", '') FROM sqlite_master m,
		pragma_foreign_key_list(m.name) f WHERE m.type = 'table' AND f."table" = ? ORDER BY m.name, f.id, f.seq`,
		shape.table)
	if err != nil {
		return fmt.Errorf("ler quem aponta para %s: %w", shape.table, err)
	}
	// Uma chave estrangeira composta vem numa linha por coluna, com o mesmo id.
	type pointer struct {
		table    string
		id       int
		from, to []string
	}
	var pointers []pointer
	for rows.Next() {
		var table, from, to string
		var id int
		if err := rows.Scan(&table, &id, &from, &to); err != nil {
			rows.Close()
			return err
		}
		if n := len(pointers); n == 0 || pointers[n-1].table != table || pointers[n-1].id != id {
			pointers = append(pointers, pointer{table: table, id: id})
		}
		pointers[len(pointers)-1].from = append(pointers[len(pointers)-1].from, from)
		pointers[len(pointers)-1].to = append(pointers[len(pointers)-1].to, to)
	}
	rows.Close()
	// A leitura que para no meio deixaria passar o apagar que cascateia.
	if err := rows.Err(); err != nil {
		return fmt.Errorf("ler quem aponta para %s: %w", shape.table, err)
	}
	where, whereArgs := keyClause("parent.", keyColumns, key)
	for _, p := range pointers {
		joins := make([]string, len(p.from))
		for i, from := range p.from {
			// A chave estrangeira sem coluna de destino aponta para a chave primária, que aqui é de uma coluna só.
			target := p.to[i]
			if target == "" && len(shape.key) == 1 {
				target = shape.key[0]
			}
			if target == "" {
				return fmt.Errorf("%s.%s aponta para a chave composta de %s sem dizer a coluna", p.table, from,
					shape.table)
			}
			joins[i] = "child." + from + " = parent." + target
		}
		var children int
		if err := conn.QueryRowContext(ctx, fmt.Sprintf(
			"SELECT COUNT(*) FROM %s child WHERE EXISTS (SELECT 1 FROM %s parent WHERE %s AND %s)",
			p.table, shape.table, where, strings.Join(joins, " AND ")), whereArgs...).Scan(&children); err != nil {
			return fmt.Errorf("contar as linhas de %s que apontam para %s %v: %w", p.table, shape.table, key, err)
		}
		if children > 0 {
			return fmt.Errorf("apagar as linhas %v de %s levaria junto %d linhas de %s (%s), e o estado refeito não "+
				"as apagaria: o fato apaga essas linhas antes", key, shape.table, children, p.table,
				strings.Join(p.from, ", "))
		}
	}
	return nil
}

func keyClause(alias string, keyColumns []string, key map[string]any) (string, []any) {
	terms := make([]string, len(keyColumns))
	args := make([]any, len(keyColumns))
	for i, column := range keyColumns {
		terms[i] = alias + column + " = ?"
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

// NextID é o id que a próxima linha de `table` ganharia do AUTOINCREMENT. O fato que ABRE uma linha decide o id
// dela, como decide o resto, para o estado refeito não depender do banco para saber onde a linha mora.
//
// É o maior entre a sequência e o maior id da tabela: a sequência não volta atrás quando a última linha sai, e é
// isso que impede o id de um efeito encerrado de ser dado a outro.
func (f RowFamily) NextID(ctx context.Context, conn sqlcgen.DBTX, table string) (int64, error) {
	if !f.owns(table) {
		return 0, fmt.Errorf("a tabela %s não é da %s, e o NextID dela só decide id de linha da %s", table, f.name,
			f.name)
	}
	var next int64
	err := conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT MAX(
		COALESCE((SELECT seq FROM sqlite_sequence WHERE name = ?), 0),
		COALESCE((SELECT MAX(id) FROM %s), 0)) + 1`, table), table).Scan(&next)
	if err != nil {
		return 0, fmt.Errorf("achar o próximo id de %s: %w", table, err)
	}
	return next, nil
}
