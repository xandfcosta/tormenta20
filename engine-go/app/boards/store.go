package boards

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"t20engine/app"
	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// errNoBoard é a resposta a "mexa no tabuleiro" quando a sessão não tem um. É
// erro e não um tabuleiro vazio de cortesia: vazio desenharia uma grade de 0×0
// na tela, e o mestre acharia que abriu.
var errNoBoard = errors.New("esta sessão não tem tabuleiro aberto")

// openBoardsCeiling — quantos tabuleiros uma sessão pode ter abertos ao mesmo
// tempo.
//
// Existe pelo mesmo motivo do `MaxTokens`: sem teto o estado cresce sem
// limite e TODA leitura e TODA gravação o carregam. Oito frentes é uma cena
// que nenhuma mesa joga.
const openBoardsCeiling = 8

// Store é o tabuleiro vivo de cada sessão: ele mora na tabela open_boards, e se lê e se grava SEMPRE
// no banco (decisão do dono). Aqui morava uma cópia em memória, um mapa por sessão, e ela saiu pela
// razão da cópia da mesa: o gancho de depois do commit a escrevia FORA da trava quando um gesto abria
// a unidade direto, e a cena reaberta do acervo vivia só nela até o primeiro gesto gravá-la.
//
// SEM TRAVA EM MEMÓRIA: o gesto decide sobre a aba refeita da linha do tempo, fora da transação (ADR 0014), e a
// gravação confere que ela não andou desde a decisão (ADR 0015). Dois gestos na mesma aba não se apagam: o que grava
// depois decide de novo sobre o que o primeiro deixou.
type Store struct {
	// bus é por onde as mudanças deste tabuleiro viram notícia.
	bus   *events.Bus
	newID func() string
	// gestureTx abre a transação em que o gesto já decidido se grava. O ACERVO DE LUGARES não mora aqui: ele é da
	// campanha (`campaign.Commands` e `campaign.Reads`), e o encerrar e o reabrir só recebem dele o arquivar e a cena.
	gestureTx journal.GestureTx
	// snapshots é o RETRATO do tabuleiro: por onde a aba se lê, se refaz e se grava.
	snapshots BoardSnapshots
}

func NewStore(gestureTx journal.GestureTx, snapshots BoardSnapshots, newID func() string, bus *events.Bus) *Store {
	return &Store{gestureTx: gestureTx, bus: bus, newID: newID, snapshots: snapshots}
}

// NewID cunha um id de peça ou de marcador, com o mesmo cunho da mesa.
//
// Exposto para o RASCUNHO DE LUGAR (`campaign.Commands.EditPlace`): as mutações dele são as funções PURAS deste
// pacote, e elas recebem o cunho de fora porque o servidor é quem numera — dois clientes duplicando ao mesmo tempo
// não podem inventar o mesmo "Zumbi 3".
//
// Um cunho próprio do rascunho seria uma segunda política de identidade sobre as
// mesmas peças, e elas se encontram: a cena montada lá vai para a mesa.
func (bs *Store) NewID() string { return bs.newID() }

