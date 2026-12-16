package boards

import (
	"context"

	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/infra/journal"
)

// OS GESTOS QUE ATRAVESSAM O TABULEIRO E A FILA (ALE-376).
//
// Cada store é tudo-ou-nada sozinho desde a ALE-373 e a ALE-375. O que faltava
// é o gesto que escreve nos DOIS: ele gravava em duas transações, e a segunda
// podia falhar com a primeira já feita.
//
// # Por que eles moram aqui, e não na cena
//
// Porque a TRANSAÇÃO é o contorno do gesto, e desenhar esse contorno é decidir
// o que o gesto É — trabalho de caso de uso, não de quem sabe o que é um
// `http.ResponseWriter`. O `TestNoPresentationLayerOpensATransaction` cobra
// isso, e a cena passou a chamar estes métodos em vez de encadear os dois
// stores.
//
// # Por que em `app/boards` e não num pacote novo
//
// Porque o destino de uma função é a DEPENDÊNCIA dela, e a parte cara destes
// gestos é a mutação do tabuleiro — o store, a trava e o retrato estão todos
// aqui. A fila entra por `app/session`, que este pacote passa a importar; o
// caminho contrário não existe, então não há ciclo.

// Gestures são os gestos de tabuleiro que também escrevem na fila.
type Gestures struct {
	boards   *Store
	sessions *session.Store
	// gestureTx abre o gesto que grava o tabuleiro e a fila juntos.
	gestureTx journal.GestureTx
	// access é a TRAVA da sessão. Ela entra porque o `RestartCombat` é gesto do
	// MESTRE e a conferência é do caso de uso — a cena decide o que desenhar, e
	// quem decide se o gesto pode é quem o executa.
	access session.Access
}

func NewGestures(
	boards *Store, sessions *session.Store, gestureTx journal.GestureTx, access session.Access,
) Gestures {
	return Gestures{boards: boards, sessions: sessions, gestureTx: gestureTx, access: access}
}

// ConfirmMove faz a peça pousar E cobra a ação do turno, na MESMA transação.
//
// # O que estava errado
//
// As duas gravações saíam em transações diferentes, nesta ordem: a peça pousava
// e só então a ação era cobrada. Uma falha na cobrança deixava **o movimento
// feito e o turno intacto** — o combatente andou de graça, e ninguém na mesa
// tem como notar, porque a tela mostra exatamente o que se espera de um
// movimento que deu certo.
//
// # A ORDEM interna não mudou, e ela é regra do livro
//
// A CONFERÊNCIA vem antes do pouso e a COBRANÇA depois. Cobrar antes basta para
// o número ficar certo e não basta para a mesa: entre a conferência e a cobrança
// o `CommitMove` ainda pode recusar — e aí o turno não é cobrado, que é o lado
// seguro dos dois. O que a transação acrescenta é a outra ponta: agora a
// cobrança que falha DESFAZ o pouso.
//
// QUEM ANDA É QUEM ESTÁ NA VEZ, e só dele se cobra: o mestre move peça fora de
// turno o tempo todo — arrumando a cena, empurrando um NPC —, e cobrar dele a
// ação de outro combatente tiraria do turno de quem não se mexeu (p233).
func (g Gestures) ConfirmMove(
	ctx context.Context, sessionID int64, boardID string, who board.Mover,
) (*board.BoardState, error) {
	var landed *board.BoardState
	err := g.gestureTx.Do(ctx, "mover a peça e cobrar a ação", func(inGesture context.Context) error {
		state, err := g.sessions.State(inGesture, sessionID)
		if err != nil {
			return err
		}
		moved, err := g.boards.Get(inGesture, sessionID, boardID)
		if err != nil {
			return err
		}
		onTurn := board.MovedTokenIsOnTurn(state, moved)
		if onTurn {
			if err := g.sessions.ActionFits(inGesture, sessionID, engine.ActionMovement); err != nil {
				return err
			}
		}
		// Versão ZERO: o `CommitMove` só compara quando ela é positiva, e quem
		// confirma acabou de ver a cena que o servidor desenhou. A trava contra
		// a mesa ter mudado é a REVALIDAÇÃO da vez, que o `CommitMove` refaz.
		landed, err = g.boards.CommitMove(inGesture, sessionID, boardID, state, 0, who)
		if err != nil || !onTurn {
			return err
		}
		_, err = g.sessions.SpendAction(inGesture, sessionID, engine.ActionMovement)
		return err
	})
	if err != nil {
		return nil, err
	}
	return landed, nil
}
