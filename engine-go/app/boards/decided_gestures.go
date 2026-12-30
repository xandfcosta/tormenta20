package boards

import (
	"context"

	"t20engine/domain/board"
	"t20engine/domain/engine"
)

// As portas dos gestos que DECIDEM sobre o tabuleiro: a decisão roda sobre a aba que o gesto refez, e a gravação
// confere que ela não andou. A decisão em si, com o porquê, é do `domain/board` (`decided_gestures.go` de lá).

// AddNextMarker põe um marcador novo na casa, com a letra decidida sobre o tabuleiro que a mutação leu.
func (bs *Store) AddNextMarker(ctx context.Context, sessionID int64, boardID string, square engine.Square) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "add-next-marker", func(b *board.BoardState) error {
		return board.AddNextMarker(b, square, bs.newID)
	})
}

// ToggleMarkerHidden mostra ou esconde o marcador, conforme o que a mutação leu.
func (bs *Store) ToggleMarkerHidden(ctx context.Context, sessionID int64, boardID, markerID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "toggle-marker-hidden", func(b *board.BoardState) error {
		return board.ToggleMarkerHidden(b, markerID)
	})
}

// EraseMarker tira o marcador, e recusa o que não existe.
func (bs *Store) EraseMarker(ctx context.Context, sessionID int64, boardID, markerID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "erase-marker", func(b *board.BoardState) error {
		return board.EraseMarker(b, markerID)
	})
}

// ToggleTokenHidden mostra ou esconde a peça, conforme o que a mutação leu.
func (bs *Store) ToggleTokenHidden(ctx context.Context, sessionID int64, boardID, tokenID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "toggle-token-hidden", func(b *board.BoardState) error {
		return board.ToggleTokenHidden(b, tokenID)
	})
}

// ChooseTokenImage dá à peça a imagem que o mestre escolheu; nil volta à que lhe cabe. De quem é a imagem da conta se confere
// antes, em quem pede.
func (bs *Store) ChooseTokenImage(ctx context.Context, sessionID int64, boardID, tokenID string, image *board.TokenImage) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "choose-token-image", func(b *board.BoardState) error {
		return board.ChooseTokenImage(b, tokenID, image)
	})
}

// ChangeGround troca o chão do lugar.
func (bs *Store) ChangeGround(ctx context.Context, sessionID int64, boardID, ground string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "change-ground", func(b *board.BoardState) error {
		return board.ChangeGround(b, ground)
	})
}

// ToggleTokenMoving liga ou desliga o "em movimento" do objeto, conforme o que a mutação leu.
func (bs *Store) ToggleTokenMoving(ctx context.Context, sessionID int64, boardID, tokenID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "toggle-token-moving", func(b *board.BoardState) error {
		return board.ToggleTokenMoving(b, tokenID)
	})
}

// TakeTokenOff tira a peça do tabuleiro, e recusa a que não existe.
func (bs *Store) TakeTokenOff(ctx context.Context, sessionID int64, boardID, tokenID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "take-token-off", func(b *board.BoardState) error {
		return board.TakeTokenOff(b, tokenID)
	})
}