// Get devolve UM tabuleiro da sessão (nil quando não há), lido do banco.
//
// `boardID` vazio significa "a aba padrão", e não "erro": quem entra na
// sessão pela primeira vez ainda não escolheu aba nenhuma, e o que ele vê é o
// primeiro tabuleiro aberto. Um id que não existe devolve NIL em vez de cair no
// padrão — a aba que o mestre fechou tem de sumir da tela de quem estava nela,
// e não virar outra cena em silêncio.
// ELA DEVOLVE ERRO desde a ALE-375, e o nil deixou de significar duas coisas:
// antes, "o banco não respondeu" e "esta sessão não tem tabuleiro" saíam pelo
// mesmo nil — e o segundo é uma resposta plausível, então a mesa abria vazia
// sobre uma falha de leitura. É a mesma mentira que a leitura da FILA contava
// até a ALE-373. O nil que sobra quer dizer uma coisa só: não há aquele
// tabuleiro.
func (bs *Store) Get(ctx context.Context, sessionID int64, boardID string) (*board.BoardState, error) {
	open, err := bs.snapshots.Read(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return FindBoard(open, boardID), nil
}

// OpenBoards devolve os tabuleiros da sessão na ordem de abertura — é o que a
// barra de abas desenha.
//
// Cópias, como o `Get`: quem recebe a lista a redige por papel e a serializa,
// e devolver os ponteiros vivos deixaria o `board.BoardForRole` do chamador
// escrevendo no estado da mesa.
func (bs *Store) OpenBoards(ctx context.Context, sessionID int64) ([]*board.BoardState, error) {
	return bs.snapshots.Read(ctx, sessionID)
}

// DefaultBoardID é o id da aba de quem ainda não escolheu: a mais antiga.
//
// A MAIS ANTIGA e não a última aberta: o mestre abre a taverna sob cortina
// enquanto a mesa olha a cripta, e por "a última" a mesa inteira seria puxada
// para uma cortina sem ninguém pedir. Quem move a mesa de propósito é o FORÇAR,
// que é gesto.
func (bs *Store) DefaultBoardID(ctx context.Context, sessionID int64) (string, error) {
	ids, err := bs.OpenBoardIDs(ctx, sessionID)
	if err != nil || len(ids) == 0 {
		return "", err
	}
	return ids[0], nil
}

// OpenBoardIDs são os ids dos tabuleiros abertos, na ordem das abas, sem ler os tabuleiros: é o que a
// escolha da aba e a aba padrão perguntam, e a pergunta vem a cada gesto e a cada desenho.
func (bs *Store) OpenBoardIDs(ctx context.Context, sessionID int64) ([]string, error) {
	return bs.snapshots.OpenIDs(ctx, sessionID)
}

// FindBoard acha o tabuleiro na lista dos abertos: o do id, ou a aba PADRÃO (a primeira) quando o id
// vem vazio; nil quando não há. Quem já leu a lista escolhe nela, sem ler o banco de novo.
func FindBoard(open []*board.BoardState, boardID string) *board.BoardState {
	if len(open) == 0 {
		return nil
	}
	if boardID == "" {
		return open[0]
	}
	for _, b := range open {
		if b.ID == boardID {
			return b
		}
	}
	return nil
}

// Open abre MAIS UM tabuleiro na sessão e devolve o que nasceu.
//
// Ele ACRESCENTA em vez de substituir: o grupo se separou e a cripta não pode
// custar a taverna. Quem tira uma cena da mesa é o `Close`, que arquiva; abrir
// nunca destrói.
//
// A versão nasce em 1 e não continua a de ninguém: são dois tabuleiros
// diferentes, com dois contadores, e continuar um no outro faria o número
// mentir sobre quantas vezes ESTA cena mudou.
func (bs *Store) Open(ctx context.Context, sessionID int64, place, terrain string) (*board.BoardState, error) {
	return bs.opens(ctx, sessionID, board.NewBoard(bs.newID(), place, terrain))
}

// OpenPlace põe a cena de um lugar guardado numa ABA NOVA, sem tocar no que já está na mesa. É o que "Reabrir"
// faz: as duas cenas ficam abertas, cada uma na sua aba, e não há arquivamento preventivo porque nada é
// substituído. A cena vem do acervo da campanha (`campaign.Reads.StoredScene`), que confere que o lugar é dela.
func (bs *Store) OpenPlace(ctx context.Context, sessionID int64, scene *board.BoardState) (*board.BoardState, error) {
	scene.ID = bs.newID()
	return bs.opens(ctx, sessionID, scene)
}

// opens grava a aba nova, já montada. O teto e o número dela se decidem na gravação (`OpenBoardAtTheEnd`): a abertura
// não decide sobre aba nenhuma, e por isso não há posição a conferir.
func (bs *Store) opens(ctx context.Context, sessionID int64, b *board.BoardState) (*board.BoardState, error) {
	if err := bs.gestureTx.Do(ctx, "abrir um tabuleiro", func(ctx context.Context) error {
		return bs.snapshots.Open(ctx, sessionID, b, openBoardsCeiling)
	}); err != nil {
		return nil, err
	}
	journal.Publish(ctx, bs.bus, events.BoardOpened{SessionID: sessionID})
	return b, nil
}

// decidedBoard é um gesto já decidido sobre uma aba, à espera da gravação: a aba como ele a viu e como a deixou.
type decidedBoard struct {
	sessionID int64
	gesture   string
	on        *RebuiltBoard
	after     *board.BoardState
}

// loadOpen é a aba refeita da linha do tempo, sobre a qual o gesto decide. Recusa quando aquela aba não está aberta
// NESTA sessão: mexer no que não existe é erro de quem chamou, não um tabuleiro criado por acidente.
//
// Quem diz o que está aberto é a lista da sessão, e não a linha do tempo: ela é nomeada só pelo id da aba, e o de
// outra mesa a acharia.
func (bs *Store) loadOpen(ctx context.Context, sessionID int64, boardID string) (*RebuiltBoard, error) {
	ids, err := bs.snapshots.OpenIDs(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if boardID == "" && len(ids) > 0 {
		boardID = ids[0]
	}
	if !slices.Contains(ids, boardID) {
		return nil, errNoBoard
	}
	rebuilt, err := bs.snapshots.Load(ctx, sessionID, boardID)
	if err != nil {
		return nil, err
	}
	// A aba que fechou entre a lista e esta leitura.
	if rebuilt.Closed {
		return nil, errNoBoard
	}
	return rebuilt, nil
}

// decide roda uma mutação pura sobre uma cópia da aba refeita, fora da transação, e devolve o que há para gravar.
func (bs *Store) decide(
	ctx context.Context, sessionID int64, boardID, gesture string, fn func(*board.BoardState) error,
) (decidedBoard, error) {
	on, err := bs.loadOpen(ctx, sessionID, boardID)
	if err != nil {
		return decidedBoard{}, err
	}
	after := board.DetachedBoard(on.Board)
	if err := fn(after); err != nil {
		return decidedBoard{}, err
	}
	return decidedBoard{sessionID: sessionID, gesture: gesture, on: on, after: after}, nil
}

// decideOnEach é o `decide` em TODAS as abas da sessão, e devolve só as que `fn` diz ter mudado: o mestre monta a
// cripta numa aba enquanto a mesa olha a taverna, e o que mudou fora do mapa mudou para as duas.
func (bs *Store) decideOnEach(
	ctx context.Context, sessionID int64, gesture string, fn func(*board.BoardState) (changed bool),
) ([]decidedBoard, error) {
	ids, err := bs.snapshots.OpenIDs(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	var all []decidedBoard
	for _, id := range ids {
		var changed bool
		decided, err := bs.decide(ctx, sessionID, id, gesture, func(b *board.BoardState) error {
			changed = fn(b)
			return nil
		})
		if errors.Is(err, errNoBoard) {
			continue // fechou no meio: não há o que mudar nela
		}
		if err != nil {
			return nil, err
		}
		if changed {
			all = append(all, decided)
		}
	}
	return all, nil
}

// record grava as abas decididas, dentro da transação de quem chama. A que andou desde a decisão recusa com
// `journal.ErrTimelineMoved`, e quem decidiu decide de novo.
func (bs *Store) record(ctx context.Context, all ...decidedBoard) error {
	for _, d := range all {
		if err := bs.snapshots.Record(ctx, d.sessionID, d.gesture, d.on, d.after); err != nil {
			return err
		}
	}
	return nil
}

// apply é o gesto que só mexe no tabuleiro: decide, grava e avisa. O que também olha ou muda a fila é do `Gestures`.
//
// A MUTAÇÃO PODE RODAR MAIS DE UMA VEZ, se outro gesto gravar na aba entre a decisão e a gravação: ela é pura sobre a
// cópia que recebe, e o que devolver por variável é o da última vez.
func (bs *Store) apply(
	ctx context.Context, sessionID int64, boardID, gesture string, fn func(*board.BoardState) error,
) (*board.BoardState, error) {
	var after *board.BoardState
	err := bs.recordDecided(ctx, sessionID, events.BoardChanged{SessionID: sessionID}, func() (session.Beside, error) {
		decided, err := bs.decide(ctx, sessionID, boardID, gesture, fn)
		after = decided.after
		return bs.beside(decided), err
	})
	if err != nil {
		return nil, err
	}
	return after, nil
}

// recordDecided leva um gesto do tabuleiro da decisão ao aviso: `decide` decide fora da transação e devolve a gravação,
// que ganha uma transação só para ela; se a linha do tempo andou no meio, decide de novo; e o evento sai depois do
// commit. Gravação NULA é "não havia o que fazer": não grava, não avisa e não é erro.
func (bs *Store) recordDecided(
	ctx context.Context, sessionID int64, ev events.Event, decide func() (session.Beside, error),
) error {
	recorded := false
	err := app.DecideUntilRecorded(fmt.Sprintf("o tabuleiro da sessão %d", sessionID), func() error {
		record, err := decide()
		if err != nil || record == nil {
			return err
		}
		if err := bs.gestureTx.Do(ctx, "gravar o tabuleiro", record); err != nil {
			return err
		}
		recorded = true
		return nil
	})
	if err != nil || !recorded {
		return err
	}
	journal.Publish(ctx, bs.bus, ev)
	return nil
}

// board.AddToken põe a peça no tabuleiro, NA CASA que ela traz. A posição é sempre
// declarada: o gesto de criar peça POSICIONA — o modo liga, o clique numa casa
// diz onde, e a coordenada viaja no caminho.
func (bs *Store) AddToken(ctx context.Context, sessionID int64, boardID string, t board.BoardToken) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "add-token", func(b *board.BoardState) error {
		return board.AddToken(b, t, bs.newID)
	})
}

func (bs *Store) UpdateToken(ctx context.Context, sessionID int64, boardID, tokenID string, patch board.TokenPatch) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "update-token", func(b *board.BoardState) error { return board.UpdateToken(b, tokenID, patch) })
}

