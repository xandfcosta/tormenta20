package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"t20engine/serve/web/campaigns"
	"t20engine/serve/web/ui"
)

// Os guardas da CARTA DE CONVITE.
//
// O caminho feliz mora AQUI e não no navegador de propósito: entrar numa mesa
// grava um membro e uma CÓPIA do personagem, e a tela não sabe desfazer isso. Um
// e2e do caminho feliz deixaria lixo permanente no banco de desenvolvimento a
// cada corrida; aqui o banco é descartável.
//
// O que fica no navegador é só o que só ele testemunha: a recusa NATIVA do
// grupo de rádios sem escolha.

func postaCarta(t *testing.T, s *Server, userID int64, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	u, err := s.fixtureWrites().ActiveUserByID(context.Background(), userID)
	if err != nil {
		t.Fatalf("usuário: %v", err)
	}
	token, err := s.accountReads().SignSession(u)
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/campanhas/entrar", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	s.WebRouter().ServeHTTP(rec, req)
	return rec
}

// seedCampanha abre a campanha pelo comando, como a tela abre: ela nasce com o convite dela, que o `inviteOf` lê.
func seedCampanha(t *testing.T, s *Server, owner int64, name string) int64 {
	t.Helper()
	id, err := s.campaignCommands().Open(context.Background(), owner, name, "")
	if err != nil {
		t.Fatalf("abrir a campanha %q: %v", name, err)
	}
	return id
}

// inviteOf é o convite com que a campanha nasceu, ou o último que o mestre cunhou.
func inviteOf(t *testing.T, s *Server, campaignID int64) string {
	t.Helper()
	c, err := s.fixtureWrites().GetCampaign(context.Background(), campaignID)
	if err != nil {
		t.Fatalf("ler o convite da campanha %d: %v", campaignID, err)
	}
	if !c.Invitetoken.Valid {
		t.Fatalf("a campanha %d não tem convite", campaignID)
	}
	return c.Invitetoken.String
}

// O DONO entra na própria mesa sem convite, e sai daqui para a crônica com 303.
func TestTheOwnerEntersTheirOwnTableWithoutAnInvite(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	campaign := seedCampanha(t, s, owner, "A Queda de Tauron")
	hero := seedCharacterAtLevel(t, s, owner, "Thalen", "Guerreiro", 5, -4, 5)

	rec := postaCarta(t, s, owner, url.Values{
		"campaignId":  {strconv.FormatInt(campaign, 10)},
		"characterId": {strconv.FormatInt(hero, 10)},
	})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, queria 303\n%s", rec.Code, rec.Body.String())
	}
	// O destino é a CRÔNICA: quem acabou de sentar à mesa cai na página dela.
	if destination := rec.Header().Get("Location"); destination != "/campanhas/"+strconv.FormatInt(campaign, 10) {
		t.Errorf("destino = %q", destination)
	}
}

// Mesa de OUTRA pessoa sem convite é recusada, e a frase diz o que fazer —
// pedir o link — em vez de \"não foi possível entrar\".
func TestWithoutAnInviteSomeoneElsesTableIsRefusedWithTheNextStep(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	visitor := seedUser(t, s, "visitante@t20.local")
	campaign := seedCampanha(t, s, owner, "Mesa fechada")
	hero := seedCharacterAtLevel(t, s, visitor, "Yrla", "Arcanista", 4, 4, 4)

	rec := postaCarta(t, s, visitor, url.Values{
		"campaignId":  {strconv.FormatInt(campaign, 10)},
		"characterId": {strconv.FormatInt(hero, 10)},
	})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, queria 422", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Peça um link de convite ao mestre") {
		t.Errorf("a recusa não diz o próximo passo:\n%s", rec.Body.String())
	}
}

// COM o convite certo, a mesma pessoa entra. É o par do teste acima: sem ele,
// aquele passaria numa tela que recusasse todo mundo.
func TestWithTheRightInviteTheVisitorEnters(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	visitor := seedUser(t, s, "visitante@t20.local")
	campaign := seedCampanha(t, s, owner, "Mesa aberta")
	hero := seedCharacterAtLevel(t, s, visitor, "Yrla", "Arcanista", 4, 4, 4)

	rec := postaCarta(t, s, visitor, url.Values{
		"token":       {inviteOf(t, s, campaign)},
		"characterId": {strconv.FormatInt(hero, 10)},
	})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, queria 303\n%s", rec.Code, rec.Body.String())
	}
	// O 303 sozinho não prova a entrada: ele sai depois do `Seat`, e um `Seat`
	// que não gravasse o membro devolveria o mesmo 303. O que prova é a mesa
	// ganhar o membro.
	if n := membersAtTable(t, s, campaign); n != 1 {
		t.Errorf("a mesa tem %d membros depois do convite certo, queria 1", n)
	}
}

