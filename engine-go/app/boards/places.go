package boards

import (
	"context"

	"t20engine/domain/board"
)

// OpenPlace põe a cena de um lugar guardado numa ABA NOVA, sem tocar no que já está na mesa. É o que "Reabrir"
// faz: as duas cenas ficam abertas, cada uma na sua aba, e não há arquivamento preventivo porque nada é
// substituído. A cena vem do acervo da campanha (`campaign.Reads.StoredScene`), que confere que o lugar é dela.
func (bs *Store) OpenPlace(ctx context.Context, sessionID int64, scene *board.BoardState) (*board.BoardState, error) {
	scene.ID = bs.newID()
	return bs.opens(ctx, sessionID, scene)
}
