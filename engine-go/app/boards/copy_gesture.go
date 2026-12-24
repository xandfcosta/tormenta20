package boards

import (
	"context"
	"fmt"

	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// DUPLICAR E COLAR: a peça do mapa, a linha da fila e o bloco do elenco que ela pedir, tudo no mesmo commit. A cópia
// recusada não deixa um combatente na fila sem peça no mapa, nem um bloco no elenco sem combatente.

// CopyBond é o que a cópia leva junto, traduzido do modo que a cena guardou.
type CopyBond int

const (
	// BondNone é "só a peça": nada é escrito na fila.
	BondNone CopyBond = iota
	// BondShared é "sangrando junto": a cópia aponta para a MESMA linha, então
	// as duas peças dividem PV. Nada é escrito na fila.
	BondShared
	// BondOwnLine é "sozinha": linha nova na fila, com os PV cheios.
	BondOwnLine
	// BondOwnBlock é o "chefe que ganha nome": linha nova E bloco de criatura próprio, para o mestre editar um sem
	// mexer nos outros.
	BondOwnBlock
)

// CloneBlock decide a cópia do bloco de criatura de `row` com o nome `name`, sem gravar, e devolve o id que ela vai
// ter e a gravação. Quem a cumpre é a campanha (`campaign.Commands.CloneNPC`), dona do elenco.
type CloneBlock func(ctx context.Context, row live.InitiativeEntry, name string) (id int64, record func(context.Context) error, err error)

// CopyRequest é um duplicar ou um colar, já resolvido do que veio do pedido.
type CopyRequest struct {
	SessionID int64
	BoardID   string
	Bond      CopyBond
	Template  board.BoardToken
	// Destination só existe no COLAR: o duplicar põe a cópia ao lado sozinho.
	Destination *engine.Square
	// CloneBlock só se usa no `BondOwnBlock`.
	CloneBlock CloneBlock
}

// copiedLine é a linha da fila que a cópia vai apontar, e o que nasce com ela: nada, na linha dividida.
type copiedLine struct {
	line        *live.InitiativeEntry
	joins       []live.SessionFact
	recordBlock func(context.Context) error
}

// Copy duplica ou cola a peça, com a linha da fila e o bloco que ela pedir.
func (g Gestures) Copy(ctx context.Context, req CopyRequest) (*board.BoardState, error) {
	var after *board.BoardState
	_, err := g.sessions.DecideWith(ctx, req.SessionID, events.BoardChanged{SessionID: req.SessionID},
		func(queue *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			copied, err := g.lineForCopy(ctx, queue, req)
			if err != nil {
				return nil, nil, err
			}
			decided, err := g.boards.decideCopy(ctx, req, copied.line)
			if err != nil {
				return nil, nil, err
			}
			after = decided.after
			return copied.joins, func(ctx context.Context) error {
				if copied.recordBlock != nil {
					if err := copied.recordBlock(ctx); err != nil {
						return err
					}
				}
				return g.boards.record(ctx, decided)
			}, nil
		})
	if err != nil {
		return nil, err
	}
	return after, nil
}

// decideCopy decide a peça nova: no quadrado pedido, ou ao lado da original.
func (bs *Store) decideCopy(ctx context.Context, req CopyRequest, line *live.InitiativeEntry) (decidedBoard, error) {
	if to := req.Destination; to != nil {
		return bs.decide(ctx, req.SessionID, req.BoardID, "paste-token", func(b *board.BoardState) error {
			return board.PasteToken(b, req.Template, line, to.X, to.Y, bs.newID)
		})
	}
	return bs.decide(ctx, req.SessionID, req.BoardID, "duplicate-token", func(b *board.BoardState) error {
		return board.DuplicateToken(b, req.Template.ID, line, bs.newID)
	})
}

// lineForCopy decide a linha que a cópia vai apontar — a mesma da original, uma nova, ou nenhuma.
func (g Gestures) lineForCopy(
	ctx context.Context, queue *live.SessionRuntimeState, req CopyRequest,
) (copiedLine, error) {
	if req.Bond == BondNone {
		return copiedLine{}, nil
	}
	row := queueLineOf(queue, req.Template)
	if row == nil {
		return copiedLine{}, fmt.Errorf(
			"%s não é um combatente da fila, e sem PV não há o que dividir nem o que copiar",
			req.Template.Label)
	}
	if req.Bond == BondShared {
		return copiedLine{line: row}, nil
	}
	own := standingCopyOf(*row, g.boards.newID())
	var recordBlock func(context.Context) error
	if req.Bond == BondOwnBlock {
		if row.CreatureID == nil {
			return copiedLine{}, fmt.Errorf("%s não tem bloco de criatura: não há o que copiar", row.Label)
		}
		// O bloco leva o NOME que a linha vai ganhar na fila (`live.JoinQueue`): com o da original, o elenco ficaria com
		// dois "Zumbi", e o olho da linha "Zumbi 2" abriria um bloco de outro nome.
		blockID, record, err := req.CloneBlock(ctx, *row, nextLabelInQueue(queue, row.Label))
		if err != nil {
			return copiedLine{}, err
		}
		own.CreatureID, recordBlock = &blockID, record
	}
	joins, err := live.JoinQueue(queue, own, func() string { return own.ID })
	if err != nil {
		return copiedLine{}, err
	}
	return copiedLine{line: &own, joins: joins, recordBlock: recordBlock}, nil
}

// queueLineOf é a linha da fila por trás de uma peça, ou nulo.
func queueLineOf(queue *live.SessionRuntimeState, token board.BoardToken) *live.InitiativeEntry {
	if token.EntryID == nil {
		return nil
	}
	if i := live.FindEntryIndex(queue, *token.EntryID); i >= 0 {
		return &queue.Initiative[i]
	}
	return nil
}

// standingCopyOf é uma linha igual à do original, de pé.
//
// O PV ATUAL vira o MÁXIMO da nova, e não o que a original tem agora: o segundo zumbi
// chega inteiro, não com os 12 de 130 que o primeiro levou de porrada. As
// CONDIÇÕES ficam para trás pela mesma razão — caído e sangrando são estado de
// combate do primeiro, e o que entra agora entra de pé.
func standingCopyOf(original live.InitiativeEntry, id string) live.InitiativeEntry {
	standing := original
	standing.ID = id
	standing.Conditions = nil
	if original.HpMax != nil {
		current, full := *original.HpMax, *original.HpMax
		standing.HpCurrent, standing.HpMax = &current, &full
	}
	return standing
}

func nextLabelInQueue(queue *live.SessionRuntimeState, label string) string {
	used := make([]string, 0, len(queue.Initiative))
	for i := range queue.Initiative {
		used = append(used, queue.Initiative[i].Label)
	}
	return live.NextInstanceLabelAmong(used, label)
}
