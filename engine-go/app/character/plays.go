package character

import (
	"t20engine/domain/engine"
	"t20engine/infra/journal"
)

// Plays são os GESTOS de um personagem que já existe: conjurar, beber uma dose,
// subir uma classe de nível e ligar um efeito.
//
// Cada um deles faz a mesma sequência, e é ela que define a camada: pergunta a
// DECISÃO à regra — do `domain/sheet` ou do catálogo do livro —, GRAVA, e
// devolve o que mudou. A cena recebe o resultado e redesenha; ela não sabe em
// que ordem nada disso acontece, nem quais tabelas foram tocadas.
//
// TODO GESTO GRAVA NUMA TRANSAÇÃO, a que o `inTx` abre sobre o `GestureTx` (ou
// reusa, quando quem chama já abriu): é nela que o fato da ficha e as tabelas
// que ele explica saem no mesmo commit (ver "O diário" em docs/infra.md). Por
// isso toda consulta usa o caderno que o `inTx` entrega, e não um solto: o
// solto grava por outra conexão, fora do fato, e enquanto a transação do gesto
// segura a trava do escritor ele espera o `busy_timeout` inteiro.
type Plays struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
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
	gestureTx journal.GestureTx, catalogs *engine.Catalogs,
	rollDie func(faces int) (int, error),
) Plays {
	return Plays{gestureTx: gestureTx, catalogs: catalogs, rollDie: rollDie}
}
