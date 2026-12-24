package boards

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"t20engine/domain/board"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O GESTO DO TABULEIRO DECIDE SOBRE A ABA REFEITA DA LINHA DO TEMPO, como o da ficha, o da campanha e o da sessão
// (ver ADR 0004). A coluna `open_boards.state` é a projeção, para a leitura desenhar o mapa.

// RebuiltBoard é a aba refeita da linha do tempo, com a posição dela que já tem (`journal.Seen`), que a gravação
// confere. `Closed` é a aba que fechou: ela tem história, e não aceita mais gesto.
type RebuiltBoard struct {
	Board  *board.BoardState
	Closed bool
	journal.Seen
}

// boardRecorder é o registro da linha do tempo da aba `boardID` (`journal.Recorder`).
//
// Uma função, e não um valor como o da sessão, porque a aba tem DOIS nomes: a sessão, que é a dona da história no
// banco, e o id dela, que nomeia a linha do tempo. O registro numera a dona por um inteiro só, que é a sessão.
//
// O `Project` não faz nada, pela razão da sessão: a projeção é UMA coluna com o tabuleiro inteiro, que o
// `storedSnapshots` grava uma vez, do tabuleiro que o gesto deixou.
func boardRecorder(boardID string) journal.Recorder[*RebuiltBoard] {
	return journal.Recorder[*RebuiltBoard]{
		What:       fmt.Sprintf("o tabuleiro %s da sessão", boardID),
		StartedBy:  "a abertura da aba ou a gênese do boot",
		Timeline:   func(sessionID int64) journal.Timeline { return journal.BoardTimeline(sessionID, boardID) },
		StartKinds: board.WholeBoardFactKinds,
		New:        func() *RebuiltBoard { return &RebuiltBoard{Board: &board.BoardState{}} },
		Decode: func(kind string, payload json.RawMessage) (any, error) {
			return board.DecodeBoardFact(kind, payload)
		},
		Apply: func(b *RebuiltBoard, fact any, _ string) error {
			decided, ok := fact.(board.BoardFact)
			if !ok {
				return fmt.Errorf("o fato %T não é do tabuleiro", fact)
			}
			switch f := decided.(type) {
			case board.BoardClosed:
				b.Closed = true
			case board.BoardPortrait:
				b.Closed = f.Closed
			}
			return board.ApplyBoardFact(b.Board, decided)
		},
		Project: func(context.Context, sqlcgen.DBTX, int64, *RebuiltBoard, journal.Fact, string) error { return nil },
		Portrait: func(b *RebuiltBoard) (journal.Fact, error) {
			return board.BoardPortrait{Board: *board.DetachedBoard(b.Board), Seq: b.Board.Seq, Closed: b.Closed}, nil
		},
	}
}

// Boot põe a linha do tempo de toda aba aberta em condição de ser refeita, antes de qualquer gesto. Rodar de novo
// não grava nada.
type Boot struct{ gestureTx journal.GestureTx }

// NewBoot é o passo de subida do tabuleiro sobre este banco.
func NewBoot(gestureTx journal.GestureTx) Boot { return Boot{gestureTx: gestureTx} }

// RecordMissingGeneses grava a gênese de toda aba aberta que ainda não tem linha do tempo, e o retrato da que tem
// uma que não refaz a aba gravada: a migração que reescreveu a coluna, por exemplo, mudou o mapa sem fato. O que a
// mesa viu é a coluna, e é ela que a história passa a contar.
func (b Boot) RecordMissingGeneses(ctx context.Context) error {
	rows, err := b.gestureTx.Queries(ctx).ListAllOpenBoards(ctx)
	if err != nil {
		return fmt.Errorf("listar os tabuleiros abertos: %w", err)
	}
	for _, row := range rows {
		stored, err := parseBoardBlob(row.State)
		if err != nil {
			// SEGUE, com rastro: uma aba ilegível não pode impedir o servidor de subir para as outras mesas. O gesto
			// nela recusa, e a leitura dela já recusava. A linha do tempo ilegível é outra coisa, e derruba a subida,
			// como a da sessão: é fato gravado que esta versão deixou de saber ler.
			slog.Warn("o tabuleiro gravado não se lê, e ficou sem conferir a linha do tempo",
				"session_id", row.Sessionid, "board_id", row.Boardid, "err", err)
			continue
		}
		stored.ID, stored.Seq = row.Boardid, row.Openseq
		if err := b.startOrPortrait(ctx, row.Sessionid, stored); err != nil {
			return err
		}
	}
	return nil
}

func (b Boot) startOrPortrait(ctx context.Context, sessionID int64, stored *board.BoardState) error {
	recorder := boardRecorder(stored.ID)
	return b.gestureTx.Do(ctx, "conferir a linha do tempo do tabuleiro", func(ctx context.Context) error {
		q := b.gestureTx.Queries(ctx)
		recorded, err := journal.FactsIn(ctx, q, journal.BoardTimeline(sessionID, stored.ID))
		if err != nil {
			return err
		}
		if recorded == 0 {
			return recorder.Start(ctx, q, sessionID, func() (journal.Fact, error) {
				return board.BoardGenesis{Board: *stored, Seq: stored.Seq}, nil
			})
		}
		rebuilt, err := recorder.Load(ctx, q, sessionID)
		if err != nil {
			return err
		}
		_, differs, err := board.DiffBoard("boot", rebuilt.Board, stored)
		if err != nil {
			return err
		}
		if !differs && rebuilt.Board.Seq == stored.Seq {
			return nil
		}
		slog.Warn("a linha do tempo não refaz o tabuleiro gravado, e ganha o retrato dele",
			"session_id", sessionID, "board_id", stored.ID)
		return recorder.Record(ctx, q, rebuilt, board.BoardPortrait{Board: *stored, Seq: stored.Seq})
	})
}
