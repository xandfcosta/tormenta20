package boards

import (
	"context"

	"t20engine/app"
	"t20engine/domain/board"
	"t20engine/domain/live"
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
// terceiro é escrita só do tabuleiro e mora no `places.go`.

// RemoveFromQueue tira o combatente da fila E desamarra a peça dele.
//
// A PEÇA FICA, e isso é o desenho: o mestre tirou alguém da INICIATIVA, não do
// mapa — o comentário do `removesToken` já diz o contrário para o gesto
// contrário ("tira a peça do tabuleiro, e SÓ do tabuleiro… A linha da
// iniciativa fica"). Os dois verbos são independentes de propósito.
func (g Gestures) RemoveFromQueue(
	ctx context.Context, sessionID int64, entryID string,
) (*live.SessionRuntimeState, error) {
	var out *live.SessionRuntimeState
	err := g.gestureTx.Do(ctx, "tirar da fila e soltar a peça", func(inGesture context.Context) error {
		queue, err := g.sessions.RemoveInitiativeEntry(inGesture, sessionID, entryID)
		if err != nil {
			return err
		}
		if err := g.unbindOrphans(inGesture, sessionID, queue); err != nil {
			return err
		}
		out = queue
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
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
		func(ctx context.Context, emptied *live.SessionRuntimeState) error {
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
	return g.sessions.CommitAttack(ctx, sessionID, who, func(ctx context.Context, tokenID string, damage int) error {
		_, err := g.boards.DamageObject(ctx, sessionID, boardID, tokenID, damage)
		return err
	})
}

// unbindOrphans reconcilia TODAS as abas da sessão contra a fila que vale agora.
//
// Todas, e não a que está na tela: o mestre monta a cripta numa aba enquanto a
// mesa olha a taverna, e a linha que sumiu da fila sumiu para as oito. Varrer só
// a aba do gesto deixaria a mentira nas outras sete — e ela só apareceria quando
// alguém trocasse de aba, longe do gesto que a causou.
//
// A GRAVAÇÃO só acontece para a aba que MUDOU. O `OpenBoards` devolve CÓPIAS,
// então a primeira passada desamarra o clone e não muda nada de verdade — ela
// só responde "esta aba mudaria?". Sem ela, uma linha removida regravaria os
// oito blobs abertos, e sete seriam idênticos ao que já estava no disco.
func (g Gestures) unbindOrphans(
	ctx context.Context, sessionID int64, queue *live.SessionRuntimeState,
) error {
	open, err := g.boards.OpenBoards(ctx, sessionID)
	if err != nil {
		return err
	}
	for _, openBoard := range open {
		if board.UnbindOrphanTokens(openBoard, queue) == 0 {
			continue
		}
		if _, err := g.boards.UnbindTokens(ctx, sessionID, openBoard.ID, queue); err != nil {
			return err
		}
	}
	return nil
}
