package boards

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"t20engine/domain/board"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O RETRATO DO TABULEIRO NO BANCO, e o banco é a FONTE DA VERDADE (ALE-375).
//
// Aqui morava uma gravação best-effort, e ela era a última do app: a mutação
// mudava a memória, a mesa via a peça andar, e a gravação saía numa goroutine
// que podia falhar depois — daí existirem uma marca de sujeira (`Dirty`), um
// `SaveFailed` e uma tarja na tela da Mesa. Agora a gravação mora DENTRO da
// mutação, como na fila (ALE-371, ALE-373): o que não pôde ser gravado não
// aconteceu, e quem clicou recebe a recusa.

// BoardSnapshots é a porta do retrato. Ela fala tipo de DOMÍNIO e não blob: o
// formato gravado é problema de quem implementa, e é por isso que o
// `json.Marshal` não aparece no store.
type BoardSnapshots interface {
	// Read devolve os tabuleiros abertos da sessão, na ordem de abertura: é a leitura de quem desenha.
	//
	// SESSÃO SEM TABULEIRO É LISTA VAZIA, e isso não é erro: é a resposta certa
	// para a mesa que ainda não abriu mapa nenhum, e o schema a diz (a linha
	// existe ou não existe). O erro de leitura SOBE.
	Read(ctx context.Context, sessionID int64) ([]*board.BoardState, error)
	// OpenIDs são os ids das abas abertas, na ordem delas.
	OpenIDs(ctx context.Context, sessionID int64) ([]string, error)
	// Load devolve a aba refeita da linha do tempo, que é sobre o que o gesto decide.
	Load(ctx context.Context, sessionID int64, boardID string) (*RebuiltBoard, error)
	// Open grava a aba nova no fim da ordem, com a gênese da linha do tempo dela, e escreve nela a posição que
	// ganhou. Com `ceiling` abas já abertas, recusa.
	Open(ctx context.Context, sessionID int64, b *board.BoardState, ceiling int) error
	// Record grava o que o gesto mudou na aba `decidedOn`, que ele deixou como `after`: o fato e a projeção. Se a
	// aba andou desde a decisão, recusa com `journal.ErrTimelineMoved`; sem mudança, só faz essa conferência.
	Record(ctx context.Context, sessionID int64, gesture string, decidedOn *RebuiltBoard, after *board.BoardState) error
	// Close tira a aba do banco e grava o fato que encerra a linha do tempo dela, com a mesma conferência.
	Close(ctx context.Context, sessionID int64, decidedOn *RebuiltBoard) error
}

// NewSnapshots é o retrato no SQLite deste app.
func NewSnapshots(gestureTx journal.GestureTx) BoardSnapshots {
	return storedSnapshots{gestureTx: gestureTx}
}

type storedSnapshots struct{ gestureTx journal.GestureTx }

func (sn storedSnapshots) Read(ctx context.Context, sessionID int64) ([]*board.BoardState, error) {
	rows, err := sn.gestureTx.Queries(ctx).ListOpenBoards(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("ler do banco os tabuleiros da sessão %d: %w", sessionID, err)
	}
	open := make([]*board.BoardState, 0, len(rows))
	for _, row := range rows {
		parsed, err := parseBoardBlob(row.State)
		if err != nil {
			return nil, fmt.Errorf("ler o tabuleiro %s da sessão %d: %w", row.Boardid, sessionID, err)
		}
		// O ID e a SEQUÊNCIA vêm da COLUNA e não do JSON: duas verdades sobre
		// quem é este tabuleiro é como elas divergem, e a de fora é a que a
		// gravação usa.
		parsed.ID = row.Boardid
		parsed.Seq = row.Openseq
		open = append(open, parsed)
	}
	return open, nil
}

func (sn storedSnapshots) OpenIDs(ctx context.Context, sessionID int64) ([]string, error) {
	ids, err := sn.gestureTx.Queries(ctx).ListOpenBoardIDs(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("ler as abas da sessão %d: %w", sessionID, err)
	}
	return ids, nil
}

