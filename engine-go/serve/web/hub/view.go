package hub

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode"

	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// O HUB como dado — o menu principal do jogo, com o CROMO DE JOGO da casa:
// navegação por setas, cues de áudio, tela cheia e um diálogo com formulário.

type hubView struct {
	Name string
	// Initial é a letra do retrato. Calculada aqui e não no template porque é
	// regra de apresentação (maiúscula, e "?" quando não sobra letra), e regra
	// em template é regra escondida onde ninguém a testa.
	Initial string
	// Email aparece no topo do menu do jogador, embaixo do nome: é como ele
	// sabe com qual conta entrou.
	Email   string
	EhAdmin bool
	// InvitePath é o link de convite aberto, só para quem administra: o endereço
	// abre conta, e não viaja na página de um jogador.
	InvitePath string
	// Alive é a sessão que o cartão "Voltar à mesa" retoma, ou nil. Uma
	// consulta, não N+1 — ver `liveSession`.
	Alive *hubLiveSession
	// ColorMode é a aparência escolhida, que o menu do jogador marca.
	ColorMode ui.ColorMode
}

type hubLiveSession struct {
	CampaignID int64
	SessionID  int64
	// Route é PARA ONDE o "Voltar à mesa" leva, resolvido por quem hospeda a
	// cena (`Deps.TableRoute`). Ela é campo da view e não uma chamada no
	// template pela mesma razão da `Initial` acima.
	Route string
	// CampaignName e SessionNumber dizem QUAL mesa o cartão retoma (ALE-525).
	CampaignName  string
	SessionNumber int64
}

// loadHub monta a tela inteira.
func (s Scene) loadHub(ctx context.Context, eu Viewer) (hubView, error) {
	alive, err := s.liveSession(ctx, eu.ID)
	if err != nil {
		return hubView{}, err
	}
	invitePath := ""
	if eu.IsAdmin {
		token, err := s.reads.OpenInviteToken(ctx)
		if err != nil {
			return hubView{}, err
		}
		if token != "" {
			invitePath = routes.AccountInvite(token)
		}
	}
	name := displayName(eu)
	return hubView{
		Name:       name,
		Initial:    initialOf(name),
		Email:      eu.Email,
		EhAdmin:    eu.IsAdmin,
		InvitePath: invitePath,
		Alive:      alive,
	}, nil
}

// liveSession responde "há partida em andamento?" numa consulta só.
//
// UMA consulta e não uma lista de sessões por campanha: a fan-out abre N+1
// requisições e depois cobra um prefetch só para esconder a latência que ela
// mesma criou.
//
// "Nenhuma linha" é resposta NORMAL e não erro: quase sempre não há partida
// rolando.
func (s Scene) liveSession(ctx context.Context, userID int64) (*hubLiveSession, error) {
	row, err := s.deps.GestureTx().Queries(ctx).FirstLiveSessionForUser(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &hubLiveSession{
		CampaignID:    row.Campaignid,
		SessionID:     row.Sessionid,
		Route:         s.deps.TableRoute(row.Campaignid, row.Sessionid),
		CampaignName:  row.Campaignname,
		SessionNumber: row.Sessionnumber,
	}, nil
}

// displayName: o nome quando existe, senão o e-mail, senão "Aventureiro" —
// quem entra por convite pode não ter dado nome nenhum.
func displayName(eu Viewer) string {
	if eu.Name != nil && strings.TrimSpace(*eu.Name) != "" {
		return strings.TrimSpace(*eu.Name)
	}
	if eu.Email != "" {
		return eu.Email
	}
	return "Aventureiro"
}

// initialOf é a letra do retrato, em maiúscula.
//
// Por runa e não por byte: "Ãurea" começa com dois bytes, e cortar o primeiro
// produziria meio caractere — que o navegador desenha como o losango de erro.
func initialOf(name string) string {
	for _, r := range strings.TrimSpace(name) {
		return string(unicode.ToUpper(r))
	}
	return "?"
}
