package db

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// OpenReadOnlyCopy abre um BACKUP para consulta: copia o arquivo para `dir`, migra a CÓPIA até o esquema de
// agora e a reabre somente leitura. O backup em si nunca é aberto pelo SQLite.
//
// A cópia, e não o backup com `mode=ro`, por dois motivos. O app espera o esquema de agora, e um backup mais
// velho só chega lá migrando — o que mudaria o arquivo que o dono guardou. E abrir é o bastante para o SQLite
// escrever: o `-shm` do WAL nasce ao lado do arquivo. Quem apaga a cópia é quem passou o `dir`.
//
// Esta é a trava do BANCO, uma das duas que garantem que nada se grava sobre o backup (a outra é do desvio
// de pedidos; ver `docs/infra.md`): `mode=ro` recusa a escrita no SQLite, e `query_only` a recusa também
// no que o driver tentasse por fora do arquivo.
//
//	view, err := db.OpenReadOnlyCopy("../backups/t20-production-20261213-123057.db", os.TempDir())
func OpenReadOnlyCopy(backup, dir string) (*sql.DB, error) {
	copyPath := filepath.Join(dir, filepath.Base(backup))
	if err := copyBackup(backup, copyPath); err != nil {
		return nil, err
	}
	migrated, err := Open(copyPath)
	if err != nil {
		return nil, fmt.Errorf("migrar a cópia de %q: %w", filepath.Base(backup), err)
	}
	// O journal volta a DELETE antes de fechar: um banco em WAL aberto somente leitura ainda precisa criar o
	// `-shm`, e sem o WAL a leitura não pede nada além do arquivo.
	if _, err := migrated.Exec("PRAGMA journal_mode=DELETE"); err != nil {
		_ = migrated.Close()
		return nil, fmt.Errorf("tirar a cópia de %q do WAL: %w", filepath.Base(backup), err)
	}
	if err := migrated.Close(); err != nil {
		return nil, fmt.Errorf("fechar a cópia migrada de %q: %w", filepath.Base(backup), err)
	}
	view, err := sql.Open("sqlite", fmt.Sprintf(
		"file:%s?mode=ro&_pragma=query_only(1)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", copyPath))
	if err != nil {
		return nil, fmt.Errorf("abrir a cópia de %q somente leitura: %w", filepath.Base(backup), err)
	}
	if err := view.Ping(); err != nil {
		_ = view.Close()
		return nil, fmt.Errorf("abrir a cópia de %q somente leitura: %w", filepath.Base(backup), err)
	}
	return view, nil
}

// copyBackup copia o arquivo do backup, e só ele: o `VACUUM INTO` que o grava não deixa `-wal` ao lado.
func copyBackup(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return fmt.Errorf("ler o backup %q: %w", filepath.Base(from), err)
	}
	defer func() { _ = src.Close() }()
	dst, err := os.Create(to)
	if err != nil {
		return fmt.Errorf("criar a cópia de %q: %w", filepath.Base(from), err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return fmt.Errorf("copiar o backup %q: %w", filepath.Base(from), err)
	}
	return dst.Close()
}