func (sn storedSnapshots) Load(ctx context.Context, sessionID int64, boardID string) (*RebuiltBoard, error) {
	return boardRecorder(boardID).Load(ctx, sn.gestureTx.Queries(ctx), sessionID)
}

func (sn storedSnapshots) Open(ctx context.Context, sessionID int64, b *board.BoardState, ceiling int) error {
	blob, err := boardBlob(sessionID, b)
	if err != nil {
		return err
	}
	q := sn.gestureTx.Queries(ctx)
	b.Seq, err = q.OpenBoardAtTheEnd(ctx, sqlcgen.OpenBoardAtTheEndParams{
		Sessionid: sessionID, Boardid: b.ID, State: blob, Updatedat: dbvalue.NowISO(), Ceiling: int64(ceiling),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("esta sessão já tem %d tabuleiros abertos, que é o teto: feche um antes de abrir outro", ceiling)
	}
	if err != nil {
		return fmt.Errorf("abrir o tabuleiro %s da sessão %d: %w", b.ID, sessionID, err)
	}
	return boardRecorder(b.ID).Start(ctx, q, sessionID, func() (journal.Fact, error) {
		return board.BoardGenesis{Board: *b, Seq: b.Seq}, nil
	})
}

func (sn storedSnapshots) Record(
	ctx context.Context, sessionID int64, gesture string, decidedOn *RebuiltBoard, after *board.BoardState,
) error {
	q, recorder := sn.gestureTx.Queries(ctx), boardRecorder(after.ID)
	result, changed, err := board.DiffBoard(gesture, decidedOn.Board, after)
	if err != nil {
		return fmt.Errorf("comparar o tabuleiro %s da sessão %d antes e depois de %s: %w", after.ID, sessionID, gesture, err)
	}
	if !changed {
		return recorder.ConfirmUnmoved(ctx, q, decidedOn)
	}
	blob, err := boardBlob(sessionID, after)
	if err != nil {
		return err
	}
	if err := recorder.Record(ctx, q, decidedOn, result); err != nil {
		return err
	}
	if err := q.SaveOpenBoard(ctx, sqlcgen.SaveOpenBoardParams{
		State: blob, Updatedat: dbvalue.NowISO(), Sessionid: sessionID, Boardid: after.ID,
	}); err != nil {
		return fmt.Errorf("gravar o tabuleiro %s da sessão %d: %w", after.ID, sessionID, err)
	}
	return nil
}

func (sn storedSnapshots) Close(ctx context.Context, sessionID int64, decidedOn *RebuiltBoard) error {
	q, boardID := sn.gestureTx.Queries(ctx), decidedOn.Board.ID
	if err := boardRecorder(boardID).Record(ctx, q, decidedOn, board.BoardClosed{}); err != nil {
		return err
	}
	if err := q.DeleteOpenBoard(ctx, sqlcgen.DeleteOpenBoardParams{Sessionid: sessionID, Boardid: boardID}); err != nil {
		return fmt.Errorf("apagar o tabuleiro %s da sessão %d: %w", boardID, sessionID, err)
	}
	return nil
}

func boardBlob(sessionID int64, b *board.BoardState) (string, error) {
	blob, err := json.Marshal(b)
	if err != nil {
		return "", fmt.Errorf("serializar o tabuleiro %s da sessão %d: %w", b.ID, sessionID, err)
	}
	return string(blob), nil
}

var errBoardBlobMalformed = errors.New("o tabuleiro gravado não é um JSON que este app saiba ler")

// parseBoardBlob lê um blob gravado.
func parseBoardBlob(blob string) (*board.BoardState, error) {
	var parsed board.BoardState
	if err := json.Unmarshal([]byte(blob), &parsed); err != nil {
		return nil, fmt.Errorf("%w: %v", errBoardBlobMalformed, err)
	}
	parsed.FillEmptyTokens()
	return &parsed, nil
}
