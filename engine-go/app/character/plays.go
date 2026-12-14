package character

import (
	"context"
	"database/sql"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Plays são os GESTOS de um herói que já existe: conjurar, beber uma dose,
// subir uma classe de nível e ligar um efeito.
//
// Cada um deles faz a mesma sequência, e é ela que define a camada: pergunta a
// DECISÃO à regra — do `domain/sheet` ou do catálogo do livro —, GRAVA, e
// devolve o que mudou. A cena recebe o resultado e redesenha; ela não sabe em
// que ordem nada disso acontece, nem quais tabelas foram tocadas.
//
// TODO GESTO GRAVA NUMA TRANSAÇÃO, a do `Gesture`: é nela que as linhas que ele
// gravou viram o fato do herói, no mesmo commit (ver "O diário" em
// docs/infra.md). Por isso toda consulta passa pelo `q(ctx)`, e não pelo
// `queries` direto: o caderno solto grava por outra conexão, fora do fato, e
// enquanto a transação do gesto segura a trava do escritor ele espera o
// `busy_timeout` inteiro.
type Plays struct {
	db       *sql.DB
	queries  *sqlcgen.Queries
	catalogs *engine.Catalogs
	// rollDie é o DADO, injetado e não escolhido aqui — a mesma razão do
	// `combat.NewStrike`: é o que torna a regra testável, e em produção ele é o
	// `engine.RollDie`, com aleatoriedade criptográfica.
	//
	// Ele entrou quando a ficha passou a ROLAR (ALE-423). Antes dela a ficha só
	// recebia o que a mesa tinha rolado, e o comentário dos sinais ainda dizia
	// "a ficha não rola por ninguém" — deixou de ser verdade.
	rollDie func(faces int) (int, error)
}

func NewPlays(
	db *sql.DB, q *sqlcgen.Queries, catalogs *engine.Catalogs,
	rollDie func(faces int) (int, error),
) Plays {
	return Plays{db: db, queries: q, catalogs: catalogs, rollDie: rollDie}
}

// Gesture faz `work` na transação do gesto (`journal.InGesture`): o gesto da ficha vira UM fato na linha do
// tempo do herói, no mesmo commit que o que ele mudou na sessão ou no tabuleiro. O `which` nomeia o gesto na
// falha de abrir ou fechar a transação; o erro do `work` sobe como veio, porque é nele que a recusa de regra
// chega à tela.
//
//	err := plays.Gesture(ctx, "mudar a Força", func(ctx context.Context) error { … })
func (p Plays) Gesture(ctx context.Context, which string, work func(context.Context) error) error {
	return journal.InGesture(ctx, p.db, p.queries, which,
		func(ctx context.Context, _ *sqlcgen.Queries) error { return work(ctx) })
}

// q é o caderno de consultas do gesto aberto, e o solto fora de gesto (a leitura da cena).
func (p Plays) q(ctx context.Context) *sqlcgen.Queries { return journal.QueriesOf(ctx, p.queries) }

// conn é a conexão do gesto, para o SQL que o caderno não tem.
func (p Plays) conn(ctx context.Context) sqlcgen.DBTX { return journal.ConnOf(ctx, p.db) }
