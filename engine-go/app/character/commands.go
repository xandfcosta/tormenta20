package character

import (
	"context"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// Commands são os comandos da ficha: cada um é o caso de uso de um gesto da tela (ADR 0017). Ele confere quem pede,
// refaz a ficha, entrega a decisão às regras do `domain/sheet` e grava o que elas decidiram, numa transação que só
// grava (ADR 0014). Os gestos que ainda passam pela borda da rota moram no `Plays`, e vêm para cá família a família.
type Commands struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
	// sheetChanged avisa quem olha a ficha que ela mudou (ADR 0002). Ele vem de quem monta, porque quem escuta
	// mora acima desta camada: as mesas ao vivo, a ficha solta aberta, as peças que se remedem.
	sheetChanged func(ctx context.Context, characterID int64)
}

func NewCommands(
	gestureTx journal.GestureTx, catalogs *engine.Catalogs, sheetChanged func(context.Context, int64),
) Commands {
	return Commands{gestureTx: gestureTx, catalogs: catalogs, sheetChanged: sheetChanged}
}

// decideOnSheet é o comando da ficha que grava na linha do tempo dela: refaz a ficha pelo pool de leitura, confere
// que quem pede a alcança (`sheet.Reaches`) e entrega a decisão e o agregado a `decide`, que decide sem gravar. Só
// então abre a transação, grava o que foi decidido e avisa que a ficha mudou, depois do commit. Se a linha do tempo andou entre a decisão e a gravação, a
// decisão foi sobre uma ficha que não existe mais, e tudo se refaz (`RetryWhenTimelineMoved`); esgotadas as
// tentativas, a recusa é da regra, e quem pede tenta de novo.
//
// `what` é o nome do gesto, que entra na mensagem da transação que falha.
func (cmds Commands) decideOnSheet(
	ctx context.Context, who app.Caller, characterID int64, what string,
	decide func(decision *sheet.Decision, dto *sheet.CharacterDTO) error,
) error {
	err := journal.RetryWhenTimelineMoved(func() error {
		state, dto, err := sheet.Rebuilt(ctx, cmds.gestureTx.Queries(ctx), cmds.catalogs, characterID)
		if errors.Is(err, journal.ErrNoTimeline) {
			return fmt.Errorf("o personagem %d não existe: %w", characterID, app.ErrNotFound)
		}
		if err != nil {
			return err
		}
		if err := reaches(ctx, cmds.gestureTx.Queries(ctx), who, dto.ID, dto.OwnerID, dto.CampaignID); err != nil {
			return err
		}
		decision := sheet.DecideOn(state)
		if err := decide(decision, &dto); err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, what, func(ctx context.Context) error {
			if err := sheet.RecordDecision(ctx, cmds.gestureTx.Queries(ctx), decision); err != nil {
				return err
			}
			// Dentro do gesto, o aviso espera o commit; o gesto desfeito não avisa.
			cmds.sheetChanged(ctx, characterID)
			return nil
		})
	})
	if errors.Is(err, journal.ErrTimelineMoved) {
		return fmt.Errorf("a ficha %d não parou de mudar enquanto o pedido decidia; tente de novo: %w: %w",
			characterID, err, app.ErrRefused)
	}
	return err
}
