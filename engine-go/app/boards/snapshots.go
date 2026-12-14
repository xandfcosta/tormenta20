package boards

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"t20engine/app/journal"
	"t20engine/domain/board"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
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
	// Read devolve os tabuleiros abertos da sessão, na ordem de abertura.
	//
	// SESSÃO SEM TABULEIRO É LISTA VAZIA, e isso não é erro: é a resposta certa
	// para a mesa que ainda não abriu mapa nenhum, e o schema a diz (a linha
	// existe ou não existe). O que MUDOU é o erro de leitura, que agora SOBE em
	// vez de virar "sem tabuleiro" num log — ver o `Read` da fila, que contava a
	// mesma mentira até a ALE-373.
	Read(ctx context.Context, sessionID int64) ([]*board.BoardState, error)
	// Open grava a aba nova e a gênese da linha do tempo dela, no mesmo commit.
	Open(ctx context.Context, sessionID int64, b *board.BoardState) error
	// Record grava o tabuleiro que um gesto mudou e o fato que leva `before` a `after`, no mesmo commit. Sem
	// mudança, não grava nada. A aba aberta antes do diário ganha aqui a gênese, que é o `before`.
	//
	// UM tabuleiro, e não os abertos todos: com oito abas, gravar todas a cada peça que anda seriam oito
	// serializações e oito upserts por gesto. Quem chama sabe qual aba mudou porque acabou de mutá-la.
	Record(ctx context.Context, sessionID int64, gesture string, before, after *board.BoardState) error
	// Close tira do banco a aba fechada e grava o fato que encerra a linha do tempo dela.
	Close(ctx context.Context, sessionID int64, b *board.BoardState) error
}

// snapshotsKey marca no contexto o retrato de uma TRANSAÇÃO ABERTA. Chave de
// tipo próprio e não string: é o jeito de o valor não colidir com o de outro
// pacote — a mesma forma que o `unitKey` da unidade de trabalho usa.
type snapshotsKey struct{}

// WithSnapshots devolve um contexto que carrega o retrato de uma transação.
//
// É por aqui que o TABULEIRO entra na unidade de trabalho da fila (ALE-376). O
// store guarda o retrato dele no construtor, e um gesto que atravessa os dois
// donos de dado precisa que a gravação do tabuleiro vá pela MESMA transação —
// senão ela pega a segunda conexão do pool e bate na trava da primeira, que é
// o impasse da ALE-371.
//
// Pelo CONTEXTO e não por um parâmetro em cada método: são vinte e tantas
// mutações no store, e um parâmetro a mais em todas elas seria pago por quem
// nunca abre transação — que é quase todo chamador.
func WithSnapshots(ctx context.Context, snapshots BoardSnapshots) context.Context {
	return context.WithValue(ctx, snapshotsKey{}, snapshots)
}

// NewSnapshots é o retrato no SQLite deste app.
func NewSnapshots(q *sqlcgen.Queries) BoardSnapshots {
	return storedSnapshots{q: q}
}

type storedSnapshots struct {
	q *sqlcgen.Queries
}

func (sn storedSnapshots) Read(ctx context.Context, sessionID int64) ([]*board.BoardState, error) {
	rows, err := sn.q.ListOpenBoards(ctx, sessionID)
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
		// quem é este tabuleiro é como elas divergem, e a de fora é a que o
		// upsert usa.
		parsed.ID = row.Boardid
		parsed.Seq = row.Openseq
		open = append(open, parsed)
	}
	return open, nil
}

func (sn storedSnapshots) Open(ctx context.Context, sessionID int64, b *board.BoardState) error {
	if err := sn.save(ctx, sessionID, b); err != nil {
		return err
	}
	return journal.Append(ctx, sn.q, journal.BoardTimeline(sessionID, b.ID), genesisOf(b))
}

func (sn storedSnapshots) Record(ctx context.Context, sessionID int64, gesture string, before, after *board.BoardState) error {
	result, changed, err := board.DiffBoard(gesture, before, after)
	if err != nil {
		return fmt.Errorf("comparar o tabuleiro %s da sessão %d antes e depois de %s: %w", after.ID, sessionID, gesture, err)
	}
	if !changed {
		return nil
	}
	if err := sn.save(ctx, sessionID, after); err != nil {
		return err
	}
	return journal.Append(ctx, sn.q, journal.BoardTimeline(sessionID, after.ID), genesisOf(before), result)
}

func (sn storedSnapshots) Close(ctx context.Context, sessionID int64, b *board.BoardState) error {
	if err := sn.q.DeleteOpenBoard(ctx, sqlcgen.DeleteOpenBoardParams{
		Sessionid: sessionID, Boardid: b.ID,
	}); err != nil {
		return fmt.Errorf("apagar o tabuleiro %s da sessão %d: %w", b.ID, sessionID, err)
	}
	return journal.Append(ctx, sn.q, journal.BoardTimeline(sessionID, b.ID), genesisOf(b), board.BoardClosed{})
}

// genesisOf é a gênese preguiçosa da aba: o tabuleiro como estava, com a posição da aba.
func genesisOf(b *board.BoardState) func() journal.Fact {
	return func() journal.Fact { return board.BoardGenesis{Board: *b, Seq: b.Seq} }
}

func (sn storedSnapshots) save(ctx context.Context, sessionID int64, b *board.BoardState) error {
	blob, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("serializar o tabuleiro %s da sessão %d: %w", b.ID, sessionID, err)
	}
	if err := sn.q.SaveOpenBoard(ctx, sqlcgen.SaveOpenBoardParams{
		Sessionid: sessionID, Boardid: b.ID, State: string(blob),
		Openseq: b.Seq, Updatedat: dbvalue.NowISO(),
	}); err != nil {
		return fmt.Errorf("gravar o tabuleiro %s da sessão %d: %w", b.ID, sessionID, err)
	}
	return nil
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
