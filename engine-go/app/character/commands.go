package character

import (
	"context"
	"database/sql"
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
}

func NewCommands(gestureTx journal.GestureTx, catalogs *engine.Catalogs) Commands {
	return Commands{gestureTx: gestureTx, catalogs: catalogs}
}

// decideOnSheet é o comando da ficha que grava na linha do tempo dela: refaz a ficha pelo pool de leitura, confere
// que quem pede a alcança (`sheet.Reaches`) e entrega a decisão e o agregado a `decide`, que decide sem gravar. Só
// então abre a transação, e grava o que foi decidido. Se a linha do tempo andou entre a decisão e a gravação, a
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
		if err := cmds.reaches(ctx, who, dto); err != nil {
			return err
		}
		decision := sheet.DecideOn(state)
		if err := decide(decision, &dto); err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, what, func(ctx context.Context) error {
			return sheet.RecordDecision(ctx, cmds.gestureTx.Queries(ctx), decision)
		})
	})
	if errors.Is(err, journal.ErrTimelineMoved) {
		return fmt.Errorf("a ficha %d não parou de mudar enquanto o pedido decidia; tente de novo: %w: %w",
			characterID, err, app.ErrRefused)
	}
	return err
}

// reaches recusa quem não alcança a ficha: nem o dono, nem o mestre da campanha da cópia. O dono da campanha se lê
// da campanha, só quando quem pede não é o dono da ficha.
func (cmds Commands) reaches(ctx context.Context, who app.Caller, dto sheet.CharacterDTO) error {
	var campaignOwner int64
	if dto.OwnerID != who.ID && dto.CampaignID.Valid {
		campaign, err := cmds.gestureTx.Queries(ctx).GetCampaign(ctx, dto.CampaignID.Int64)
		// A campanha que não existe mais não tem mestre a alcançar a ficha: resta o dono.
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("ler o mestre da campanha %d da ficha %d: %w", dto.CampaignID.Int64, dto.ID, err)
		}
		campaignOwner = campaign.Ownerid
	}
	if !sheet.Reaches(dto.OwnerID, campaignOwner, who.ID) {
		return fmt.Errorf("a ficha %d não é de quem pede: %w", dto.ID, app.ErrForbidden)
	}
	return nil
}
