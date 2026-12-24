package boards

import (
	"context"
	"errors"
	"fmt"

	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/infra/events"
)

// ErrSceneNotArchived é a cena que o acervo não guardou: ela continua na mesa. A frase é a que o mestre lê, e a causa
// vem embrulhada junto, para o log.
var ErrSceneNotArchived = errors.New("a cena não foi guardada no acervo, e continua na mesa")

// ArchiveScene decide guardar a cena no acervo da campanha, sem gravar, e devolve a gravação, para ela entrar no mesmo
// commit que fecha a aba. Quem a cumpre é a campanha (`campaign.Commands.ArchivePlace`).
type ArchiveScene func(ctx context.Context, scene *board.BoardState) (record func(context.Context) error, err error)

// EndScene ARQUIVA o tabuleiro no acervo da campanha e o tira da mesa, e diz quantas abas ficaram. Encerrar a que não
// está aberta não é erro: são dois cliques no mesmo botão, e o que o segundo pediu já aconteceu.
//
// TUDO-OU-NADA: a cena que não coube no acervo CONTINUA na mesa (`ErrSceneNotArchived`). Fechar mesmo assim era a
// regra de antes, com a falha num log que o mestre não lê, e as peças que ele montou sumiam sem aviso. O apagar que
// falha recusa também: uma aba que sumisse da tela com a linha viva no banco voltaria como um tabuleiro FANTASMA.
func (bs *Store) EndScene(ctx context.Context, sessionID int64, boardID string, archive ArchiveScene) (left int, err error) {
	// A aba padrão se resolve UMA vez: resolvida a cada tentativa, o segundo de dois cliques juntos perderia a corrida
	// e fecharia a aba seguinte.
	if boardID == "" {
		if boardID, err = bs.DefaultBoardID(ctx, sessionID); err != nil {
			return 0, err
		}
	}
	err = bs.recordDecided(ctx, sessionID, events.BoardClosed{SessionID: sessionID}, func() (session.Beside, error) {
		scene, err := bs.loadOpen(ctx, sessionID, boardID)
		if errors.Is(err, errNoBoard) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		recordArchive, err := archive(ctx, scene.Board)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrSceneNotArchived, err)
		}
		return func(ctx context.Context) error {
			if err := recordArchive(ctx); err != nil {
				return fmt.Errorf("%w: %w", ErrSceneNotArchived, err)
			}
			return bs.snapshots.Close(ctx, sessionID, scene)
		}, nil
	})
	if err != nil {
		return 0, err
	}
	// Contadas DEPOIS do commit: antes dele, duas abas fechadas juntas contariam uma à outra, e nenhuma se diria a
	// última.
	ids, err := bs.snapshots.OpenIDs(ctx, sessionID)
	return len(ids), err
}
