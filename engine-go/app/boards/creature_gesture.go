package boards

import (
	"context"

	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// JoinOnMap põe `row` na fila e a peça dela em `at`, no mesmo commit: a criatura que não entra no mapa não fica na fila.
// `size` é a categoria do livro ("Grande"), de onde sai quanto a peça ocupa.
//
//	after, err := gestures.JoinOnMap(ctx, 9, "", ogre, "Grande", engine.Square{X: 4, Y: 2})
func (g Gestures) JoinOnMap(
	ctx context.Context, sessionID int64, boardID string, row live.InitiativeEntry, size string, at engine.Square,
) (*board.BoardState, error) {
	return g.withTheQueue(ctx, sessionID, boardID, "creature-on-map",
		func(b *board.BoardState, queue *live.SessionRuntimeState) ([]live.SessionFact, error) {
			joining := row
			joining.ID = g.boards.newID()
			// A peça leva o NOME que a linha vai ganhar na fila (`live.JoinQueue`): o segundo Ogro é "Ogro 2" nos dois.
			label := live.NumberedLabel(queue, row.Label)
			joins, err := live.JoinQueue(queue, joining, func() string { return joining.ID })
			if err != nil {
				return nil, err
			}
			return joins, board.PlaceToken(b, board.BoardToken{
				Label: label, Kind: row.Type, Size: size, EntryID: &joining.ID, X: at.X, Y: at.Y,
			}, g.boards.newID)
		})
}
