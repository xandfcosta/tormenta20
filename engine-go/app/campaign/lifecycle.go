package campaign

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"t20engine/infra/events"
	"t20engine/infra/journal"

	"t20engine/app"
	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/secret"
)

// O CICLO DE VIDA de uma campanha: abrir, renomear, cunhar o link de convite,
// abrir a próxima sessão e APAGAR.
//
// Cada método faz a mesma sequência, e é ela que define a camada: AUTORIZA,
// decide, grava. A trava é a MESMA do ciclo da sessão (`session.Access`), e não
// uma segunda — ver o `doc.go` do pacote.
//
// Irmão do `session.Lifecycle` de propósito, e com os mesmos verbos: uma
// campanha e uma sessão são coisas diferentes com o mesmo formato de gesto, e
// dois nomes para isso fariam quem lê procurar a diferença onde não há.

// SessionsForgotten é o que apagar uma CAMPANHA precisa do ciclo da sessão, e é
// UM método: tirar da memória o que uma sessão que deixou de existir deixou.
//
// Aqui moravam os dois stores — o da fila e o do tabuleiro —, e eles existiam
// para as DUAS linhas que este pacote escrevia à mão. Pedir o gesto em vez dos
// objetos fez a sequência morar num lugar só e tirou a dependência deste pacote
// em `app/boards`, que era de uma chamada (ALE-377).
type SessionsForgotten interface {
	ForgetSession(sessionID int64)
}

// CampaignsOwnedBy são as campanhas que a conta mestra: o que apagar a conta passa adiante.
func (reads Reads) CampaignsOwnedBy(ctx context.Context, owner int64) ([]int64, error) {
	ids, err := reads.gestureTx.Queries(ctx).ListCampaignIDsOwnedBy(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("listar as campanhas da conta %d: %w", owner, err)
	}
	return ids, nil
}

// HandOverCampaigns passa as campanhas para outro dono, gravando a passagem na linha do tempo de cada uma. Roda
// DENTRO do comando de quem chama — apagar a conta marca a conta e passa as campanhas numa transação só, porque
// meia exclusão deixaria campanhas com um dono que não entra mais. Quais campanhas é decidido antes, por quem
// chama (`Reads.CampaignsOwnedBy`): a transação só grava.
func (cmds Commands) HandOverCampaigns(ctx context.Context, campaignIDs []int64, toOwner int64) error {
	return cmds.gestureTx.Do(ctx, "passar as campanhas", func(ctx context.Context) error {
		q := cmds.gestureTx.Queries(ctx)
		for _, id := range campaignIDs {
			if err := recordCampaignFactsWithoutReading(ctx, q, id, CampaignHandedOver{OwnerID: toOwner}); err != nil {
				return fmt.Errorf("passar a campanha %d para %d: %w", id, toOwner, err)
			}
			journal.Publish(ctx, cmds.bus, events.CampaignHandedOver{CampaignID: id})
		}
		return nil
	})
}

// Open abre uma campanha, e ela nasce COM link de convite, num comando só: a linha, o convite e o fato que a
// abre (`CampaignOpened`), que leva a campanha inteira lida de volta. Sem o convite, a campanha não aceitaria
// ninguém: o `Seat` recusa a que não tem token.
//
// O token é cunhado aqui, e não num `DEFAULT` da coluna, porque é aleatório de verdade (`crypto/rand`), e o SQLite
// não tem de onde tirá-lo. Abrir não AUTORIZA nada: quem está autenticado abre a própria.
func (cmds Commands) Open(
	ctx context.Context, owner int64, name, description string,
) (int64, error) {
	token, err := secret.Token()
	if err != nil {
		return 0, err
	}
	var id int64
	err = cmds.gestureTx.Do(ctx, "abrir a campanha", func(ctx context.Context) error {
		q := cmds.gestureTx.Queries(ctx)
		now := dbvalue.NowISO()
		c, err := q.CreateCampaign(ctx, sqlcgen.CreateCampaignParams{
			Ownerid: owner, Name: name, Description: textOrNull(description), Createdat: now, Updatedat: now,
		})
		if err != nil {
			return fmt.Errorf("abrir a campanha %q de %d: %w", name, owner, err)
		}
		if _, err := q.SetInviteToken(ctx, sqlcgen.SetInviteTokenParams{
			InviteToken: sql.NullString{String: token, Valid: true}, UpdatedAt: now, ID: c.ID,
		}); err != nil {
			return fmt.Errorf("cunhar o convite da campanha %d: %w", c.ID, err)
		}
		id = c.ID
		return recordOpened(ctx, q, c.ID)
	})
	return id, err
}

