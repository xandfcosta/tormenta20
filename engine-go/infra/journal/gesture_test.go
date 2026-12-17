package journal

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/db/testdb"
)

func TestMain(m *testing.M) { os.Exit(testdb.Run(m)) }

// gestureBench é um banco virgem com um personagem, para os gestos gravarem nele.
type gestureBench struct {
	database  *sql.DB
	q         *sqlcgen.Queries
	character int64
}

func newGestureBench(t *testing.T) gestureBench {
	t.Helper()
	database, err := db.Open(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir o banco: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	q := sqlcgen.New(database)
	now := dbvalue.NowISO()
	owner, err := q.CreateUser(t.Context(), sqlcgen.CreateUserParams{
		Email: "diario@t20.local", Passwordhash: "x", Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("criar a conta: %v", err)
	}
	character, err := q.CreateCharacter(t.Context(), sqlcgen.CreateCharacterParams{
		OwnerId: owner.ID, Name: "Combatente", Origin: "soldado", Level: 3, Size: "Médio", Displacement: 9,
		Proficiencies: "[]", RaceAttributeChoices: "{}", SecondaryRaceChoices: "[]",
		OriginChoices: "[]", ClassChoices: "{}", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("criar a ficha: %v", err)
	}
	return gestureBench{database: database, q: q, character: character}
}

// rename grava o nome do personagem pela conexão do gesto aberto.
func (b gestureBench) rename(ctx context.Context, name string) error {
	_, err := connOf(ctx, b.database).ExecContext(ctx, `UPDATE characters SET name = ? WHERE id = ?`, name, b.character)
	return err
}

func (b gestureBench) nameOf(t *testing.T) string {
	t.Helper()
	var name string
	if err := b.database.QueryRow(`SELECT name FROM characters WHERE id = ?`, b.character).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return name
}

// O GESTO QUE CHAMA OUTRO GESTO REUSA A TRANSAÇÃO, e os dois saem num commit só. Abrir a segunda pediria outra
// conexão, e o SQLite tem um escritor só: ela esperaria o `busy_timeout` inteiro, e é por isso que este caso mede
// o tempo.
func TestTheSecondGestureReusesTheOpenTransaction(t *testing.T) {
	b := newGestureBench(t)
	started := time.Now()
	err := inGesture(t.Context(), b.database, b.q, "de fora", func(ctx context.Context, q *sqlcgen.Queries) error {
		if err := b.rename(ctx, "Primeiro"); err != nil {
			return err
		}
		return inGesture(ctx, b.database, b.q, "de dentro", func(ctx context.Context, _ *sqlcgen.Queries) error {
			_, err := connOf(ctx, b.database).ExecContext(ctx,
				`INSERT INTO character_stances (characterId, powerId) VALUES (?, 'defensiva')`, b.character)
			return err
		})
	})
	if elapsed := time.Since(started); err != nil || elapsed > 2*time.Second {
		t.Fatalf("o gesto aninhado levou %s e devolveu %v: o de dentro tem de reusar a transação do de fora", elapsed, err)
	}
	var stances int
	if err := b.database.QueryRow(`SELECT count(*) FROM character_stances WHERE characterId = ?`, b.character).Scan(&stances); err != nil {
		t.Fatal(err)
	}
	if name := b.nameOf(t); name != "Primeiro" || stances != 1 {
		t.Errorf("o gesto deixou o nome %q e %d posturas: os dois tinham de sair no commit do de fora", name, stances)
	}
}

// O GESTO DE DENTRO QUE FALHA DESFAZ SÓ O QUE ELE GRAVOU, e o aviso que ele tinha posto na fila sai junto. O
// de fora decide o resto: aqui ele segue e faz o commit do que pousou.
func TestAFailedInnerGestureUndoesOnlyItself(t *testing.T) {
	b := newGestureBench(t)
	var announced []string
	refused := errors.New("recusado")
	err := inGesture(t.Context(), b.database, b.q, "de fora", func(ctx context.Context, _ *sqlcgen.Queries) error {
		if err := b.rename(ctx, "Pousou"); err != nil {
			return err
		}
		AfterCommit(ctx, func() { announced = append(announced, "de fora") })
		inner := inGesture(ctx, b.database, b.q, "de dentro", func(ctx context.Context, _ *sqlcgen.Queries) error {
			if err := b.rename(ctx, "Desfeito"); err != nil {
				return err
			}
			AfterCommit(ctx, func() { announced = append(announced, "de dentro") })
			return refused
		})
		if !errors.Is(inner, refused) {
			t.Errorf("o gesto de dentro devolveu %v, e a recusa tem de subir como veio", inner)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if name := b.nameOf(t); name != "Pousou" {
		t.Errorf("o nome ficou %q: o de dentro tinha de voltar ao ponto dele, e o de fora ficar", name)
	}
	if len(announced) != 1 || announced[0] != "de fora" {
		t.Errorf("os avisos foram %q: o do gesto desfeito anuncia o que não aconteceu", announced)
	}
}

// O AVISO DE DEPOIS DO COMMIT NÃO RODA ANTES DELE, e não roda quando o gesto falha: quem acorda com ele relê o
// banco.
func TestTheAfterCommitWaitsForTheCommit(t *testing.T) {
	b := newGestureBench(t)
	ran := false
	err := inGesture(t.Context(), b.database, b.q, "gravar", func(ctx context.Context, _ *sqlcgen.Queries) error {
		AfterCommit(ctx, func() { ran = true })
		if ran {
			t.Error("o aviso rodou antes do commit")
		}
		return b.rename(ctx, "Gravado")
	})
	if err != nil || !ran {
		t.Errorf("o aviso não rodou depois do commit (erro %v)", err)
	}

	ran = false
	failed := errors.New("falhou")
	if err := inGesture(t.Context(), b.database, b.q, "falhar", func(ctx context.Context, _ *sqlcgen.Queries) error {
		AfterCommit(ctx, func() { ran = true })
		return failed
	}); !errors.Is(err, failed) {
		t.Fatalf("o gesto devolveu %v", err)
	}
	if ran {
		t.Error("o aviso do gesto desfeito rodou")
	}
}

// O CONTEXTO DE UM GESTO QUE JÁ FEZ O COMMIT ABRE UM GESTO NOVO: o aviso de depois do commit roda com ele, e
// gravar pela transação fechada falharia.
func TestAClosedGestureOpensANewOne(t *testing.T) {
	b := newGestureBench(t)
	var closed context.Context
	if err := inGesture(t.Context(), b.database, b.q, "primeiro", func(ctx context.Context, _ *sqlcgen.Queries) error {
		closed = ctx
		return b.rename(ctx, "Primeiro")
	}); err != nil {
		t.Fatal(err)
	}
	if !Committed(closed) {
		t.Fatal("o contexto do gesto que fez o commit ainda diz que o gesto está aberto")
	}
	if err := inGesture(closed, b.database, b.q, "depois", func(ctx context.Context, _ *sqlcgen.Queries) error {
		return b.rename(ctx, "Depois")
	}); err != nil {
		t.Fatalf("gravar depois do commit pelo contexto do gesto fechado falhou: %v", err)
	}
	if name := b.nameOf(t); name != "Depois" {
		t.Errorf("o nome ficou %q", name)
	}
}
