package campaign

import (
	"context"
	"path/filepath"
	"testing"

	"t20engine/infra/db"
)

// O SEGUNDO DO CLIQUE DUPLO É RECUSADO PELO BANCO. Sentar confere a cópia antes da transação, que só grava, e o
// pedido simultâneo do mesmo herói passa pela conferência junto com o primeiro; quem o recusa é o índice único da
// cópia, e o `Seat` lê a falha como "já está na mesa". O teste chama a cópia duas vezes direto, sem conferência
// nenhuma na frente — é o que o segundo pedido faz quando perde a corrida.
func TestASecondCopyOfTheSameHeroInTheSameCampaignIsRefusedByTheDatabase(t *testing.T) {
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "copies.db"))
	if err != nil {
		t.Fatalf("abrir o banco migrado: %v", err)
	}
	defer sqlDB.Close()
	ctx := context.Background()
	for _, stmt := range []string{
		`INSERT INTO users (id, email, name, passwordHash, createdAt, updatedAt) VALUES (1, 'a@t20.local', 'A', 'x', '2026-12-19T00:00:00.000Z', '2026-12-19T00:00:00.000Z')`,
		`INSERT INTO campaigns (id, ownerId, name, createdAt, updatedAt) VALUES (1, 1, 'Mesa', '2026-12-19T00:00:00.000Z', '2026-12-19T00:00:00.000Z')`,
		`INSERT INTO campaigns (id, ownerId, name, createdAt, updatedAt) VALUES (2, 1, 'Outra', '2026-12-19T00:00:00.000Z', '2026-12-19T00:00:00.000Z')`,
		`INSERT INTO characters (id, ownerId, name, origin, strength, dexterity, constitution, intelligence, wisdom, charisma, createdAt, updatedAt)
			VALUES (1, 1, 'Molde', 'acolito', 0, 0, 0, 0, 0, 0, '2026-12-19T00:00:00.000Z', '2026-12-19T00:00:00.000Z')`,
	} {
		if _, err := sqlDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("semear: %v\n%s", err, stmt)
		}
	}
	if _, err := cloneCharacterTx(ctx, sqlDB, 1, 1); err != nil {
		t.Fatalf("a primeira cópia: %v", err)
	}
	if _, err := cloneCharacterTx(ctx, sqlDB, 1, 1); !db.IsUniqueViolation(err) {
		t.Errorf("a segunda cópia do mesmo herói na mesma mesa devia falhar no índice único, e deu %v", err)
	}
	if _, err := cloneCharacterTx(ctx, sqlDB, 1, 2); err != nil {
		t.Errorf("o mesmo herói em OUTRA mesa é outra cópia, e deu %v", err)
	}
}
