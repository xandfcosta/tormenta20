package journal

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
)

// UMA AÇÃO, UM COMMIT. O gesto grava a ficha, a sessão, o tabuleiro e a campanha numa transação só, e os fatos
// de cada linha do tempo entram no mesmo commit que a projeção que eles explicam. Dois commits para uma ação
// deixam o servidor meio feito quando o segundo falha: o PM cobrado sem o poder na faixa, a peça pousada sem a
// ação gasta.
//
// QUEM COMEÇA O GESTO ABRE A TRANSAÇÃO, e ela vai no contexto: o `character.Plays`, o store da sessão, o
// store do tabuleiro, as contas e a campanha passam todos pelo `inGesture`, e o segundo a chegar REUSA a
// aberta. Abrir a segunda pediria outra conexão do pool, e o SQLite tem um escritor só: ela esperaria a primeira
// até o `busy_timeout`.
//
// A trava em memória de um store (`st.Mu`, `bs.Mu`) se toma DENTRO do gesto, nunca antes: tomada antes, um
// gesto que já segura o escritor e quer a trava espera quem segura a trava e quer o escritor.

// openGesture é a transação de um gesto em curso.
type openGesture struct {
	tx *sql.Tx
	q  *sqlcgen.Queries
	// after são os avisos de depois do commit, na ordem em que entraram.
	after []func()
	// closed diz que o commit já saiu: o aviso de depois do commit roda com o contexto do gesto, e o que ele
	// gravar abre um gesto novo em vez de escrever numa transação fechada.
	closed bool
	// savepoints conta os gestos de dentro em curso, para cada um ter o nome do próprio ponto de retorno.
	savepoints int
	// kept é o que o gesto já montou e reusa até o commit, como a ficha refeita da linha do tempo
	// (`KeepInGesture`). O gesto de dentro desfeito o esvazia: o que ele guardava podia ter o que o ponto de
	// retorno desfez.
	kept map[any]any
}

type openGestureKey struct{}

func openGestureOf(ctx context.Context) *openGesture {
	if g, ok := ctx.Value(openGestureKey{}).(*openGesture); ok && !g.closed {
		return g
	}
	return nil
}

// inGesture faz `work` na transação do gesto: abre uma quando o contexto não carrega nenhuma, e reusa a
// aberta quando carrega. Quem abriu fecha: faz o commit e então roda os avisos de
// `AfterCommit`. O erro de `work` desfaz o que ELE gravou e sobe como veio, porque é nele que a
// recusa de regra chega à tela; o `which` nomeia o gesto só na falha de abrir ou fechar.
//
// O GESTO DE DENTRO É TUDO-OU-NADA, por um SAVEPOINT: o passar a vez que falha no meio desfaz a vez inteira
// (ALE-373) mesmo quando roda dentro de um comando maior. O que fazer com o resto é de quem abriu — o comando
// da Mesa que põe quatro na fila e tropeça no quinto faz o commit dos quatro.
//
//	err := journal.inGesture(ctx, database, queries, "passar a vez", func(ctx context.Context, q *sqlcgen.Queries) error {
//		return q.SetSessionRuntime(ctx, …)
//	})
func inGesture(ctx context.Context, database *sql.DB, q *sqlcgen.Queries, which string,
	work func(context.Context, *sqlcgen.Queries) error) error {
	if g := openGestureOf(ctx); g != nil {
		return g.nested(ctx, which, work)
	}
	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("abrir a transação de %s: %w", which, err)
	}
	// O rollback é NO-OP depois do commit, e é o que garante que toda saída por erro — inclusive um `panic` —
	// feche a transação.
	defer func() { _ = tx.Rollback() }()
	g := &openGesture{tx: tx, q: q.WithTx(tx)}
	inner := context.WithValue(ctx, openGestureKey{}, g)
	if err := work(inner, g.q); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("fechar a transação de %s: %w", which, err)
	}
	g.closed = true
	for _, install := range g.after {
		install()
	}
	return nil
}

// KeepInGesture guarda `value` em `key` até o fim do gesto aberto, para o resto do gesto o reusar em vez de
// montá-lo de novo: o gesto é uma transação, e o que se montou nele continua valendo até o commit. Fora de gesto,
// não guarda nada. A chave é um tipo próprio de quem guarda, para dois pacotes não se pisarem.
//
//	journal.KeepInGesture(ctx, keptStateKey{"character/7"}, state)
func KeepInGesture(ctx context.Context, key, value any) {
	g := openGestureOf(ctx)
	if g == nil {
		return
	}
	if g.kept == nil {
		g.kept = map[any]any{}
	}
	g.kept[key] = value
}

