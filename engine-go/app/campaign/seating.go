package campaign

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"t20engine/domain/sheet"

	"t20engine/app"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// AS RECUSAS DE SENTAR À MESA, e elas são EXPORTADAS.
//
// Era o contrário: os sentinelas moravam no `serve/api` e a cena não podia
// lê-los — ler um erro do hospedeiro é alcançar o hospedeiro —, então o
// adaptador os traduzia num enum que a cena declarava só para isso. Com as
// recusas aqui, no `app/`, quem está ACIMA pode lê-las: a tradução do meio
// deixou de existir (ALE-348).
//
// Cada uma embrulha a recusa GENÉRICA do grupo, e as duas camadas servem a
// leitores diferentes: o transporte pergunta "que número é este?" pela
// genérica, e a tela pergunta "que frase eu mostro?" pela específica.
var (
	// ErrNoSuchCampaign é a mesa que não existe.
	ErrNoSuchCampaign = fmt.Errorf("campanha não existe: %w", app.ErrNotFound)
	// ErrNeedsInvite é a mesa fechada: sem o token EXATO ninguém que não seja o
	// dono senta.
	ErrNeedsInvite = fmt.Errorf("convite válido é obrigatório: %w", app.ErrForbidden)
	// ErrNotYourHero junta "o personagem não existe" e "o personagem é de outra
	// pessoa", e a junção é DELIBERADA: distinguir diria a um estranho se um id
	// de personagem existe, e ele não deveria conseguir sondar isso.
	ErrNotYourHero = fmt.Errorf("o herói não é seu: %w", app.ErrForbidden)
	// ErrAlreadyHasHero é quem já tem um herói nesta mesa.
	ErrAlreadyHasHero = fmt.Errorf("já tem personagem nesta campanha: %w", app.ErrRefused)
	// ErrHeroAlreadyThere é o herói que já foi copiado para esta mesa — inclusive
	// quando quem descobre isso é o índice único da cópia, porque o pedido perdeu a
	// corrida para um simultâneo.
	ErrHeroAlreadyThere = fmt.Errorf("personagem já está na campanha: %w", app.ErrRefused)
)

// SENTAR alguém à mesa: as travas, a cópia e o membro.

// Seat aplica as travas e faz o instantâneo: a cópia do personagem, o fato dela (`sheet.CharacterCopied`) e o
// membro (`CharacterSeated`) num commit só. Em duas escritas separadas, um membro que falhasse deixaria a cópia
// ÓRFÃ, e a deduplicação passaria a responder "já está na mesa" para sempre, sem membro nenhum que se pudesse
// remover (ALE-156).
//
// As travas vêm ANTES da transação, que só grava (ADR 0014), e o pedido simultâneo passa por elas junto com o
// primeiro. O do mesmo herói, quem recusa é o índice único da cópia (`idx_characters_one_copy_per_campaign`): o
// segundo INSERT falha, e a falha vira `ErrHeroAlreadyThere`. O de OUTRO herói da mesma pessoa — "um herói por
// pessoa" junta duas tabelas, e nenhum índice o diz — chega à gravação com a linha do tempo da campanha andada
// pelo `CharacterSeated` do primeiro, e decide de novo: na segunda vez, a trava responde `ErrAlreadyHasHero`
// (ADR 0015).
//
// A ORDEM importa: campanha, depois convite, depois personagem. Checar o
// personagem antes do convite diria a um estranho se um id de personagem existe
// — informação que ele não deveria conseguir sondar sem estar convidado. O dono e
// o convite que vale vêm da campanha REFEITA da linha do tempo.
//
// NÃO recebe `app.Caller`: quem senta senta com o PRÓPRIO herói, e é isso que a
// trava do dono do personagem confere. Um administrador não senta pela cara —
// ele precisaria de um herói dele na mesa como qualquer um.
func (cmds Commands) Seat(
	ctx context.Context, requester, campaignID, heroID int64, invite string,
) error {
	var copyID int64
	err := journal.RetryWhenTimelineMoved(func() error {
		campaign, err := cmds.seatingRefusal(ctx, requester, campaignID, heroID, invite)
		if err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, "sentar à mesa", func(ctx context.Context) error {
			q := cmds.gestureTx.Queries(ctx)
			conn := cmds.gestureTx.Conn(ctx)
			var err error
			if copyID, err = cloneCharacterTx(ctx, conn, heroID, campaignID); db.IsUniqueViolation(err) {
				return ErrHeroAlreadyThere
			} else if err != nil {
				return err
			}
			if err := sheet.RecordCopy(ctx, q, copyID); err != nil {
				return err
			}
			memberID, err := db.CampaignRows.NextID(ctx, conn, "campaign_members")
			if err != nil {
				return err
			}
			return recordCampaignFacts(ctx, q, campaign, CharacterSeated{ID: memberID, CharacterID: copyID})
		})
	})
	if err = refusedWhenItKeptMoving(campaignID, err); err != nil {
		return err
	}
	journal.AfterCommit(ctx, func() { cmds.bus.Publish(events.MemberSeated{CampaignID: campaignID, CharacterID: copyID}) })
	return nil
}

