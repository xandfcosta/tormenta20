package character

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Reads são as leituras da ficha, pelo pool de leitura (ADR 0003 e ADR 0005): quem a alcança (`ReachableSheet`), a ficha
// que a tela desenha (`Sheet`), a que o comando refaz (`RebuiltSheet`), as classes e os poços de um grupo.
type Reads struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
}

func NewReads(gestureTx journal.GestureTx, catalogs *engine.Catalogs) Reads {
	return Reads{gestureTx: gestureTx, catalogs: catalogs}
}

// ReachableSheet é a linha da ficha, se quem pede a alcança: a página, os gestos e o fluxo dela perguntam o mesmo
// que o comando confere, pela mesma regra (`sheet.Reaches`). A ficha que não existe é `app.ErrNotFound`, e a de
// outro, `app.ErrForbidden`.
//
//	row, err := reads.ReachableSheet(ctx, app.Caller{ID: userID}, 7)
func (r Reads) ReachableSheet(ctx context.Context, who app.Caller, characterID int64) (sqlcgen.Character, error) {
	q := r.gestureTx.Queries(ctx)
	row, err := q.GetCharacter(ctx, characterID)
	if errors.Is(err, sql.ErrNoRows) {
		return sqlcgen.Character{}, fmt.Errorf("o personagem %d não existe: %w", characterID, app.ErrNotFound)
	}
	if err != nil {
		return sqlcgen.Character{}, fmt.Errorf("ler o personagem %d: %w", characterID, err)
	}
	if err := reaches(ctx, q, who, row.ID, row.Ownerid, nullableID(row.CampaignId)); err != nil {
		return sqlcgen.Character{}, err
	}
	return row, nil
}

// MastersTheSheet diz se quem pede é o MESTRE da campanha da ficha. É ele quem encanta (p333), seja a ficha de um
// jogador, seja a dele mesmo na mesa que ele mestra. A ficha fora de campanha não tem mestre.
func (r Reads) MastersTheSheet(ctx context.Context, who app.Caller, row sqlcgen.Character) (bool, error) {
	return mastersCampaign(ctx, r.gestureTx.Queries(ctx), who, nullableID(row.CampaignId))
}

// mastersCampaign diz se quem pede é o dono da campanha `campaignID`. Fora de campanha, não há mestre. É a pergunta
// do botão de encantar (`MastersTheSheet`) e a da recusa (`Commands.EnchantItem`), num lugar só.
func mastersCampaign(ctx context.Context, q *sqlcgen.Queries, who app.Caller, campaignID *int64) (bool, error) {
	master, err := masterOf(ctx, q, campaignID)
	return master != 0 && master == who.ID, err
}

// reaches recusa quem não alcança a ficha: nem o dono, nem o mestre da campanha da cópia. O mestre só se lê quando
// quem pede não é o dono.
func reaches(
	ctx context.Context, q *sqlcgen.Queries, who app.Caller, characterID, ownerID int64, campaignID *int64,
) error {
	var master int64
	if ownerID != who.ID {
		var err error
		if master, err = masterOf(ctx, q, campaignID); err != nil {
			return fmt.Errorf("conferir quem alcança a ficha %d: %w", characterID, err)
		}
	}
	if !sheet.Reaches(ownerID, master, who.ID) {
		return fmt.Errorf("a ficha %d não é de quem pede: %w", characterID, app.ErrForbidden)
	}
	return nil
}

// masterOf é o dono da campanha `campaignID`, e zero fora de campanha. A campanha que não existe mais também não
// tem mestre: a ficha é só do dono dela.
func masterOf(ctx context.Context, q *sqlcgen.Queries, campaignID *int64) (int64, error) {
	if campaignID == nil {
		return 0, nil
	}
	campaign, err := q.GetCampaign(ctx, *campaignID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("ler o mestre da campanha %d: %w", *campaignID, err)
	}
	return campaign.Ownerid, nil
}