// Rename grava o nome e a descrição; a descrição vazia é a campanha sem descrição.
func (cmds Commands) Rename(
	ctx context.Context, who app.Caller, campaignID int64, name, description string,
) error {
	var text *string
	if t := textOrNull(description); t.Valid {
		text = &t.String
	}
	return cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		return cmds.gestureTx.Do(ctx, "renomear a campanha", func(ctx context.Context) error {
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign,
				CampaignRenamed{Name: name, Description: text})
		})
	})
}

// RotateInvite cunha um link novo e INVALIDA o anterior.
//
// É o mesmo comando para duas coisas, e é por isso que ele tem um nome só: a campanha antiga que nunca teve link, e
// o mestre que quer cortar quem já tem o link na mão. Cunhar link é DAR ACESSO à campanha, então a trava é a do
// dono e não a de membro.
func (cmds Commands) RotateInvite(
	ctx context.Context, who app.Caller, campaignID int64,
) (string, error) {
	var token string
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) (err error) {
		if token, err = secret.Token(); err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, "cunhar o convite", func(ctx context.Context) error {
			return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaign, InviteRotated{Token: token})
		})
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// Invite é o link de uma mesa, ou "" quando ela não tem um.
//
// Vazio é estado NORMAL e não erro — campanhas antigas nasceram sem link, e o
// que a tela faz com isso é oferecer o botão de gerar.
func (reads Reads) Invite(ctx context.Context, campaignID int64) string {
	c, err := reads.gestureTx.Queries(ctx).GetCampaign(ctx, campaignID)
	if err != nil || !c.Invitetoken.Valid {
		return ""
	}
	return c.Invitetoken.String
}

// textOrNull traduz o vazio da tela para o NULO do banco.
//
// Os dois querem dizer "sem descrição", e a diferença importa numa direção só:
// gravar string vazia faria a coluna distinguir "não escreveu" de "apagou o que
// tinha", e a tela não oferece essa diferença a ninguém.
func textOrNull(text string) sql.NullString {
	if t := strings.TrimSpace(text); t != "" {
		return sql.NullString{String: t, Valid: true}
	}
	return sql.NullString{}
}

// Delete apaga a campanha, e ESQUECE o estado em memória das sessões dela.
//
// # A ordem É o comando
//
// Apagar a campanha leva as sessões por CASCATA (e a linha do tempo dela junto), e depois disso não há mais como
// perguntar quais eram. Por isso a lista sai ANTES de apagar, com a trava, fora da transação, que só confere a
// posição vista e apaga (ADR 0014 e 0015: a campanha passada a outro dono no meio faz a decisão se refazer, e quem
// a passou adiante ouve a recusa do dono); e o esquecimento vem DEPOIS do commit, para a campanha que não chegou a
// sair não perder o que as sessões dela deixaram em memória (a numeração dos quadros, a lente, a aba escolhida). A
// sessão aberta entre a lista e o apagar sai pela cascata sem ser esquecida, porque abrir sessão não move a
// posição da campanha: é o risco que a decisão aceitou. O `TestDeletingACampaignForgetsItsSessionsFirst` prende a
// ordem.
//
// Os personagens NÃO saem com ela: cada cópia é do jogador, e a campanha só a vincula. Elas se soltam na mesma transação,
// antes do apagar, porque a chave estrangeira levaria as que ficassem. A ficha que mudou desde a decisão refaz tudo.
func (cmds Commands) Delete(ctx context.Context, who app.Caller, campaignID int64) error {
	var sessions, copies []int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		listed, err := cmds.gestureTx.Queries(ctx).ListSessions(ctx, campaignID)
		if err != nil {
			return fmt.Errorf("listar as sessões da campanha %d antes de apagar: %w", campaignID, err)
		}
		sessions = make([]int64, 0, len(listed))
		for _, sess := range listed {
			sessions = append(sessions, sess.ID)
		}
		var leaving []*character.OpenedSheet
		if copies, leaving, err = cmds.copiesLeaving(ctx, campaignID); err != nil {
			return err
		}
		return cmds.gestureTx.Do(ctx, "apagar a campanha", func(ctx context.Context) error {
			q := cmds.gestureTx.Queries(ctx)
			if err := campaignRecorder.ConfirmUnmoved(ctx, q, campaign); err != nil {
				return err
			}
			for i, opened := range leaving {
				if err := character.RecordDecision(ctx, q, opened); err != nil {
					return fmt.Errorf("soltar a ficha %d da campanha %d: %w", copies[i], campaignID, err)
				}
			}
			if err := q.DeleteCampaign(ctx, campaignID); err != nil {
				return fmt.Errorf("apagar a campanha %d: %w", campaignID, err)
			}
			return nil
		})
	})
	if err != nil {
		return err
	}
	for _, sessionID := range sessions {
		cmds.sessions.ForgetSession(sessionID)
	}
	// Quem acordar lê a ausência. As sessões saíram pela cascata, e cada uma avisa.
	for _, sessionID := range sessions {
		journal.Publish(ctx, cmds.bus, events.SessionDeleted{SessionID: sessionID})
	}
	for _, characterID := range copies {
		journal.Publish(ctx, cmds.bus, events.CharacterChanged{CharacterID: characterID})
	}
	journal.Publish(ctx, cmds.bus, events.CampaignDeleted{CampaignID: campaignID})
	return nil
}

