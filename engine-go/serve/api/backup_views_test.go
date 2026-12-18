package api

import (
	"context"
	"errors"
	"os"
	"testing"

	"t20engine/serve/web/admin"
)

// O Sair no meio de um pedido sobre o mesmo backup não derruba o pedido: a cópia some quando o último
// pedido que a usa termina.
func TestABackupClosedMidRequestLastsUntilTheRequestEnds(t *testing.T) {
	b := newBackupBench(t)
	view, err := b.s.backups.acquire(b.backup)
	if err != nil {
		t.Fatal(err)
	}
	b.s.backups.close(b.backup)
	if b.s.backups.isOpen(b.backup) {
		t.Error("o backup fechado continua na lista dos abertos")
	}
	var name string
	if err := view.app.pools.Reads.QueryRow(`SELECT name FROM campaigns WHERE id = ?`, b.campaign).Scan(&name); err != nil {
		t.Fatalf("o pedido em andamento perdeu o banco do backup no Sair: %v", err)
	}
	if _, err := os.Stat(view.dir); err != nil {
		t.Fatalf("a cópia sumiu com um pedido ainda usando: %v", err)
	}
	b.s.backups.release(view)
	if _, err := os.Stat(view.dir); !os.IsNotExist(err) {
		t.Errorf("o último pedido terminou e a cópia ficou em %s (%v)", view.dir, err)
	}
}

// Só a conta que falta no backup se diz "não existe neste backup"; um banco que falha sobe como falha.
func TestOnlyAMissingAccountReadsAsMissingFromTheBackup(t *testing.T) {
	b := newBackupBench(t)
	view, err := b.s.backups.acquire(b.backup)
	if err != nil {
		t.Fatal(err)
	}
	defer b.s.backups.release(view)
	if err := view.hasAccount(context.Background(), 9999); !errors.Is(err, admin.ErrBackupWithoutYourAccount) {
		t.Errorf("a conta 9999 não existe no backup, e o erro foi %v", err)
	}
	_ = view.app.pools.Close()
	if err := view.hasAccount(context.Background(), b.admin); err == nil || errors.Is(err, admin.ErrBackupWithoutYourAccount) {
		t.Errorf("com o banco fechado, o erro tinha de ser a falha, e não a conta ausente: %v", err)
	}
}
