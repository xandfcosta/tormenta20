package db

import (
	"crypto/sha256"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

// O backup aberto para CONSULTA: a cópia lê o que o backup tem, recusa qualquer escrita, e o arquivo do
// backup sai do gesto byte a byte como entrou.
func TestTheBackupCopyReadsRefusesWritesAndLeavesTheBackupAsItWas(t *testing.T) {
	backup := filepath.Join(t.TempDir(), "t20-production-20261213-123057.db")
	live, err := Open(backup)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := live.Exec(`INSERT INTO users (email, passwordHash, createdAt, updatedAt) VALUES ('mestre@t20.local', 'x', 'd', 'd');
		INSERT INTO campaigns (name, ownerId, createdAt, updatedAt) VALUES ('A Queda', 1, 'd', 'd')`); err != nil {
		t.Fatalf("semear a campanha do backup: %v", err)
	}
	if err := live.Close(); err != nil {
		t.Fatal(err)
	}
	before := fileHash(t, backup)

	view, err := OpenReadOnlyCopy(backup, t.TempDir())
	if err != nil {
		t.Fatalf("abrir a cópia do backup: %v", err)
	}
	defer func() { _ = view.Close() }()
	var name string
	if err := view.QueryRow(`SELECT name FROM campaigns`).Scan(&name); err != nil || name != "A Queda" {
		t.Errorf("a cópia leu %q (%v); want a campanha do backup", name, err)
	}
	if _, err := view.Exec(`DELETE FROM campaigns`); err == nil {
		t.Error("a cópia aceitou apagar uma campanha; ela tem de recusar toda escrita")
	}
	if got := fileHash(t, backup); got != before {
		t.Error("o arquivo do backup mudou ao ser aberto para consulta")
	}
}

// O backup de um esquema mais velho abre MIGRADO, porque o app espera o esquema de agora; quem migra é a
// cópia, e o original continua sem as tabelas que não tinha. O extremo é um banco sem tabela nenhuma.
func TestABackupBehindTheSchemaIsMigratedInTheCopyOnly(t *testing.T) {
	backup := filepath.Join(t.TempDir(), "antigo.db")
	raw, err := sql.Open("sqlite", backup)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`CREATE TABLE nada (id INTEGER)`); err != nil {
		t.Fatal(err)
	}
	_ = raw.Close()
	before := fileHash(t, backup)

	view, err := OpenReadOnlyCopy(backup, t.TempDir())
	if err != nil {
		t.Fatalf("abrir a cópia do backup antigo: %v", err)
	}
	defer func() { _ = view.Close() }()
	var campaigns int
	if err := view.QueryRow(`SELECT COUNT(*) FROM campaigns`).Scan(&campaigns); err != nil {
		t.Errorf("a cópia não tem o esquema de agora: %v", err)
	}
	if got := fileHash(t, backup); got != before {
		t.Error("o backup antigo foi migrado no lugar; só a cópia podia mudar")
	}
}

func fileHash(t *testing.T, path string) [32]byte {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(content)
}
