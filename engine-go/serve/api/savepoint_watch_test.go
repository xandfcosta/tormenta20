package api

import (
	"context"

	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O PONTO DE RETORNO DESFEITO NÃO CONTA.
//
// O gancho do SQLite vê cada linha gravada, mas não vê o `ROLLBACK TO` do gesto aninhado que falhou: sem isto,
// o que o ponto desfez continuaria contado no commit — e o fato desfeito absolveria a projeção que o gesto de
// fora deixou, um verde falso. O `journal` avisa cada passo do ponto (`journal.WithSavepointObserver`, que o
// `everyRequest` pendura no pedido), e o aviso viaja PELA PRÓPRIA TRANSAÇÃO, como uma linha numa tabela
// temporária: é o gancho daquela conexão que o vê, na ordem das gravações, sem o detector precisar adivinhar
// qual conexão do pool é a do gesto.

// savepointMarks é a tabela temporária em que o aviso do ponto de retorno chega ao gancho.
const savepointMarks = "journal_savepoint_marks"

// markSavepoint grava o passo do ponto na transação do gesto, para o gancho dela o ver.
func (w *writeWatch) markSavepoint(ctx context.Context, tx sqlcgen.DBTX, step journal.SavepointStep) error {
	// IF NOT EXISTS a cada aviso: a tabela criada dentro de um ponto some com o ROLLBACK TO dele.
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE IF NOT EXISTS `+savepointMarks+` (step INTEGER NOT NULL)`); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO temp.`+savepointMarks+` (step) VALUES (?)`, int64(step))
	return err
}

// observedRow é uma linha que o gancho viu, guardada até o commit dizer se ela ficou.
type observedRow struct {
	table          string
	columns        []string
	before, values []any
	died           bool
}

// connectionLog é o que uma conexão gravou na transação em curso, e os pontos de retorno abertos nela, cada um
// com quantas linhas havia ao abrir.
type connectionLog struct {
	rows  []observedRow
	marks []int
}

func (l *connectionLog) step(step journal.SavepointStep) {
	switch {
	case step == journal.SavepointOpened:
		l.marks = append(l.marks, len(l.rows))
	case step == journal.SavepointUndone && len(l.marks) > 0:
		l.rows = l.rows[:l.marks[len(l.marks)-1]]
	case step == journal.SavepointReleased && len(l.marks) > 0:
		l.marks = l.marks[:len(l.marks)-1]
	}
}