// ClearStroke é a BORRACHA: tira todo terreno do segmento inteiro, numa gravação só.
//
// UMA transação para o traço e não uma por casa, e a diferença não é desempenho:
// `apply` sobe a versão do tabuleiro e publica para a mesa. Uma gravação por casa
// faria a mesa receber dez quadros para um gesto só, e cada um deles com metade
// do traço desenhada.
func (bs *Store) ClearStroke(ctx context.Context, sessionID int64, boardID string, trait []engine.Square) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "clear-stroke", func(b *board.BoardState) error {
		for _, square := range trait {
			board.ClearSquare(b, square)
		}
		return nil
	})
}

// board.ReturnToken desfaz o último pouso.
func (bs *Store) ReturnToken(ctx context.Context, sessionID int64, boardID, tokenID string) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "return-token", func(b *board.BoardState) error { return board.ReturnToken(b, tokenID) })
}

func (bs *Store) UpdateMarker(ctx context.Context, sessionID int64, boardID, markerID string, patch board.MarkerPatch) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "update-marker", func(b *board.BoardState) error { return board.UpdateMarker(b, markerID, patch) })
}

// PaintStroke pinta o segmento inteiro numa gravação só — ver `ClearStroke`.
func (bs *Store) PaintStroke(
	ctx context.Context, sessionID int64, boardID string, trait []engine.Square, species board.TerrainKind, on bool,
) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "paint-stroke", func(b *board.BoardState) error {
		for _, square := range trait {
			board.PaintTerrain(b, square, species, on)
		}
		return nil
	})
}

