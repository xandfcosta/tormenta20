package testdb

import (
	"database/sql"
	"os"
	"testing"

	"t20engine/infra/db"
)

func TestMain(m *testing.M) { os.Exit(Run(m)) }

// O BANCO COPIADO JÁ CHEGA MIGRADO. A conta é feita no arquivo cru, antes do `db.Open`: ele migraria um banco vazio
// sem reclamar, e cada teste pagaria as migrações de novo com a suíte verde. É também o que cobra o `Close` do molde
// antes da cópia, porque é ele que leva as tabelas do `-wal` para o arquivo copiado.
func TestTheFreshDatabaseArrivesMigrated(t *testing.T) {
	path := Fresh(t)
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	arrived := appliedMigrations(t, raw)
	_ = raw.Close()

	opened, err := db.Open(path)
	if err != nil {
		t.Fatalf("abrir o banco copiado pelo caminho de produção: %v", err)
	}
	defer func() { _ = opened.Close() }()
	if after := appliedMigrations(t, opened); arrived != after {
		t.Errorf("a cópia chegou com %d migrações, e abrir o banco aplicou as outras até %d", arrived, after)
	}
}

// appliedMigrations é quantas migrações o banco diz ter, e zero quando nem a tabela de controle existe.
func appliedMigrations(t *testing.T, database *sql.DB) int {
	t.Helper()
	var controlled, applied int
	if err := database.QueryRow(`SELECT count(*) FROM sqlite_master WHERE name = 'goose_db_version'`).Scan(&controlled); err != nil {
		t.Fatalf("ler o esquema: %v", err)
	}
	if controlled == 0 {
		return 0
	}
	if err := database.QueryRow(`SELECT count(*) FROM goose_db_version`).Scan(&applied); err != nil {
		t.Fatalf("contar as migrações: %v", err)
	}
	return applied
}

// Duas cópias são INDEPENDENTES: escrever numa não aparece na outra.
//
// Sem isto, um `Fresh` que devolvesse o caminho do PRÓPRIO molde passaria em
// tudo — até o primeiro teste que grava, e daí em diante os casos veriam o dado
// uns dos outros na ordem em que rodassem. É o pior defeito possível numa
// bancada: ele não falha, ele acopla.
func TestTwoFreshDatabasesDoNotShareState(t *testing.T) {
	first, second := Fresh(t), Fresh(t)
	if first == second {
		t.Fatal("as duas cópias são o mesmo arquivo")
	}

	a, err := db.Open(first)
	if err != nil {
		t.Fatalf("abrir a primeira: %v", err)
	}
	defer func() { _ = a.Close() }()
	if _, err := a.Exec(
		`INSERT INTO users (email, passwordHash, name, createdAt, updatedAt) VALUES (?, ?, ?, ?, ?)`,
		"so-na-primeira@t20.local", "x", "Só na primeira", "2026-09-01T00:00:00Z", "2026-09-01T00:00:00Z"); err != nil {
		t.Fatalf("gravar na primeira: %v", err)
	}

	b, err := db.Open(second)
	if err != nil {
		t.Fatalf("abrir a segunda: %v", err)
	}
	defer func() { _ = b.Close() }()
	var howMany int
	if err := b.QueryRow(`SELECT count(*) FROM users`).Scan(&howMany); err != nil {
		t.Fatalf("contar na segunda: %v", err)
	}
	if howMany != 0 {
		t.Errorf("a segunda cópia já tem %d usuário(s): as bancadas estão compartilhando estado", howMany)
	}
}
