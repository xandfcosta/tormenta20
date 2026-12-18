package boards

import (
	"context"
	"fmt"

	"t20engine/domain/board"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// OpenPlace põe a cena de um lugar guardado numa ABA NOVA, sem tocar no que já está na mesa. É o que "Reabrir"
// faz: as duas cenas ficam abertas, cada uma na sua aba, e não há arquivamento preventivo porque nada é
// substituído. A cena vem do acervo da campanha (`campaign.Places.StoredScene`), que confere que o lugar é dela.
func (bs *Store) OpenPlace(ctx context.Context, sessionID int64, scene *board.BoardState) (*board.BoardState, error) {
	err := bs.locked(ctx, "reabrir o lugar", func(ctx context.Context) error {
		// A LEITURA QUE FALHA RECUSA (ALE-375): sem saber quais abas já estão abertas, abrir mais uma
		// passa por cima do teto e pode duplicar a cena que já estava na mesa.
		open, err := bs.snapshotsFor(ctx).Read(ctx, sessionID)
		if err != nil {
			return err
		}
		if len(open) >= openBoardsCeiling {
			return fmt.Errorf(
				"esta sessão já tem %d tabuleiros abertos (teto %d): feche um antes de abrir outro lugar",
				len(open), openBoardsCeiling)
		}
		scene.ID = bs.newID()
		scene.Seq = nextSeq(open)
		// GRAVADA AO ABRIR: a cena reaberta morava só na memória até o primeiro gesto gravá-la, e um
		// reinício no meio a perdia. Sem cópia em memória, abrir é gravar.
		return bs.snapshotsFor(ctx).Open(ctx, sessionID, scene)
	})
	if err != nil {
		return nil, err
	}
	journal.Publish(ctx, bs.bus, events.BoardOpened{SessionID: sessionID})
	return scene, nil
}
