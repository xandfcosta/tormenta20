package db

import (
	"database/sql"
	"errors"
	"fmt"
)

// Pools são os dois lados do banco sobre o MESMO arquivo: o de escrita, por onde passa a transação de cada
// comando, e o de leitura, aberto com `query_only`, em que o SQLite recusa toda gravação (ADR 0003).
//
// Dois pools, e não uma conexão só com a pragma ligada e desligada: o `query_only` é da CONEXÃO, e o pool do
// `database/sql` devolve qualquer uma delas ao próximo pedido; a pragma esquecida ligada recusaria um comando, e
// a esquecida desligada deixaria a leitura gravar. Um pool por lado não esquece nada.
//
//	pools, err := db.OpenPools(cfg.DatabasePath)
//	defer pools.Close()
type Pools struct {
	Writes *sql.DB
	Reads  *sql.DB
}

// OpenPools abre o pool de escrita pelo `Open`, que migra e confere o esquema, e DEPOIS o de leitura: ele não
// pode migrar, e o arquivo já está em WAL quando ele chega, que é o que deixa a leitura não esperar o escritor.
func OpenPools(path string) (Pools, error) { return OpenObservedPools(path, nil) }

// OpenObservedPools é o `OpenPools` com o observador no pool de ESCRITA, o único em que uma gravação acontece
// (ver o `OpenObserved`).
func OpenObservedPools(path string, observe ConnectionObserver) (Pools, error) {
	writes, err := OpenObserved(path, observe)
	if err != nil {
		return Pools{}, err
	}
	reads, err := openReads(path)
	if err != nil {
		_ = writes.Close()
		return Pools{}, err
	}
	return Pools{Writes: writes, Reads: reads}, nil
}

// SamePool são os dois lados sobre um pool só, para o banco que já recusa toda gravação: a cópia de um backup
// aberta para consulta (`OpenReadOnlyCopy`). Fechar fecha o pool uma vez.
func SamePool(database *sql.DB) Pools { return Pools{Writes: database, Reads: database} }

// openReads é o pool de leitura: o `query_only` recusa a gravação, as chaves estrangeiras valem para o que ele lê
// por junção, e o `busy_timeout` cobre o checkpoint do WAL, o único momento em que o leitor pode esperar.
func openReads(path string) (*sql.DB, error) {
	reads, err := sql.Open("sqlite", fmt.Sprintf(
		"file:%s?_pragma=query_only(1)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", path))
	if err != nil {
		return nil, fmt.Errorf("abrir o pool de leitura de %q: %w", path, err)
	}
	if err := reads.Ping(); err != nil {
		_ = reads.Close()
		return nil, fmt.Errorf("abrir o pool de leitura de %q: %w", path, err)
	}
	return reads, nil
}

// Close fecha os dois pools, e o mesmo uma vez só quando os dois lados são um (`SamePool`).
func (p Pools) Close() error {
	if p.Reads == p.Writes {
		return p.Writes.Close()
	}
	return errors.Join(p.Writes.Close(), p.Reads.Close())
}
