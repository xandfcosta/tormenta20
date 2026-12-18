package journal

import (
	"context"
	"database/sql"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// GestureTx é a TRANSAÇÃO DO COMANDO como um valor: montado uma vez com os dois pools, e injetado em todo
// pacote que grava. Ele abre o comando (`Do`), e dá o caderno e a conexão do comando aberto — ou os do POOL DE
// LEITURA, fora de comando, que é a leitura de uma cena.
//
// Existe para ninguém pedir à mão o caderno do comando: com o par banco + caderno em cada pacote, cada um
// lembrava sozinho de trocar o `queries` solto pelo do comando, e o que esquecia gravava por outra conexão, fora
// do fato, esperando o `busy_timeout` inteiro pela trava que o próprio comando segurava.
//
// GRAVAR FORA DE COMANDO É ERRO (ADR 0002): o caderno de fora é o do pool `query_only`, e o SQLite recusa a
// gravação. O que ainda grava fora de comando pede o `QueriesOutsideCommand` ou o `ConnOutsideCommand`, que são
// dívida com linha de base (ver o `TestNoWriteOutsideACommandOutgrowsItsBaseline`).
//
//	gestureTx := journal.NewGestureTx(pools)
//	err := gestureTx.Do(ctx, "mudar a Força", func(ctx context.Context) error {
//		return gestureTx.Queries(ctx).SetCharacterAttribute(ctx, …)
//	})
type GestureTx struct {
	writes *sql.DB
	q      *sqlcgen.Queries
	reads  *sql.DB
	r      *sqlcgen.Queries
}

// NewGestureTx monta a transação do comando sobre os dois pools, com o caderno de cada um sem preparar.
func NewGestureTx(pools db.Pools) GestureTx {
	return NewPreparedGestureTx(pools, sqlcgen.New(pools.Writes), sqlcgen.New(pools.Reads))
}

// NewPreparedGestureTx é o `NewGestureTx` com os cadernos que o processo de verdade já preparou, um sobre cada
// pool: a consulta preparada pertence ao pool em que foi preparada.
func NewPreparedGestureTx(pools db.Pools, writes, reads *sqlcgen.Queries) GestureTx {
	return GestureTx{writes: pools.Writes, q: writes, reads: pools.Reads, r: reads}
}

// Do faz `work` na transação do comando: abre uma quando o contexto não carrega nenhuma, e reusa a aberta quando
// carrega (ver o `inGesture`). O `which` nomeia o comando na falha de abrir ou fechar; o erro de `work` sobe como
// veio, porque é nele que a recusa de regra chega à tela. `work` recebe o contexto DE DENTRO, e é por ele que
// o que ele chama acha a transação.
func (g GestureTx) Do(ctx context.Context, which string, work func(context.Context) error) error {
	return inGesture(ctx, g.writes, g.q, which, func(ctx context.Context, _ *sqlcgen.Queries) error { return work(ctx) })
}

// Queries é o caderno do comando aberto, e o do pool de leitura fora de comando.
func (g GestureTx) Queries(ctx context.Context) *sqlcgen.Queries { return queriesOf(ctx, g.r) }

// Conn é a conexão do comando aberto, e o pool de leitura fora de comando: para o SQL que o caderno não tem.
func (g GestureTx) Conn(ctx context.Context) sqlcgen.DBTX { return connOf(ctx, g.reads) }

// QueriesOutsideCommand é o caderno do comando aberto, e o do pool de ESCRITA fora de comando, gravando em
// autocommit como antes do ADR 0002. É dívida: cada chamador está na linha de base do
// `TestNoWriteOutsideACommandOutgrowsItsBaseline`, que só encolhe. Chamador novo é comando novo, no `Do`.
func (g GestureTx) QueriesOutsideCommand(ctx context.Context) *sqlcgen.Queries {
	return queriesOf(ctx, g.q)
}

// ConnOutsideCommand é o `QueriesOutsideCommand` para o SQL que o caderno não tem, e é a mesma dívida.
func (g GestureTx) ConnOutsideCommand(ctx context.Context) sqlcgen.DBTX { return connOf(ctx, g.writes) }