// seatingRefusal são as travas de sentar, lidas antes da transação, na ordem que o `Seat` explica. Devolve a
// campanha refeita sobre a qual elas decidiram, para a gravação conferir que ela não andou.
func (cmds Commands) seatingRefusal(
	ctx context.Context, requester, campaignID, heroID int64, invite string,
) (*CampaignState, error) {
	q := cmds.gestureTx.Queries(ctx)
	if _, err := q.GetCampaign(ctx, campaignID); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoSuchCampaign
	} else if err != nil {
		return nil, fmt.Errorf("carregar a campanha %d: %w", campaignID, err)
	}
	state, err := campaignRecorder.Load(ctx, q, campaignID)
	if err != nil {
		return nil, err
	}
	c, err := state.campaign()
	if err != nil {
		return nil, err
	}
	// O dono entra sem convite; qualquer outra pessoa precisa do token EXATO.
	if c.Ownerid != requester {
		if !c.Invitetoken.Valid || invite == "" || invite != c.Invitetoken.String {
			return nil, ErrNeedsInvite
		}
	}

	owner, err := q.GetCharacterOwner(ctx, heroID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && owner != requester) {
		return nil, ErrNotYourHero
	}
	if err != nil {
		return nil, fmt.Errorf("ler o dono do personagem %d: %w", heroID, err)
	}

	// AS DUAS TRAVAS ABAIXO JÁ FALHARAM ABERTAS uma vez: o erro era descartado
	// com `_`, e erro de banco virava `false`, que significa "pode entrar".
	// Checagem de autorização ou de unicidade NUNCA descarta erro: na dúvida,
	// NEGA.
	hasHero, err := q.HasPlayerPc(ctx, sqlcgen.HasPlayerPcParams{Campaignid: campaignID, Ownerid: requester})
	if err != nil {
		return nil, fmt.Errorf("conferir se %d já tem herói na campanha %d: %w", requester, campaignID, err)
	}
	if hasHero {
		return nil, ErrAlreadyHasHero
	}

	// Modelo de INSTANTÂNEO: o personagem do elenco é um molde, e a mesa guarda
	// uma CÓPIA dele. A deduplicação é por "este molde já foi copiado aqui" e
	// não por participação do molde — o molde nunca é membro.
	hasCopy, err := cmds.hasCopyOf(ctx, cmds.gestureTx.Conn(ctx), heroID, campaignID)
	if err != nil {
		return nil, fmt.Errorf("conferir a cópia de %d na campanha %d: %w", heroID, campaignID, err)
	}
	if hasCopy {
		return nil, ErrHeroAlreadyThere
	}
	return state, nil
}

// hasCopyOf diz se este molde já foi copiado para esta mesa.
func (cmds Commands) hasCopyOf(ctx context.Context, q sqlcgen.DBTX, heroID, campaignID int64) (bool, error) {
	var exists bool
	err := q.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM characters WHERE sourceCharacterId = ? AND campaignId = ?)`,
		heroID, campaignID).Scan(&exists)
	return exists, err
}