// CancelMove tira a proposta de movimento da mesa. O orçamento não entra: ele já está na peça, que mede a ficha ao
// entrar no mapa e de novo quando ela muda (`RemeasureCharacter`).
func (bs *Store) CancelMove(ctx context.Context, sessionID int64, boardID string, by board.Mover) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "cancel-move", func(b *board.BoardState) error { return board.CancelMove(b, by) })
}

// SetCurtain fecha ou abre a CORTINA. Devolve `changed` falso quando o estado
// já era o pedido: fechar cortina fechada não é erro — dois cliques no telefone
// do mestre, ou duas abas abertas — mas também não é mutação, e publicar quadro
// por não-mudança acorda a mesa inteira à toa.
//
// A cortina é POR TABULEIRO porque `Curtained` é campo do `board.BoardState`: o
// mestre monta a taverna com a cortina fechada enquanto a mesa olha a cripta.
func (bs *Store) SetCurtain(ctx context.Context, sessionID int64, boardID string, closed bool) (*board.BoardState, bool, error) {
	var changed bool
	b, err := bs.apply(ctx, sessionID, boardID, "set-curtain", func(b *board.BoardState) error {
		changed = b.Curtained != closed
		if !changed {
			return nil
		}
		b.Curtained = closed
		// `Version` significa "o tabuleiro mudou", e fechar a cortina é uma
		// mudança: toda mutação aceita neste arquivo sobe o contador, e uma que não
		// subisse faria o número mentir para quem o lê — o descarte de quadro
		// atrasado do hub e o `commitMove`, que recusa confirmar sobre um tabuleiro
		// que mudou desde a proposta.
		//
		// Não é o bump que faz a cortina CHEGAR: o `EmitOrdered` descarta com `Seq <
		// lastSeq`, estritamente menor, então versão repetida PASSA. O contador é o
		// que mantém o número honesto.
		b.Version++
		return nil
	})
	return b, changed, err
}

// board.MoveGroup desloca as peças marcadas pelo mesmo delta.
//
// Uma transação para o grupo inteiro, pelo mesmo motivo do `PaintStroke`: o
// gesto é UM, e uma gravação por peça faria a mesa ver a horda chegar pela
// metade.
func (bs *Store) MoveGroup(
	ctx context.Context, sessionID int64, boardID string, ids []string, dx, dy int,
) (*board.BoardState, error) {
	return bs.apply(ctx, sessionID, boardID, "move-group", func(b *board.BoardState) error {
		return board.MoveGroup(b, ids, dx, dy)
	})
}
