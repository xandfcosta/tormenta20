package character

import (
	"context"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Plays são os GESTOS de um personagem que já existe e ainda não são comandos:
// os da Mesa que ainda não migraram (a entrega, a condição, o efeito encerrado, o PV fixado) e os da subida e da
// semente.
//
// Eles ainda gravam dentro da transação que a rota abre, e migram família a
// família para o `Commands`, onde cada gesto é o caso de uso inteiro (ADR 0017).
//
// Cada um deles faz a mesma sequência, e é ela que define a camada: pergunta a
// DECISÃO à regra — do `domain/sheet` ou do catálogo do livro —, GRAVA, e
// devolve o que mudou. A cena recebe o resultado e redesenha; ela não sabe em
// que ordem nada disso acontece, nem quais tabelas foram tocadas.
//
// TODO GESTO GRAVA NUMA TRANSAÇÃO, a que o `inTx` abre sobre o `GestureTx` (ou
// reusa, quando quem chama já abriu): é nela que o fato da ficha e as tabelas
// que ele explica saem no mesmo commit (ver "O diário" em docs/infra.md). Por
// isso toda consulta usa o caderno que o `inTx` entrega: fora da transação, o
// caderno é o do pool de leitura, e o SQLite recusa a gravação.
type Plays struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
}

// dieRoller é o DADO injetado: em produção, o `engine.RollDie`; no teste, o que o caso escolhe.
type dieRoller func(faces int) (int, error)

func NewPlays(gestureTx journal.GestureTx, catalogs *engine.Catalogs) Plays {
	return Plays{gestureTx: gestureTx, catalogs: catalogs}
}

// decideInTx é a decisão de um gesto que ainda passa pela borda da rota: a regra é a mesma do comando
// (`sheet.Decision`), e a gravação é dentro da transação de quem chama. Ele some com o `Plays`.
func (p Plays) decideInTx(ctx context.Context, what string, characterID int64, decide func(*sheet.Decision) error) error {
	return p.inTx(ctx, what, func(ctx context.Context, q *sqlcgen.Queries) error {
		decision, _, err := sheet.DecideOnSheet(ctx, q, p.catalogs, characterID)
		if err != nil {
			return err
		}
		if err := decide(decision); err != nil {
			return err
		}
		return sheet.RecordDecision(ctx, q, decision)
	})
}

// inTx roda o corpo na transação do gesto, com o contexto e o caderno dela, e o `which` entra na mensagem de
// falha: um "abrir a transação" sem o gesto não diz qual dos três estourou. O corpo recebe o contexto DO GESTO
// porque o de fora não o carrega: o fato da ficha gravado por ele sairia fora da transação.
func (p Plays) inTx(ctx context.Context, which string, body func(context.Context, *sqlcgen.Queries) error) error {
	return p.gestureTx.Do(ctx, which, func(ctx context.Context) error { return body(ctx, p.gestureTx.Queries(ctx)) })
}
