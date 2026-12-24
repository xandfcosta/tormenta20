package boards

import (
	"context"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/board"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Close encerra UM tabuleiro: a linha sai do banco. As posições não são guardadas — quem guarda a cena
// para outro dia é o `EndScene`, que a arquiva no acervo da campanha.
//
// O DELETE QUE FALHA RECUSA o gesto (ALE-375), e a aba continua onde estava: uma aba que sumisse da
// tela com a linha viva no banco voltaria no próximo boot como um tabuleiro FANTASMA, com as peças de
// uma cena que a mesa já encerrou.
func (bs *Store) Close(ctx context.Context, sessionID int64, boardID string) error {
	_, err := bs.closes(ctx, sessionID, boardID, nil)
	return err
}

// ArchiveScene decide guardar a cena no acervo da campanha, sem gravar, e devolve a gravação, para ela entrar no mesmo
// commit que fecha a aba. Quem a cumpre é a campanha (`campaign.Commands.ArchivePlace`).
type ArchiveScene func(ctx context.Context, scene *board.BoardState) (record func(context.Context) error, err error)

// EndScene ARQUIVA o tabuleiro no acervo da campanha e o tira da mesa, e diz quantas abas sobraram.
//
// TUDO-OU-NADA: a cena que não coube no acervo CONTINUA na mesa, e a recusa diz por quê. Fechar mesmo assim era a
// regra de antes, com a falha num log que o mestre não lê, e as peças que ele montou sumiam sem aviso.
func (bs *Store) EndScene(ctx context.Context, sessionID int64, boardID string, archive ArchiveScene) (left int, err error) {
	return bs.closes(ctx, sessionID, boardID, archive)
}

// closes fecha a aba, com o que se grava junto, e diz quantas ficaram na mesa. Fechar a que não está aberta não é erro:
// são dois cliques no mesmo botão, e o que o segundo pediu já aconteceu.
func (bs *Store) closes(ctx context.Context, sessionID int64, boardID string, archive ArchiveScene) (left int, err error) {
	// A aba padrão se resolve UMA vez: resolvida a cada tentativa, o segundo de dois cliques juntos perderia a corrida
	// e fecharia a aba seguinte.
	if boardID == "" {
		if boardID, err = bs.DefaultBoardID(ctx, sessionID); err != nil {
			return 0, err
		}
	}
	closed := false
	err = app.DecideUntilRecorded(fmt.Sprintf("o tabuleiro da sessão %d", sessionID), func() error {
		scene, err := bs.loadOpen(ctx, sessionID, boardID)
		if errors.Is(err, errNoBoard) {
			return nil
		}
		if err != nil {
			return err
		}
		recordArchive := func(context.Context) error { return nil }
		if archive != nil {
			if recordArchive, err = archive(ctx, scene.Board); err != nil {
				return notArchived(err)
			}
		}
		if err := bs.gestureTx.Do(ctx, "fechar o tabuleiro", func(ctx context.Context) error {
			if err := recordArchive(ctx); err != nil {
				return notArchived(err)
			}
			return bs.snapshots.Close(ctx, sessionID, scene)
		}); err != nil {
			return err
		}
		closed = true
		return nil
	})
	if err != nil {
		return 0, err
	}
	if closed {
		journal.Publish(ctx, bs.bus, events.BoardClosed{SessionID: sessionID})
	}
	// Contadas DEPOIS do commit: antes dele, duas abas fechadas juntas contariam uma à outra, e nenhuma se diria a
	// última.
	ids, err := bs.snapshots.OpenIDs(ctx, sessionID)
	return len(ids), err
}

func notArchived(err error) error {
	return fmt.Errorf("a cena não foi guardada no acervo, e continua na mesa: %w", err)
}
