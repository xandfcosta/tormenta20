package api

import (
	"testing"

	"t20engine/infra/config"
	"t20engine/infra/db"
)

// TODA CONSULTA PREPARA CONTRA O ESQUEMA MIGRADO. O processo de verdade prepara as consultas ao subir
// (`NewPreparedServer`), e os testes montam o servidor sem preparar, pelo custo: sem este caso, uma consulta
// que não casa com o esquema só apareceria na subida da produção, com o app fora do ar.
func TestEveryQueryPreparesAgainstTheMigratedSchema(t *testing.T) {
	pools, err := db.OpenPools(bancoDeTeste(t))
	if err != nil {
		t.Fatalf("abrir o banco migrado: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	if _, err := NewPreparedServer(t.Context(), config.Config{DatabasePath: "teste"}, pools, nil); err != nil {
		t.Fatalf("a subida da produção recusaria: %v", err)
	}
}
