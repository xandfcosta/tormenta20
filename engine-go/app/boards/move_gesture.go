package boards

import (
	"context"

	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// OS GESTOS QUE ATRAVESSAM O TABULEIRO E A FILA: os que gravam nos dois, e os que gravam só no tabuleiro mas DECIDEM
// olhando a fila (de quem é a vez, quem está nela para virar peça).
//
// Os dois tipos passam pelo `session.Store.DecideWith`: ele decide sobre a sessão refeita, o tabuleiro vai ao lado
// (`session.Beside`) no mesmo commit, e a gravação confere a posição dos DOIS. O gesto que só olha a fila confere
// também, e sem gravar fato nela: a peça posta para quem acabou de sair da iniciativa nasceria amarrada a uma linha
// que não existe.
//
// Eles moram em `app/boards`, e não na cena, porque o contorno do gesto é do caso de uso
// (`TestNoPresentationLayerOpensATransaction`); e aqui, e não num pacote novo, porque a parte cara deles é a mutação
// do tabuleiro. A fila entra por `app/session`, e o caminho contrário não existe.

// Gestures são os gestos de tabuleiro que também olham ou escrevem a fila.
type Gestures struct {
	boards   *Store
	sessions *session.Store
	// access é a TRAVA da sessão. Ela entra porque o `RestartCombat` é gesto do
	// MESTRE e a conferência é do caso de uso — a cena decide o que desenhar, e
	// quem decide se o gesto pode é quem o executa.
	access session.Access
}

func NewGestures(boards *Store, sessions *session.Store, access session.Access) Gestures {
	return Gestures{boards: boards, sessions: sessions, access: access}
}

// readingTheQueue é o gesto que só muda o tabuleiro e decide olhando a fila.
func (g Gestures) readingTheQueue(
	ctx context.Context, sessionID int64, boardID, gesture string,
	fn func(*board.BoardState, *live.SessionRuntimeState) error,
) (*board.BoardState, error) {
	return g.withTheQueue(ctx, sessionID, boardID, gesture,
		func(b *board.BoardState, queue *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return nil, fn(b, queue)
		})
}

// withTheQueue é o gesto que muda uma aba e, com os fatos que `fn` devolve, a fila. O evento é o da peça que mudou:
// as telas que ele acorda são as mesmas da fila.
func (g Gestures) withTheQueue(
	ctx context.Context, sessionID int64, boardID, gesture string,
	fn func(*board.BoardState, *live.SessionRuntimeState) ([]live.SessionFact, error),
) (*board.BoardState, error) {
	var after *board.BoardState
	_, err := g.sessions.DecideWith(ctx, sessionID, events.BoardChanged{SessionID: sessionID},
		func(queue *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			var facts []live.SessionFact
			decided, err := g.boards.decide(ctx, sessionID, boardID, gesture, func(b *board.BoardState) (err error) {
				facts, err = fn(b, queue)
				return err
			})
			if err != nil {
				return nil, nil, err
			}
			after = decided.after
			return facts, g.boards.beside(decided), nil
		})
	if err != nil {
		return nil, err
	}
	return after, nil
}

// beside é a gravação das abas decididas como o que a sessão grava ao lado.
func (bs *Store) beside(all ...decidedBoard) session.Beside {
	return func(ctx context.Context) error { return bs.record(ctx, all...) }
}

// ProposeNextStop acrescenta uma parada ao movimento que esta pessoa monta com a peça: as paradas que já existem saem
// da aba sobre a qual o gesto decide, e não de uma leitura antes dele.
func (g Gestures) ProposeNextStop(
	ctx context.Context, sessionID int64, boardID, tokenID string, destination engine.Square, by board.Mover,
) (*board.BoardState, error) {
	return g.readingTheQueue(ctx, sessionID, boardID, "propose-next-stop",
		func(b *board.BoardState, queue *live.SessionRuntimeState) error {
			stops, err := board.StopsSoFar(b, tokenID, by.UserID)
			if err != nil {
				return err
			}
			return board.ProposeMoveWithStops(b, queue, tokenID, append(stops, destination), by)
		})
}

// UndoLastStop tira a última perna do movimento que esta pessoa monta.
func (g Gestures) UndoLastStop(
	ctx context.Context, sessionID int64, boardID, tokenID string, by board.Mover,
) (*board.BoardState, error) {
	return g.readingTheQueue(ctx, sessionID, boardID, "undo-last-stop",
		func(b *board.BoardState, queue *live.SessionRuntimeState) error {
			return board.UndoLastStop(b, queue, tokenID, by)
		})
}

// ChangeMoveMode troca o modo do movimento proposto (a pé, escalando, nadando, voando) e o mede de novo. A regra é do
// `board.ChangeMoveMode`.
func (g Gestures) ChangeMoveMode(
	ctx context.Context, sessionID int64, boardID, tokenID string, mode board.MoveModeKind, by board.Mover,
) (*board.BoardState, error) {
	return g.readingTheQueue(ctx, sessionID, boardID, "change-move-mode",
		func(b *board.BoardState, queue *live.SessionRuntimeState) error {
			return board.ChangeMoveMode(b, queue, tokenID, mode, by)
		})
}

// Populate faz nascer no mapa as peças dos combatentes escolhidos, já com o deslocamento que `movementOf` lê da
// ficha: sem ele o alcance não acende, e a peça parece uma que não anda. A ficha que não se mede não segura as
// outras: a peça dela nasce sem deslocamento, e ganha um quando a ficha mudar.
func (g Gestures) Populate(
	ctx context.Context, sessionID int64, boardID string, chosen board.EntrySelection,
	movementOf func(ctx context.Context, characterID int64) board.TokenMovement,
) (*board.BoardState, error) {
	return g.readingTheQueue(ctx, sessionID, boardID, "populate",
		func(b *board.BoardState, queue *live.SessionRuntimeState) error {
			board.PopulateBoard(b, queue, g.boards.newID, chosen)
			speeds := map[string]board.TokenMovement{}
			for _, token := range b.Tokens {
				if token.CharacterID == nil || token.SpeedSquares > 0 {
					continue
				}
				if movement := movementOf(ctx, *token.CharacterID); movement.Squares > 0 {
					speeds[token.ID] = movement
				}
			}
			if len(speeds) > 0 {
				board.SetSpeeds(b, speeds)
			}
			return nil
		})
}

// ConfirmMove faz a peça pousar E cobra a ação do turno, no mesmo commit: a cobrança que falha não deixa a peça
// andar de graça.
//
// A ação se confere ANTES do pouso: quem já gastou o movimento ouve isso, e não a recusa do mapa.
//
// QUEM ANDA É QUEM ESTÁ NA VEZ, e só dele se cobra: o mestre move peça fora de
// turno o tempo todo — arrumando a cena, empurrando um NPC —, e cobrar dele a
// ação de outro combatente tiraria do turno de quem não se mexeu (p233).
func (g Gestures) ConfirmMove(
	ctx context.Context, sessionID int64, boardID string, who board.Mover,
) (*board.BoardState, error) {
	return g.withTheQueue(ctx, sessionID, boardID, "commit-move",
		func(b *board.BoardState, queue *live.SessionRuntimeState) (spent []live.SessionFact, err error) {
			if board.MovedTokenIsOnTurn(queue, b) {
				if spent, err = session.TurnSpending(queue, engine.ActionMovement); err != nil {
					return nil, err
				}
			}
			// Versão ZERO: o `CommitMove` só a compara quando é positiva, e quem confirma acabou de ver a cena que o
			// servidor desenhou. O que protege da mesa que mudou é ele conferir a vez de novo.
			return spent, board.CommitMove(b, queue, 0, who)
		})
}
