package boards

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/infra/events"
)

// RemeasureCharacter regrava o deslocamento das peças deste personagem em todo tabuleiro aberto da
// sessão, e SÓ onde o número mudou.
//
// A peça media a ficha uma vez, ao entrar no mapa, e a ficha muda no meio da cena: o interruptor
// "em terreno natural" acende a isenção de terreno difícil (p63), a condição Lento corta o
// deslocamento. Quem chama é o aviso de que a ficha mudou, e por ele passa também o PV de cada
// golpe — gravar sem comparar mandaria a mesa inteira redesenhar o tabuleiro a cada dano.
//
// Uso: `bs.RemeasureCharacter(ctx, 3, 7, board.TokenMovement{Squares: 6})` acerta as peças do
// personagem 7 nos tabuleiros da sessão 3.
func (bs *Store) RemeasureCharacter(ctx context.Context, sessionID, characterID int64, movement board.TokenMovement) error {
	if movement.Squares <= 0 {
		return nil
	}
	return bs.recordDecided(ctx, sessionID, events.BoardChanged{SessionID: sessionID}, func() (session.Beside, error) {
		stale, err := bs.decideOnEach(ctx, sessionID, "set-speeds", func(b *board.BoardState) bool {
			return remeasures(b, characterID, movement)
		})
		if err != nil || len(stale) == 0 {
			return nil, err
		}
		return bs.beside(stale...), nil
	})
}

// remeasures grava o deslocamento nas peças do personagem que estão com outro, e diz se alguma estava.
func remeasures(b *board.BoardState, characterID int64, movement board.TokenMovement) bool {
	stale := map[string]board.TokenMovement{}
	for _, token := range b.Tokens {
		if token.CharacterID == nil || *token.CharacterID != characterID {
			continue
		}
		if token.SpeedSquares != movement.Squares || token.IgnoresDifficult != movement.IgnoresDifficult ||
			!slices.Equal(token.OtherModes, movement.Modes) {
			stale[token.ID] = movement
		}
	}
	if len(stale) == 0 {
		return false
	}
	board.SetSpeeds(b, stale)
	return true
}

// SessionsWithPieceOf devolve as sessões não encerradas com tabuleiro aberto que tem peça deste
// personagem, lidas do banco numa consulta.
func (bs *Store) SessionsWithPieceOf(ctx context.Context, characterID int64) ([]int64, error) {
	rows, err := bs.gestureTx.Queries(ctx).ListLiveOpenBoards(ctx)
	if err != nil {
		return nil, fmt.Errorf("ler os tabuleiros abertos: %w", err)
	}
	var found []int64
	for _, row := range rows {
		if slices.Contains(found, row.Sessionid) {
			continue
		}
		parsed, err := parseBoardBlob(row.State)
		if err != nil {
			// SEGUE para as outras sessões, mas com rastro: um tabuleiro ilegível não pode impedir a
			// remedida das mesas sãs, e calado ele deixaria a peça com o número velho sem ninguém saber.
			slog.Warn("tabuleiro ilegível na busca de peças para remedir",
				"session_id", row.Sessionid, "board_id", row.Boardid, "character_id", characterID, "err", err)
			continue
		}
		if hasPieceOf(parsed, characterID) {
			found = append(found, row.Sessionid)
		}
	}
	return found, nil
}

func hasPieceOf(b *board.BoardState, characterID int64) bool {
	for _, token := range b.Tokens {
		if token.CharacterID != nil && *token.CharacterID == characterID {
			return true
		}
	}
	return false
}
