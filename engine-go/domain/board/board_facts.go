package board

import (
	"encoding/json"
	"fmt"

	"t20engine/domain/parts"
)

// OS FATOS DO TABULEIRO. Cada aba tem a sua linha do tempo (ver "fato" no GLOSSARY.md): ela nasce na gênese, que
// é o tabuleiro ao abrir, cresce com o resultado de cada gesto e acaba quando a aba fecha. As linhas do tempo das
// abas e a da sessão se juntam numa só pela ordem em que os fatos foram gravados.

// BoardFact é um fato da linha do tempo de uma aba.
type BoardFact interface {
	FactKind() string
	applyTo(b *BoardState) error
}

// ApplyBoardFact aplica um fato gravado ao tabuleiro.
func ApplyBoardFact(b *BoardState, fact BoardFact) error {
	return fact.applyTo(b)
}

// BoardGenesis é o tabuleiro como ele estava quando a linha do tempo começou: ao abrir a aba, ou na subida do
// servidor, para a aba aberta antes do diário. Leva a POSIÇÃO DA ABA, que mora numa coluna e não no JSON do
// tabuleiro (ver `BoardState.Seq`).
type BoardGenesis struct {
	Board BoardState `json:"board"`
	Seq   int64      `json:"seq"`
}

func (BoardGenesis) FactKind() string { return "board-genesis" }

func (g BoardGenesis) applyTo(b *BoardState) error {
	*b = *DetachedBoard(&g.Board)
	b.Seq = g.Seq
	return nil
}

// BoardResult é o que um gesto mudou no tabuleiro: as partes que mudaram, com o nome do gesto. A regra roda uma
// vez, no gesto; refazer a linha do tempo só atribui (ver `parts.Shape`).
type BoardResult struct {
	Gesture string                     `json:"gesture"`
	Parts   map[string]json.RawMessage `json:"parts"`
}

func (BoardResult) FactKind() string { return "board-result" }

// boardShape é a tabela das partes do tabuleiro; as peças vão só nas que mudaram (`changedTokens`) quando nenhuma
// entra nem sai e a ordem fica, que é a peça que anda.
var boardShape = parts.ShapeOf[BoardState](parts.Rows{List: "tokens", Changed: "changedTokens"})

func (f BoardResult) applyTo(b *BoardState) error {
	if err := boardShape.Apply(b, f.Parts); err != nil {
		return fmt.Errorf("o gesto %s: %w", f.Gesture, err)
	}
	b.FillEmptyTokens()
	return nil
}

// DiffBoard é o fato que leva `before` a `after`; o segundo valor é falso quando nada mudou, e aí não há fato.
//
//	after := board.DetachedBoard(before)
//	board.AddToken(after, token, newID)
//	fact, changed, err := board.DiffBoard("add-token", before, after)
func DiffBoard(gesture string, before, after *BoardState) (BoardResult, bool, error) {
	changed, err := boardShape.Diff(before, after)
	if err != nil || len(changed) == 0 {
		return BoardResult{}, false, err
	}
	return BoardResult{Gesture: gesture, Parts: changed}, true, nil
}

// BoardPortrait é o tabuleiro inteiro no meio da linha do tempo: refazer parte do último retrato em vez da gênese.
// `Closed` é a aba que já tinha fechado quando ele foi tirado — sem isso, o retrato a reabriria.
type BoardPortrait struct {
	Board  BoardState `json:"board"`
	Seq    int64      `json:"seq"`
	Closed bool       `json:"closed,omitempty"`
}

func (BoardPortrait) FactKind() string { return "board-portrait" }

func (p BoardPortrait) applyTo(b *BoardState) error {
	return BoardGenesis{Board: p.Board, Seq: p.Seq}.applyTo(b)
}

// WholeBoardFactKinds são os fatos que trazem a aba inteira: refazer começa no último deles.
var WholeBoardFactKinds = []string{BoardGenesis{}.FactKind(), BoardPortrait{}.FactKind()}

// BoardClosed é a aba que fechou. Ela encerra a linha do tempo: o tabuleiro fica como estava, e nada vem depois.
type BoardClosed struct{}

func (BoardClosed) FactKind() string { return "board-closed" }

func (BoardClosed) applyTo(*BoardState) error { return nil }

// DetachedBoard é uma cópia que não divide NADA com o original, com a posição da aba.
func DetachedBoard(b *BoardState) *BoardState {
	out := parts.Detached(b)
	out.FillEmptyTokens()
	out.Seq = b.Seq
	return out
}

// FillEmptyTokens põe a lista vazia onde não há peça: a coluna grava `[]`, e o `null` mudaria o tabuleiro
// gravado sem ninguém ter mexido nele.
func (b *BoardState) FillEmptyTokens() {
	if b.Tokens == nil {
		b.Tokens = []BoardToken{}
	}
}

// boardFactDecoders lê cada `kind` gravado de volta no tipo dele.
var boardFactDecoders = map[string]func(payload []byte) (BoardFact, error){
	BoardGenesis{}.FactKind():  decodeBoardFact[BoardGenesis],
	BoardPortrait{}.FactKind(): decodeBoardFact[BoardPortrait],
	BoardResult{}.FactKind():   decodeBoardFact[BoardResult],
	BoardClosed{}.FactKind():   decodeBoardFact[BoardClosed],
}

func decodeBoardFact[F BoardFact](payload []byte) (BoardFact, error) {
	var fact F
	if err := json.Unmarshal(payload, &fact); err != nil {
		return nil, err
	}
	return fact, nil
}

// DecodeBoardFact lê um fato gravado.
//
//	fact, err := board.DecodeBoardFact("board-closed", []byte(`{}`))
func DecodeBoardFact(kind string, payload []byte) (BoardFact, error) {
	decode, known := boardFactDecoders[kind]
	if !known {
		return nil, fmt.Errorf("o diário tem um fato de tabuleiro de kind %q, que esta versão não conhece", kind)
	}
	fact, err := decode(payload)
	if err != nil {
		return nil, fmt.Errorf("ler o fato %s (%s): %w", kind, payload, err)
	}
	return fact, nil
}

// ReplayBoard refaz o tabuleiro a partir da linha do tempo da aba, que começa sempre na gênese. `open` é falso
// quando a aba fechou.
func ReplayBoard(timeline []BoardFact) (b *BoardState, open bool, err error) {
	if len(timeline) == 0 {
		return nil, false, fmt.Errorf("a linha do tempo está vazia: ela começa na gênese")
	}
	if _, genesis := timeline[0].(BoardGenesis); !genesis {
		return nil, false, fmt.Errorf("a linha do tempo começa em %s, e tem de começar na gênese (%s)",
			timeline[0].FactKind(), BoardGenesis{}.FactKind())
	}
	b, open = &BoardState{}, true
	for position, fact := range timeline {
		if portrait, whole := fact.(BoardPortrait); whole && portrait.Closed && !open {
			continue
		}
		if !open {
			return nil, false, fmt.Errorf("o fato %d (%s) vem depois de a aba fechar", position+1, fact.FactKind())
		}
		if _, closed := fact.(BoardClosed); closed {
			open = false
			continue
		}
		if err := fact.applyTo(b); err != nil {
			return nil, false, fmt.Errorf("refazer o fato %d (%s): %w", position+1, fact.FactKind(), err)
		}
	}
	return b, open, nil
}