// copiesLeaving são as cópias que jogam na campanha, e cada uma já decidida a sair dela, na mesma ordem.
func (cmds Commands) copiesLeaving(ctx context.Context, campaignID int64) ([]int64, []*character.OpenedSheet, error) {
	copies, err := copiesIn(ctx, cmds.gestureTx.Conn(ctx), campaignID)
	if err != nil {
		return nil, nil, fmt.Errorf("listar as fichas da campanha %d antes de apagar: %w", campaignID, err)
	}
	leaving := make([]*character.OpenedSheet, 0, len(copies))
	for _, characterID := range copies {
		opened, err := character.DecideOnLeavingCampaign(ctx, cmds.gestureTx.Queries(ctx), characterID)
		if err != nil {
			return nil, nil, fmt.Errorf("soltar a ficha %d da campanha %d: %w", characterID, campaignID, err)
		}
		leaving = append(leaving, opened)
	}
	return copies, leaving, nil
}

// copiesIn são os ids das cópias que jogam na campanha, de qualquer dono. À mão, como o `hasCopyOf`: o sqlc não enxerga a
// coluna `campaignId` de `characters`.
func copiesIn(ctx context.Context, conn sqlcgen.DBTX, campaignID int64) ([]int64, error) {
	rows, err := conn.QueryContext(ctx, `SELECT id FROM characters WHERE campaignId = ? ORDER BY id`, campaignID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// CreateNumberedSession cria a sessão de número `number` da campanha, com o título e as notas que vierem. É o
// que a rota JSON de criar sessão usa — o e2e monta o cenário por ela —, e ao contrário do `NewSession` o número
// vem de quem pede.
//
// A trava é a do dono, a mesma de renomear: sessão é a agenda da mesa.
func (cmds Commands) CreateNumberedSession(
	ctx context.Context, who app.Caller, campaignID, number int64, title, notes sql.NullString,
) (sqlcgen.Session, error) {
	var created sqlcgen.Session
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		return cmds.gestureTx.Do(ctx, "criar a sessão", func(ctx context.Context) (err error) {
			q := cmds.gestureTx.Queries(ctx)
			if err := campaignRecorder.ConfirmUnmoved(ctx, q, campaign); err != nil {
				return err
			}
			now := dbvalue.NowISO()
			created, err = q.CreateSession(ctx, sqlcgen.CreateSessionParams{
				Campaignid: campaignID, Sessionnumber: number, Title: title, Notes: notes, Createdat: now, Updatedat: now,
			})
			if err != nil {
				return fmt.Errorf("criar a sessão %d da campanha %d: %w", number, campaignID, err)
			}
			return session.RecordOpened(ctx, q, created.ID)
		})
	})
	return created, err
}

// NewSession abre a PRÓXIMA sessão da campanha, planejada: o número sai do
// banco no mesmo comando que a insere, e quem a inicia é o mestre, na mesa dela.
// O nome é opcional; sem ele a sessão nasce sem título, e a tela a chama de
// "Sessão N".
//
// A trava é a do dono, a mesma de renomear: sessão é a agenda da mesa.
func (cmds Commands) NewSession(ctx context.Context, who app.Caller, campaignID int64, title string) (int64, error) {
	var id int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		return cmds.gestureTx.Do(ctx, "abrir a próxima sessão", func(ctx context.Context) error {
			q := cmds.gestureTx.Queries(ctx)
			if err := campaignRecorder.ConfirmUnmoved(ctx, q, campaign); err != nil {
				return err
			}
			sess, err := q.CreateNextSession(ctx, sqlcgen.CreateNextSessionParams{
				CampaignId: campaignID, Title: textOrNull(title), Now: dbvalue.NowISO(),
			})
			if err != nil {
				return fmt.Errorf("abrir a próxima sessão da campanha %d: %w", campaignID, err)
			}
			id = sess.ID
			return session.RecordOpened(ctx, q, id)
		})
	})
	return id, err
}