// KeptInGesture é o que o gesto aberto guardou em `key`, e falso quando não guardou nada ali, quando o gesto de
// dentro desfeito o esvaziou, ou fora de gesto.
//
//	state, kept := journal.KeptInGesture[*keptState[*CharacterState]](ctx, keptStateKey{"character/7"})
func KeptInGesture[T any](ctx context.Context, key any) (T, bool) {
	var none T
	g := openGestureOf(ctx)
	if g == nil {
		return none, false
	}
	value, kept := g.kept[key].(T)
	return value, kept
}

// queriesOf é o caderno do gesto aberto, ou `q` fora de gesto (a leitura de quem só desenha).
func queriesOf(ctx context.Context, q *sqlcgen.Queries) *sqlcgen.Queries {
	if g := openGestureOf(ctx); g != nil {
		return g.q
	}
	return q
}

// OpenTx é a transação do gesto aberto, e falso fora de gesto: para quem só pode gravar dentro de um, como o fato
// da ficha, cuja gênese lê a ficha inteira pela mesma transação.
func OpenTx(ctx context.Context) (sqlcgen.DBTX, bool) {
	if g := openGestureOf(ctx); g != nil {
		return g.tx, true
	}
	return nil, false
}

// connOf é a conexão do gesto aberto, ou `database` fora de gesto: para o SQL que o caderno não tem.
func connOf(ctx context.Context, database *sql.DB) sqlcgen.DBTX {
	if g := openGestureOf(ctx); g != nil {
		return g.tx
	}
	return database
}

// AfterCommit põe `install` na fila do gesto aberto, para rodar depois que o disco aceitou o gesto inteiro: é
// o que faz o aviso e a memória contarem a mesma história que o disco. Fora de gesto, roda já.
func AfterCommit(ctx context.Context, install func()) {
	if g := openGestureOf(ctx); g != nil {
		g.after = append(g.after, install)
		return
	}
	install()
}

// Publish avisa `ev` depois do commit do gesto aberto, e já quando não há gesto: quem acorda com o aviso relê o
// banco, e antes do commit leria o estado de antes.
func Publish(ctx context.Context, bus *events.Bus, ev events.Event) {
	AfterCommit(ctx, func() { bus.Publish(ev) })
}

// Committed diz que o contexto carrega um gesto que JÁ fez o commit: o aviso de depois do commit roda com ele,
// e o que o gesto levava no contexto (a unidade da sessão) não grava mais.
func Committed(ctx context.Context) bool {
	g, ok := ctx.Value(openGestureKey{}).(*openGesture)
	return ok && g.closed
}

// nested faz `work` dentro do gesto aberto, entre um SAVEPOINT e o RELEASE dele: o erro volta ao ponto, e os
// avisos que `work` tinha posto na fila saem junto, porque o que eles anunciam não aconteceu.
func (g *openGesture) nested(ctx context.Context, which string, work func(context.Context, *sqlcgen.Queries) error) error {
	g.savepoints++
	point := fmt.Sprintf("gesture_%d", g.savepoints)
	defer func() { g.savepoints-- }()
	if _, err := g.tx.ExecContext(ctx, "SAVEPOINT "+point); err != nil {
		return fmt.Errorf("marcar o ponto de retorno de %s: %w", which, err)
	}
	if err := tellSavepoint(ctx, g.tx, SavepointOpened); err != nil {
		return err
	}
	queued := len(g.after)
	if err := work(ctx, g.q); err != nil {
		g.after = g.after[:queued]
		g.kept = nil
		if _, undo := g.tx.ExecContext(ctx, "ROLLBACK TO "+point); undo != nil {
			return errors.Join(err, fmt.Errorf("desfazer %s: %w", which, undo))
		}
		if undo := tellSavepoint(ctx, g.tx, SavepointUndone); undo != nil {
			return errors.Join(err, undo)
		}
		if _, release := g.tx.ExecContext(ctx, "RELEASE "+point); release != nil {
			return errors.Join(err, fmt.Errorf("soltar o ponto de retorno de %s: %w", which, release))
		}
		if release := tellSavepoint(ctx, g.tx, SavepointReleased); release != nil {
			return errors.Join(err, release)
		}
		return err
	}
	if _, err := g.tx.ExecContext(ctx, "RELEASE "+point); err != nil {
		return fmt.Errorf("soltar o ponto de retorno de %s: %w", which, err)
	}
	return tellSavepoint(ctx, g.tx, SavepointReleased)
}
