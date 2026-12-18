package db

import (
	"path/filepath"
	"strings"
	"testing"
)

// O POOL DE LEITURA RECUSA A ESCRITA, e é o SQLite quem recusa: a regra "a leitura não grava" deixa de
// depender do olho de quem revisa. E ele lê o que o pool de escrita gravou, porque os dois abrem o mesmo arquivo.
func TestTheReadPoolRefusesAWriteAndReadsWhatTheWritePoolCommitted(t *testing.T) {
	pools, err := OpenPools(filepath.Join(t.TempDir(), "pools.db"))
	if err != nil {
		t.Fatalf("abrir os pools: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })

	insert := `INSERT INTO users (email, passwordHash, createdAt, updatedAt) VALUES (?, 'x', 'd', 'd')`
	_, err = pools.Reads.Exec(insert, "leitura@t20.local")
	if err == nil || !strings.Contains(err.Error(), "readonly") {
		t.Errorf("o pool de leitura gravou (erro %v); want a recusa do SQLite por ser só de leitura", err)
	}
	if _, err := pools.Writes.Exec(insert, "escrita@t20.local"); err != nil {
		t.Fatalf("o pool de escrita recusou gravar: %v", err)
	}
	var emails string
	if err := pools.Reads.QueryRow(`SELECT group_concat(email) FROM users`).Scan(&emails); err != nil {
		t.Fatalf("ler pelo pool de leitura: %v", err)
	}
	if emails != "escrita@t20.local" {
		t.Errorf("o pool de leitura leu %q; want só a conta que o pool de escrita gravou", emails)
	}
}
