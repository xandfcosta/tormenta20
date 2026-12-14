package journal

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"t20engine/infra/db/sqlcgen"
)

// rename grava o nome do herói pela conexão do gesto aberto.
func (b sheetBench) rename(ctx context.Context, name string) error {
	_, err := ConnOf(ctx, b.database).ExecContext(ctx, `UPDATE characters SET name = ? WHERE id = ?`, name, b.hero)
	return err
}

func (b sheetBench) nameOf(t *testing.T) string {
	t.Helper()
	var name string
	if err := b.database.QueryRow(`SELECT name FROM characters WHERE id = ?`, b.hero).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return name
}

// O GESTO QUE CHAMA OUTRO GESTO REUSA A TRANSAÇÃO, e os dois saem num commit só: um fato da ficha com as duas
// mudanças. Abrir a segunda pediria outra conexão, e o SQLite tem um escritor só: ela esperaria o
// `busy_timeout` inteiro, e é por isso que este caso mede o tempo.
func TestTheSecondGestureReusesTheOpenTransaction(t *testing.T) {
	b := newSheetBench(t)
	started := time.Now()
	err := InGesture(t.Context(), b.database, b.q, "de fora", func(ctx context.Context, q *sqlcgen.Queries) error {
		if err := b.rename(ctx, "Primeiro"); err != nil {
			return err
		}
		return InGesture(ctx, b.database, b.q, "de dentro", func(ctx context.Context, _ *sqlcgen.Queries) error {
			_, err := ConnOf(ctx, b.database).ExecContext(ctx,
				`INSERT INTO character_stances (characterId, flag) VALUES (?, 'defensiva')`, b.hero)
			return err
		})
	})
	if elapsed := time.Since(started); err != nil || elapsed > 2*time.Second {
		t.Fatalf("o gesto aninhado levou %s e devolveu %v: o de dentro tem de reusar a transação do de fora", elapsed, err)
	}
	recorded, err := TimelineOf(t.Context(), b.q, CharacterTimeline(b.hero, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(recorded) != 2 {
		t.Fatalf("a linha do tempo tem %d fatos, e um gesto é a gênese e UM resultado", len(recorded))
	}
	var result SheetResult
	if err := json.Unmarshal(recorded[1].Payload, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Rows) != 2 {
		t.Errorf("o fato do gesto tem %d linhas, e o gesto gravou o nome e a postura", len(result.Rows))
	}
}

// O GESTO DE DENTRO QUE FALHA DESFAZ SÓ O QUE ELE GRAVOU, e o aviso que ele tinha posto na fila sai junto. O
// de fora decide o resto: aqui ele segue e faz o commit do que pousou.
func TestAFailedInnerGestureUndoesOnlyItself(t *testing.T) {
	b := newSheetBench(t)
	var announced []string
	refused := errors.New("recusado")
	err := InGesture(t.Context(), b.database, b.q, "de fora", func(ctx context.Context, _ *sqlcgen.Queries) error {
		if err := b.rename(ctx, "Pousou"); err != nil {
			return err
		}
		AfterCommit(ctx, func() { announced = append(announced, "de fora") })
		inner := InGesture(ctx, b.database, b.q, "de dentro", func(ctx context.Context, _ *sqlcgen.Queries) error {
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
	b := newSheetBench(t)
	ran := false
	err := InGesture(t.Context(), b.database, b.q, "gravar", func(ctx context.Context, _ *sqlcgen.Queries) error {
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
	if err := InGesture(t.Context(), b.database, b.q, "falhar", func(ctx context.Context, _ *sqlcgen.Queries) error {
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
	b := newSheetBench(t)
	var closed context.Context
	if err := InGesture(t.Context(), b.database, b.q, "primeiro", func(ctx context.Context, _ *sqlcgen.Queries) error {
		closed = ctx
		return b.rename(ctx, "Primeiro")
	}); err != nil {
		t.Fatal(err)
	}
	if !Committed(closed) || InOpenGesture(closed) {
		t.Fatal("o contexto do gesto que fez o commit ainda diz que o gesto está aberto")
	}
	if err := InGesture(closed, b.database, b.q, "depois", func(ctx context.Context, _ *sqlcgen.Queries) error {
		return b.rename(ctx, "Depois")
	}); err != nil {
		t.Fatalf("gravar depois do commit pelo contexto do gesto fechado falhou: %v", err)
	}
	if name := b.nameOf(t); name != "Depois" {
		t.Errorf("o nome ficou %q", name)
	}
}
