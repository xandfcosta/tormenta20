package journal

import (
	"context"
	"database/sql"

	"t20engine/infra/db/sqlcgen"
)

// Gestures é a TRANSAÇÃO DO GESTO como um valor: montado uma vez com o banco, e injetado em todo pacote que
// grava, no lugar do par banco + caderno. Ele abre o gesto (`Do`), e dá o caderno e a conexão do gesto aberto —
// ou os soltos, fora de gesto, que é a leitura de uma cena.
//
// Existe para ninguém pedir à mão o caderno do gesto: com o par em cada pacote, cada um lembrava sozinho de
// trocar o `queries` solto pelo do gesto, e o que esquecia gravava por outra conexão, fora do fato, esperando o
// `busy_timeout` inteiro pela trava que o próprio gesto segurava.
//
//	gestures := journal.NewGestures(database, queries)
//	err := gestures.Do(ctx, "mudar a Força", func(ctx context.Context) error {
//		return gestures.Queries(ctx).SetCharacterAttribute(ctx, …)
//	})
type Gestures struct {
	db *sql.DB
	q  *sqlcgen.Queries
}

// NewGestures monta a transação do gesto sobre o banco e o caderno dele.
func NewGestures(db *sql.DB, q *sqlcgen.Queries) Gestures { return Gestures{db: db, q: q} }

// Do faz `work` na transação do gesto: abre uma quando o contexto não carrega nenhuma, e reusa a aberta quando
// carrega (ver o `InGesture`). O `which` nomeia o gesto na falha de abrir ou fechar; o erro de `work` sobe como
// veio, porque é nele que a recusa de regra chega à tela. `work` recebe o contexto DE DENTRO, e é por ele que
// o que ele chama acha a transação.
func (g Gestures) Do(ctx context.Context, which string, work func(context.Context) error) error {
	return InGesture(ctx, g.db, g.q, which, func(ctx context.Context, _ *sqlcgen.Queries) error { return work(ctx) })
}

// Queries é o caderno do gesto aberto, e o solto fora de gesto.
func (g Gestures) Queries(ctx context.Context) *sqlcgen.Queries { return QueriesOf(ctx, g.q) }

// Conn é a conexão do gesto aberto, e o banco fora de gesto: para o SQL que o caderno não tem.
func (g Gestures) Conn(ctx context.Context) sqlcgen.DBTX { return ConnOf(ctx, g.db) }
