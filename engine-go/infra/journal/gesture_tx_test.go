package journal

import (
	"context"
	"errors"
	"strings"
	"testing"

	"t20engine/infra/db"
	"t20engine/infra/db/testdb"
)

func newGestureTxBench(t *testing.T) GestureTx {
	t.Helper()
	pools, err := db.OpenPools(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir os pools: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	return NewGestureTx(pools)
}

var errRefusedInBench = errors.New("recusado na bancada")

const insertAccount = `INSERT INTO users (email, passwordHash, createdAt, updatedAt) VALUES (?, 'x', 'd', 'd')`

func accountsIn(t *testing.T, gestureTx GestureTx) string {
	t.Helper()
	var emails string
	err := gestureTx.Conn(t.Context()).QueryRowContext(t.Context(),
		`SELECT coalesce(group_concat(email), '') FROM users`).Scan(&emails)
	if err != nil {
		t.Fatalf("ler as contas: %v", err)
	}
	return emails
}

// GRAVAR FORA DE COMANDO É ERRO, e não autocommit: fora da transação, o caderno e a conexão que o `GestureTx`
// entrega são os do pool de leitura. Dentro do comando, gravam.
func TestAWriteOutsideACommandIsRefused(t *testing.T) {
	gestureTx := newGestureTxBench(t)
	ctx := t.Context()

	_, err := gestureTx.Conn(ctx).ExecContext(ctx, insertAccount, "fora@t20.local")
	if err == nil || !strings.Contains(err.Error(), "readonly") {
		t.Errorf("a gravação fora de comando passou (erro %v); want a recusa do pool de leitura", err)
	}
	err = gestureTx.Do(ctx, "criar a conta", func(ctx context.Context) error {
		_, err := gestureTx.Conn(ctx).ExecContext(ctx, insertAccount, "dentro@t20.local")
		return err
	})
	if err != nil {
		t.Fatalf("o comando não gravou: %v", err)
	}
	if got := accountsIn(t, gestureTx); got != "dentro@t20.local" {
		t.Errorf("as contas são %q; want só a do comando", got)
	}
}

// A DÍVIDA DECLARADA AINDA GRAVA: o que a linha de base do `TestNoWriteOutsideACommandOutgrowsItsBaseline` lista
// grava em autocommit pelo pool de escrita, como gravava antes. Dentro de um comando, entra na transação dele.
func TestTheDeclaredDebtStillWritesOutsideACommand(t *testing.T) {
	gestureTx := newGestureTxBench(t)
	ctx := t.Context()

	if _, err := gestureTx.ConnOutsideCommand(ctx).ExecContext(ctx, insertAccount, "divida@t20.local"); err != nil {
		t.Fatalf("a dívida declarada não gravou: %v", err)
	}
	refused := gestureTx.Do(ctx, "criar e desistir", func(ctx context.Context) error {
		if _, err := gestureTx.ConnOutsideCommand(ctx).ExecContext(ctx, insertAccount, "desfeita@t20.local"); err != nil {
			return err
		}
		return errRefusedInBench
	})
	if !errors.Is(refused, errRefusedInBench) {
		t.Fatalf("o comando devolveu %v; want a recusa da bancada", refused)
	}
	if got := accountsIn(t, gestureTx); got != "divida@t20.local" {
		t.Errorf("as contas são %q; want só a da dívida: dentro do comando recusado, ela se desfaz com ele", got)
	}
}
