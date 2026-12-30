package boards

import (
	"context"

	"t20engine/domain/board"
	"t20engine/domain/engine"
)

// As portas do MAPA DE FUNDO; a regra é do `domain/board` (`background.go` de lá). Quem confere de quem é a imagem é a
// cena, antes de pedir: a conta não é assunto do tabuleiro.

// PutMapBackground põe a imagem debaixo da grade, com o canto na casa `corner`.
func (bs *Store) PutMapBackground(ctx context.Context, sessionID int64, boardID, pictureID string, corner engine.Square) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "put-map-background", func(b *board.BoardState) error {
		board.PutMapBackground(b, pictureID, corner.X, corner.Y)
		return nil
	})
}

// FitMapBackground encaixa o mapa na grade.
func (bs *Store) FitMapBackground(ctx context.Context, sessionID int64, boardID string, fit board.MapFit) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "fit-map-background", func(b *board.BoardState) error {
		return board.FitMapBackground(b, fit)
	})
}

// DropPicture tira a imagem da conta de todo lugar em que este tabuleiro a mostra.
func (bs *Store) DropPicture(ctx context.Context, sessionID int64, boardID, pictureID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "drop-picture", func(b *board.BoardState) error {
		board.DropPicture(b, pictureID)
		return nil
	})
}

// RemoveMapBackground tira o mapa do tabuleiro. A imagem continua na conta.
func (bs *Store) RemoveMapBackground(ctx context.Context, sessionID int64, boardID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "remove-map-background", func(b *board.BoardState) error {
		board.RemoveMapBackground(b)
		return nil
	})
}
