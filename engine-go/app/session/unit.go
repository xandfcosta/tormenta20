package session

import (
	"context"
	"database/sql"

	"t20engine/domain/live"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// A UNIDADE DE TRABALHO: um gesto da mesa, uma transação (ALE-373).
//
// Passar a vez é UMA mudança lógica que atravessa dois donos de dado — a FILA
// (o retrato da sessão) e a FICHA (os efeitos que duravam a vez, o mana da
// manutenção). Cada um gravado por conta dá um gesto pela metade: a vez passa e
// o efeito fica ligado na ficha de alguém, em silêncio.
//
// # Por que a unidade CARREGA as portas em vez de o chamador abrir uma transação
//
// Porque a transação não é um pedaço de estado que se pendura no ar: ela é uma
// CONEXÃO, e quem escrever por outra bate na trava desta e espera o
// `busy_timeout` inteiro — medido na ALE-371, `database is locked (5)
// (SQLITE_BUSY)`. As portas que a unidade entrega já estão ligadas à transação
// dela, e é isso que torna impossível escrever por fora sem querer.

// Unit são as portas de um gesto, todas na mesma transação.
type Unit struct {
	Snapshots   SessionSnapshots
	Sheet       live.SheetVitals
	TurnEffects live.SheetTurnEffects
	// InTx é o caderno de consultas LIGADO a esta transação, para o gesto que
	// precisa de uma porta que a unidade não carrega pronta.
	//
	// Ele existe por causa do TABULEIRO (ALE-376): o store dele guarda o
	// retrato no construtor, então pôr uma `BoardSnapshots` aqui não faria o
	// store usá-la — quem tem de receber a porta da transação é o STORE, e quem
	// a monta é o gesto. Entregar o caderno é o que permite isso sem esta
	// unidade conhecer o tabuleiro.
	//
	// O QUE ELE NÃO AFROUXA: tudo que se monta a partir dele continua preso à
	// transação, então a garantia do `Unit` — "não dá para escrever por fora
	// sem querer" — vale igual. O que ele permite é escrever por DENTRO de mais
	// lugares, que é justamente o pedido.
	InTx *sqlcgen.Queries
	// AfterCommit guarda o que só vale DEPOIS de o disco aceitar.
	//
	// O store dos tabuleiros mantém uma cópia em MEMÓRIA do que gravou, e ela
	// não participa da transação (a da mesa saiu: ela se lê do banco): o `rollback` desfaz o disco e deixa a memória
	// adiantada. Medido na ALE-376 — com a gravação da fila recusada por um
	// gatilho, a transação desfez tudo no banco e a peça continuou na casa nova
	// no mapa que a mesa vê. **Um gesto que desfaz metade é o que a unidade
	// existe para não ter.**
	//
	// Quem chama registra a instalação em memória aqui em vez de fazê-la na
	// hora; o `Do` roda as registradas depois do `Commit`, e não roda nenhuma se
	// ele falhar.
	AfterCommit func(install func())
}

// Units abre a unidade de trabalho. Quem implementa é o hospedeiro, que é quem
// sabe montar os adaptadores ligados a uma transação.
//
// REENTRANTE por contrato: um `Do` dentro de um gesto aberto reusa a transação
// dele em vez de abrir a segunda. Abrir a segunda é o impasse da ALE-371 com
// outro nome — ela pega outra conexão e espera a primeira, que espera o
// trabalho dela terminar.
//
// O erro do trabalho DESFAZ o que ele gravou: é isso que faz o gesto ser
// tudo-ou-nada. Aninhado, ele volta ao ponto de retorno dele, e o resto é de
// quem abriu o gesto (`journal.InGesture`).
type Units interface {
	Do(ctx context.Context, work func(context.Context, Unit) error) error
}

// SheetPorts é como o HOSPEDEIRO monta as portas da ficha a partir de um
// caderno de consultas — o dele, ou o ligado a uma transação.
//
// Ela existe porque as duas metades desta fatia moram em lados diferentes: o
// ADAPTADOR da ficha é do hospedeiro, que conhece o `sheet` e o catálogo; o
// CONTORNO do gesto é daqui, e o `TestNoPresentationLayerOpensATransaction`
// cobra exatamente isso — quem decide o que é um gesto não é quem sabe o que é
// um `http.ResponseWriter`.
//
// O `afterCommit` é o mesmo do `Unit.AfterCommit`: o adaptador que grava uma ficha registra ali o aviso dela
// (o `CharacterChanged`), para a Mesa só saber da ficha nova depois que o disco a aceitou.
type SheetPorts func(q *sqlcgen.Queries, afterCommit func(install func())) (live.SheetVitals, live.SheetTurnEffects)

// NewUnits monta a unidade de trabalho sobre o banco deste app.
func NewUnits(database *sql.DB, q *sqlcgen.Queries, ports SheetPorts) Units {
	return storedUnits{db: database, q: q, ports: ports}
}

type storedUnits struct {
	db    *sql.DB
	q     *sqlcgen.Queries
	ports SheetPorts
}

// unitKey marca no contexto a unidade do gesto, para o store ler pelo retrato dela.
type unitKey struct{}

// Do monta a unidade sobre a transação do gesto (`journal.InGesture`) e desfaz tudo se o trabalho devolver
// erro. A transação é a do gesto inteiro: quem começou na ficha ou no tabuleiro já a abriu, e a unidade a
// REUSA em vez de pedir a segunda conexão do pool, que é o impasse com o `busy_timeout` da ALE-371. O
// `TestANestedUnitReusesTheOpenTransaction` prova a reentrância, e falha LENTO de propósito: sem ela a espera
// é o `busy_timeout` inteiro, que é o sintoma que a pessoa vai ver.
//
// O `TestAGestureOpensExactlyOneUnit` prende a outra metade: um gesto abre UMA unidade por desenho, e a
// reentrância é o que salva quem escrever o gesto que chama outro.
//
// O trabalho recebe o contexto DE DENTRO, que carrega a transação e a unidade: é por ele que o que o trabalho
// chama acha as duas.
func (u storedUnits) Do(ctx context.Context, work func(context.Context, Unit) error) error {
	return journal.InGesture(ctx, u.db, u.q, "gravar o gesto da mesa", func(ctx context.Context, inTx *sqlcgen.Queries) error {
		afterCommit := func(install func()) { journal.AfterCommit(ctx, install) }
		sheetPort, turnPort := u.ports(inTx, afterCommit)
		unit := Unit{
			Snapshots: NewSnapshots(inTx), Sheet: sheetPort, TurnEffects: turnPort, InTx: inTx,
			AfterCommit: afterCommit,
		}
		return work(WithUnit(ctx, unit), unit)
	})
}

// WithUnit devolve um contexto que carrega a unidade aberta, para quem for
// chamado lá de dentro reusá-la em vez de abrir a segunda.
func WithUnit(ctx context.Context, unit Unit) context.Context {
	return context.WithValue(ctx, unitKey{}, unit)
}
