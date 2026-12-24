package boards

import (
	"context"

	"t20engine/app"
	"t20engine/app/session"
	"t20engine/domain/board"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// O VÍNCULO MORTO: quando a linha da fila some, a peça FICA e o ponteiro SAI
// (ALE-377).
//
// Uma peça apontando para uma linha que não existe mais mente de um jeito
// silencioso. Medido: ela continua se anunciando como combatente, com o botão
// "Atacar Fulano" no menu, e o gesto responde 200 sem fazer nada nem recusar.
//
// Eram TRÊS caminhos deixando o mesmo estado — tirar da fila, reiniciar o
// combate, e reabrir um lugar do acervo noutra sessão. Os dois primeiros moram
// aqui porque escrevem nos DOIS donos de dado e precisam da transação; o
// terceiro não deixa mais vínculo: a cena entra no acervo já sem vínculo (`campaign.Commands.ArchivePlace`).

// RemoveFromQueue tira o combatente da fila E desamarra a peça dele.
//
// A PEÇA FICA, e isso é o desenho: o mestre tirou alguém da INICIATIVA, não do
// mapa — o comentário do `removesToken` já diz o contrário para o gesto
// contrário ("tira a peça do tabuleiro, e SÓ do tabuleiro… A linha da
// iniciativa fica"). Os dois verbos são independentes de propósito.
func (g Gestures) RemoveFromQueue(
	ctx context.Context, sessionID int64, entryID string,
) (*live.SessionRuntimeState, error) {
	return g.sessions.DecideWith(ctx, sessionID, events.CombatantLeft{SessionID: sessionID, EntryID: entryID},
		func(queue *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
			facts, err := live.LeaveQueue(queue, entryID)
			if err != nil {
				return nil, nil, err
			}
			left := live.DetachedState(queue)
			if err := live.AppliedTo(left)(facts, nil); err != nil {
				return nil, nil, err
			}
			unbind, err := g.unbindOrphans(ctx, sessionID, left)
			return facts, unbind, err
		})
}

// RestartCombat esvazia a fila e desamarra TODAS as peças do mapa.
//
// "Reiniciar o combate" promete na tela que *"a partida CONTINUA no ar"*: o
// mestre reiniciou o COMBATE e não a CENA, então o mapa que ele montou fica de
// pé — peças, terreno e posições (decisão do dono, ALE-377). O que não fica é o
// vínculo, porque a fila que ele apontava deixou de existir inteira.
func (g Gestures) RestartCombat(
	ctx context.Context, who app.Caller, campaignID, sessionID int64,
) (*live.SessionRuntimeState, error) {
	if _, err := g.access.GM(ctx, who, campaignID, sessionID); err != nil {
		return nil, err
	}
	return g.sessions.RestartCombat(ctx, sessionID,
		func(emptied *live.SessionRuntimeState) (session.Beside, error) {
			return g.unbindOrphans(ctx, sessionID, emptied)
		})
}

// ConfirmAttack é o ✓ do mestre: o golpe na mesa pousa (`session.Store.CommitAttack`), e o que foi numa PEÇA DE CENÁRIO
// (p239) tira o PV dela no tabuleiro `boardID`, no mesmo commit.
//
//	after, err := gestures.ConfirmAttack(ctx, 9, "cripta", live.Attacker{UserID: gm, Role: "gm"})
func (g Gestures) ConfirmAttack(
	ctx context.Context, sessionID int64, boardID string, who live.Attacker,
) (*live.SessionRuntimeState, error) {
	return g.sessions.CommitAttack(ctx, sessionID, who, func(tokenID string, damage int) (session.Beside, error) {
		decided, err := g.boards.decide(ctx, sessionID, boardID, "damage-object", func(b *board.BoardState) error {
			return board.DamageObject(b, tokenID, damage)
		})
		return g.boards.beside(decided), err
	})
}

// unbindOrphans reconcilia TODAS as abas da sessão contra a fila que vale agora.
//
// Todas, e não a que está na tela: o mestre monta a cripta numa aba enquanto a
// mesa olha a taverna, e a linha que sumiu da fila sumiu para as oito. Varrer só
// a aba do gesto deixaria a mentira nas outras sete — e ela só apareceria quando
// alguém trocasse de aba, longe do gesto que a causou.
//
// Só a aba que MUDOU se grava: as outras sete são idênticas ao que já está no disco.
func (g Gestures) unbindOrphans(
	ctx context.Context, sessionID int64, queue *live.SessionRuntimeState,
) (session.Beside, error) {
	changed, err := g.boards.decideOnEach(ctx, sessionID, "unbind-tokens", func(b *board.BoardState) bool {
		return board.UnbindOrphanTokens(b, queue) > 0
	})
	return g.boards.beside(changed...), err
}
