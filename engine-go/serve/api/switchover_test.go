package api

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// Entrar numa sessão leva à CENA DA SESSÃO.
//
// É o guarda de uma linha só de produção — quatro `href` — e ainda assim o mais
// fácil de perder: um caminho que existe e que gesto nenhum percorre é
// indistinguível de um que não existe.

// asPortasParaASessao são as três cenas de onde se entra numa sessão. Uma
// esquecida é uma porta que continua levando para lugar nenhum, e ninguém nota
// até tentar jogar por ela.
func asPortasParaASessao(campaign int64) []struct{ Name, Path string } {
	id := strconv.FormatInt(campaign, 10)
	return []struct{ Name, Path string }{
		{"o Hub", "/"},
		{"a lista de campanhas", "/campanhas"},
		{"a crônica da campanha", "/campanhas/" + id},
	}
}

func TestEveryDoorLeadsToTheSessionScene(t *testing.T) {
	s, owner := hubFixture(t)
	campaign := seedCampaign(t, s, owner)
	session := seedSession(t, s, campaign)
	if _, err := s.fixtureWrites().StartSessionFresh(context.Background(), sqlcgen.StartSessionFreshParams{
		UpdatedAt: dbvalue.NowISO(), ID: session,
	}); err != nil {
		t.Fatalf("iniciar sessão: %v", err)
	}

	// Escrito à mão e não derivado da produção: derivar o destino faria o teste
	// concordar com o defeito.
	ofSession := "/campanhas/" + strconv.FormatInt(campaign, 10) +
		"/sessoes/" + strconv.FormatInt(session, 10)

	for _, door := range asPortasParaASessao(campaign) {
		html := pedeHub(t, s, owner, http.MethodGet, door.Path).Body.String()

		if !strings.Contains(html, ofSession) {
			t.Errorf("%s não leva à cena da sessão (%s)", door.Name, ofSession)
		}
	}
}

// A crônica tem DOIS caminhos para a sessão e eles são diferentes: o botão
// "Continuar a sessão" (só com uma viva) e a LINHA da linha do tempo (toda
// sessão, viva ou não). O de cima cobre o primeiro; este cobre o segundo, que é o
// único jeito de reabrir uma sessão encerrada.
func TestTheCampaignRowLeadsThereToo(t *testing.T) {
	s, owner := hubFixture(t)
	campaign := seedCampaign(t, s, owner)
	// Uma sessão PLANEJADA: sem `StartSessionFresh`, então não há "viva" e o
	// botão do cabeçalho não existe. O que sobra é a linha do tempo.
	session := seedSession(t, s, campaign)

	html := pedeHub(t, s, owner, http.MethodGet,
		"/campanhas/"+strconv.FormatInt(campaign, 10)).Body.String()

	ofSession := "/campanhas/" + strconv.FormatInt(campaign, 10) +
		"/sessoes/" + strconv.FormatInt(session, 10)
	if !strings.Contains(html, ofSession) {
		t.Errorf("a linha da crônica não leva à cena da sessão (%s)", ofSession)
	}
}