// O id vem do CONVITE quando há um, e o campo de número nem aparece. Um número
// digitado junto não pode virar uma segunda fonte para a mesma coisa — senão o
// convite de uma mesa serviria de senha para entrar em OUTRA.
func TestWithAnInviteTheTypedNumberIsIgnored(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	visitor := seedUser(t, s, "visitante@t20.local")
	invited := seedCampanha(t, s, owner, "A que convidou")
	other := seedCampanha(t, s, owner, "A que NÃO convidou")
	hero := seedCharacterAtLevel(t, s, visitor, "Yrla", "Arcanista", 4, 4, 4)

	rec := postaCarta(t, s, visitor, url.Values{
		"token":       {inviteOf(t, s, invited)},
		"campaignId":  {strconv.FormatInt(other, 10)},
		"characterId": {strconv.FormatInt(hero, 10)},
	})

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, queria 303\n%s", rec.Code, rec.Body.String())
	}
	if destination := rec.Header().Get("Location"); destination != "/campanhas/"+strconv.FormatInt(invited, 10) {
		t.Errorf("entrou em %q — o número digitado venceu o convite", destination)
	}
}

// A carta resolve o convite NO SERVIDOR: o nome da mesa já vem na primeira
// resposta, e não há estado de \"carregando\" para existir.
func TestTheCardAlreadyCarriesTheTableName(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	visitor := seedUser(t, s, "visitante@t20.local")
	campaign := seedCampanha(t, s, owner, "A Queda de Tauron")

	v, err := campaigns.New(s.campaignsHost(), s.sessionAccess(), s.campaignCommands(), s.campaignReads()).LoadJoin(context.Background(), visitor, inviteOf(t, s, campaign))
	if err != nil {
		t.Fatalf("carregar: %v", err)
	}
	if !v.InviteValid || v.CampaignName != "A Queda de Tauron" {
		t.Errorf("carta = %+v, queria o nome da mesa resolvido", v)
	}
}

// Convite morto é uma RESPOSTA e não um erro de página: a carta diz isso em voz
// alta, para a pessoa pedir outro link em vez de olhar um botão que não envia.
func TestADeadInviteBecomesASentenceAndNotABrokenPage(t *testing.T) {
	s := newTestServer(t)
	visitor := seedUser(t, s, "visitante@t20.local")
	// COM herói: sem nenhum, a carta esconde o botão por falta de quem entrar, e
	// o caso passaria sem medir a regra do convite.
	seedCharacterAtLevel(t, s, visitor, "Yrla", "Arcanista", 4, 4, 4)

	v, err := campaigns.New(s.campaignsHost(), s.sessionAccess(), s.campaignCommands(), s.campaignReads()).LoadJoin(context.Background(), visitor, "nao-existe")
	if err != nil {
		t.Fatalf("convite morto derrubou a carta: %v", err)
	}
	if v.InviteValid {
		t.Fatal("convite inexistente foi dado como válido")
	}
	html, err := ui.RenderFragment(t.Context(), campaigns.JoinBody(v))
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(html, "Convite inválido ou expirado") {
		t.Error("a carta não avisa que o convite morreu")
	}
	if strings.Contains(html, ">Entrar na mesa<") {
		t.Error("a carta ofereceu o botão de entrar com convite morto — porta pintada na parede")
	}
}

// ehAdmin responde a pergunta que a cena faz por parâmetro, para a bancada não
// ter de montar um `AuthUser` só para ler um booleano.
//
// Ela olha a MESMA configuração que o `currentUser` olha, e não um valor
// inventado: um seed que por acaso caia na lista de administradores tem de
// mudar o que a lista mostra aqui também, senão o guarda mede outra coisa.
func (s *Server) ehAdmin(t *testing.T, id int64) bool {
	t.Helper()
	u, err := s.fixtureWrites().ActiveUserByID(context.Background(), id)
	if err != nil {
		t.Fatalf("usuário: %v", err)
	}
	return s.accountRules().authUser(u).IsAdmin
}
