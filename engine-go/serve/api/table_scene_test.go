package api

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"t20engine/domain/live"
)

func TestTheGmOpensTheSceneThroughTheDialog(t *testing.T) {
	f := newSceneFixture(t)

	// O CONTROLE: não há tabuleiro antes. Sem ele, "o lugar é a Taverna" seria
	// verdade também sobre uma cena que já estava aberta desde a fixture.
	if boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab)) != nil {
		t.Fatal("a sessão já nasceu com tabuleiro — o guarda mediria a cena errada")
	}

	rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Taverna do Javali","new_ground":"tavern"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("abrir deu %d", rec.Code)
	}
	b := boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab))
	if b == nil {
		t.Fatal("o tabuleiro não abriu")
	}
	if b.Place != "Taverna do Javali" {
		t.Errorf("o lugar ficou %q — o sinal do diálogo não chegou", b.Place)
	}
	if b.Terrain != "tavern" {
		t.Errorf("o chão ficou %q — o mestre escolheu taverna", b.Terrain)
	}

	// O formulário volta ao zero: sem isto a cena seguinte nasce com o nome da
	// anterior, e no fim da noite ninguém confere o campo antes de clicar.
	if !strings.Contains(rec.Body.String(), `"new_place":""`) {
		t.Errorf("o campo do lugar não foi limpo; sinais = %s", signalsLine(rec.Body.String()))
	}
}

// Os dois defaults são a mesma decisão: o mestre que só quer a grade não deve
// ser barrado por um campo, e um chão que a tela não oferece só chega por posse
// do fio — a resposta a isso é desenhar pedra, não discutir.
func TestABlankPlaceBecomesASceneAndAnUnknownGroundFallsBackToTheDefault(t *testing.T) {
	f := newSceneFixture(t)
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"   ","new_ground":"lava"}`); rec.Code != http.StatusOK {
		t.Fatalf("abrir deu %d", rec.Code)
	}
	b := boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab))
	if b == nil {
		t.Fatal("o tabuleiro não abriu")
	}
	if b.Place != "Cena" {
		t.Errorf("o lugar em branco virou %q", b.Place)
	}
	if b.Terrain != "stone" {
		t.Errorf("o chão inventado virou %q — devia cair no padrão", b.Terrain)
	}
}

// A trava é do SERVIDOR.
//
// O botão escondido é cortesia para quem não pode; quem postar na mão leva 403.
// Este guarda é de HANDLER e não uma asserção de que o botão sumiu, porque a
// fronteira de segurança é o servidor e a tela é UX.
func TestOnlyTheGmBuildsAndTearsDownTheScene(t *testing.T) {
	f := newSceneFixture(t)
	if rec := f.requests(t, f.player, "POST", f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Cripta","new_ground":"crypt"}`); rec.Code != http.StatusForbidden {
		t.Errorf("o jogador abriu a cena: %d", rec.Code)
	}
	if boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab)) != nil {
		t.Error("a cena do jogador abriu mesmo assim")
	}

	f.seedOpenBoard(t, "stone")
	if rec := f.requests(t, f.player, "POST", f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusForbidden {
		t.Errorf("o jogador encerrou a cena: %d", rec.Code)
	}
	if boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab)) == nil {
		t.Error("a cena sumiu quando o jogador mandou encerrar")
	}
}

// As duas metades juntas porque uma sem a outra não é o gesto: encerrar sem
// arquivar perde a noite de trabalho, e arquivar sem tirar deixa a mesa presa
// numa cena que já acabou.
func TestEndingTakesTheSceneOffTheTableAndStoresItInTheArchive(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "tavern")

	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("encerrar deu %d", rec.Code)
	}
	if boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab)) != nil {
		t.Error("a cena continuou na mesa depois de encerrada")
	}

	places := f.s.campaignReads().Places(context.Background(), f.campaignID)
	found := false
	for _, l := range places {
		if l.Name == "Taverna do Javali" {
			found = true
		}
	}
	if !found {
		t.Errorf("a cena encerrada não foi para o acervo; lá tem %d lugares", len(places))
	}
}

// Não é a mesma frase com um botão a mais: o jogador não tem o que fazer além de
// esperar, e o mestre tem. "O mestre abre quando a cena tiver lugar" DITO AO
// PRÓPRIO MESTRE é a tela mandando ele fazer o que ela não deixa.
func TestAnEmptySceneSaysDifferentThingsToEachOfThem(t *testing.T) {
	f := newSceneFixture(t)

	// O CONTROLE: os dois chegam na cena vazia. Sem ele, "o jogador não vê
	// 'Abrir tabuleiro'" seria verdade também sobre uma página que não carregou.
	forGM := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	for who, body := range map[string]string{"mestre": forGM, "jogador": forPlayer} {
		if !strings.Contains(body, "Nenhum tabuleiro aberto") && !strings.Contains(body, "ainda não abriu") {
			t.Fatalf("a cena vazia do %s não desenhou nada reconhecível", who)
		}
	}

	if !strings.Contains(forGM, "Abrir tabuleiro") {
		t.Error("o mestre não tem como abrir a cena")
	}
	if !strings.Contains(forGM, "cena de interpretação") {
		t.Error("a frase do mestre não diz que o tabuleiro serve fora de combate")
	}
	if strings.Contains(forPlayer, "Abrir tabuleiro") {
		t.Error("o jogador recebeu o gesto de abrir a cena")
	}
	if !strings.Contains(forPlayer, "O mestre ainda não abriu um tabuleiro") {
		t.Error("a frase do jogador não diz de quem ele está esperando")
	}
}

// Os guardas do ACERVO de lugares.

// A contagem de peças é o que separa a cena montada da cena aberta e abandonada, e é por
// ela que o mestre decide o que reabrir e o que apagar.
func TestTheArchiveListsWhatWasEnded(t *testing.T) {
	f := newSceneFixture(t)
	f.onBoard(t) // abre a Taverna e põe UMA peça
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("encerrar deu %d", rec.Code)
	}

	screen := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(screen, "Lugares da campanha · 1") {
		t.Errorf("o acervo não apareceu com a cena encerrada")
	}
	// LITERAL e nunca `ui.TokenCount(1)`: o esperado derivado da produção afirma o
	// defeito junto com a regra — foi assim que "1 peças" chegou à tela.
	if !strings.Contains(screen, "1 peça") {
		t.Errorf("o acervo não diz quantas peças a cena guardada tem")
	}
	if strings.Contains(screen, "1 peças") {
		t.Errorf("a concordância quebrou: a linha diz \"1 peças\"")
	}

	// O acervo é do MESTRE: a mesa não escolhe onde joga.
	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if strings.Contains(forPlayer, "Lugares da campanha") {
		t.Error("o jogador recebeu o acervo da campanha")
	}
}

// Um botão que abre uma lista vazia ensina que o acervo não serve para nada. É a
// metade que faz o guarda acima significar alguma coisa — sem ela, "o acervo
// apareceu" seria verdade sobre um botão que aparece sempre.
func TestWithoutAStoredPlaceThereIsNoArchiveButton(t *testing.T) {
	f := newSceneFixture(t)
	screen := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(screen, "Abrir tabuleiro") {
		t.Fatal("a cena vazia do mestre não desenhou — o guarda mediria a tela errada")
	}
	if strings.Contains(screen, "Lugares da campanha") {
		t.Error("o acervo vazio ofereceu um menu que não tem o que mostrar")
	}
}

// Reabrir ACRESCENTA uma aba, e não troca nada.
//
// Não há mais arquivamento preventivo: ele existia porque a sessão tinha UM
// tabuleiro, e era o que impedia a taverna de se perder quando a cripta entrava.
// Com abas nada é substituído, então não há o que guardar antes.
func TestReopeningAddsATabAndSwapsNothing(t *testing.T) {
	f := newSceneFixture(t)
	ctx := context.Background()
	f.seedOpenBoard(t, "tavern") // "Taverna do Javali"
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("encerrar a taverna deu %d", rec.Code)
	}
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Cripta","new_ground":"crypt"}`); rec.Code != http.StatusOK {
		t.Fatalf("abrir a cripta deu %d", rec.Code)
	}

	tavern := int64(0)
	for _, l := range f.s.campaignReads().Places(ctx, f.campaignID) {
		if l.Name == "Taverna do Javali" {
			tavern = l.ID
		}
	}
	if tavern == 0 {
		t.Fatal("a taverna não está no acervo — o guarda mediria a troca errada")
	}

	if rec := f.requests(t, f.gm, "POST",
		fmt.Sprintf("%s/tabuleiro/lugares/%d/reabrir", f.tableUrl(), tavern), ""); rec.Code != http.StatusOK {
		t.Fatalf("reabrir deu %d", rec.Code)
	}

	open := boardsRead(f.s.tableHost().Boards().OpenBoards(ctx, f.sessionID))
	if len(open) != 2 {
		t.Fatalf("a sessão ficou com %d cenas abertas, esperado 2 (a cripta e a taverna)", len(open))
	}
	if open[0].Place != "Cripta" {
		t.Errorf("a cripta saiu da mesa quando a taverna entrou: %q", open[0].Place)
	}
	if open[1].Place != "Taverna do Javali" {
		t.Errorf("a taverna não entrou como aba nova: %q", open[1].Place)
	}
	// E ela NÃO foi arquivada, porque não foi tirada de lugar nenhum: a cripta
	// no acervo com a cripta na mesa seriam duas verdades sobre a mesma cena.
	for _, l := range f.s.campaignReads().Places(ctx, f.campaignID) {
		if l.Name == "Cripta" {
			t.Error("a cena que continua aberta foi arquivada: o acervo passou a ter uma cópia dela")
		}
	}
	// Quem reabriu VAI para a aba nova — ele acabou de escolher aquele lugar
	// numa lista, e ficar na cena anterior faria o gesto parecer que não pegou.
	screen := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(gmBoardPlace(t, screen), "Taverna do Javali") {
		t.Error("o mestre reabriu a taverna e continuou olhando a cripta")
	}
}

// O `removeOLugar` devolve o tabuleiro ATUAL e não nil, e é por isso: nil faria
// o caminho publicar "não há tabuleiro" para a mesa inteira — o mestre limparia
// o acervo e a mesa perderia a cena em que estava jogando.
func TestDeletingAPlaceDoesNotTakeTheSceneOffTheTable(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "tavern")
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("encerrar deu %d", rec.Code)
	}
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Cripta","new_ground":"crypt"}`); rec.Code != http.StatusOK {
		t.Fatalf("abrir a cripta deu %d", rec.Code)
	}
	saved := f.s.campaignReads().Places(context.Background(), f.campaignID)
	if len(saved) == 0 {
		t.Fatal("o acervo está vazio — o guarda não teria o que apagar")
	}

	if rec := f.requests(t, f.gm, "POST",
		fmt.Sprintf("%s/tabuleiro/lugares/%d/remover", f.tableUrl(), saved[0].ID), ""); rec.Code != http.StatusOK {
		t.Fatalf("remover deu %d", rec.Code)
	}
	if b := boardRead(f.s.tableHost().Boards().Get(context.Background(), f.sessionID, defaultTab)); b == nil {
		t.Error("apagar um lugar do acervo derrubou a cena que estava na mesa")
	} else if b.Place != "Cripta" {
		t.Errorf("a cena da mesa virou %q", b.Place)
	}
}

// A trava do acervo é do SERVIDOR.
func TestOnlyTheGmTouchesTheArchive(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "tavern")
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("encerrar deu %d", rec.Code)
	}
	saved := f.s.campaignReads().Places(context.Background(), f.campaignID)
	if len(saved) == 0 {
		t.Fatal("o acervo está vazio — o guarda mediria uma rota sem alvo")
	}
	id := saved[0].ID

	for _, action := range []string{"reabrir", "remover"} {
		rec := f.requests(t, f.player, "POST",
			fmt.Sprintf("%s/tabuleiro/lugares/%d/%s", f.tableUrl(), id, action), "")
		if rec.Code != http.StatusForbidden {
			t.Errorf("o jogador conseguiu %s um lugar: %d", action, rec.Code)
		}
	}
	if len(f.s.campaignReads().Places(context.Background(), f.campaignID)) != len(saved) {
		t.Error("o acervo mudou de tamanho com o jogador mexendo nele")
	}
}

// "0 peças" descreve mal o que a linha é. Cena aberta e abandonada é justamente
// o que o mestre procura quando abre o acervo para limpar, e a linha tem de
// dizer isso em vez de fazer ele contar zeros.
func TestAnEmptySceneInTheArchiveAnnouncesItselfAsSuch(t *testing.T) {
	f := newSceneFixture(t)
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Sala esquecida","new_ground":"stone"}`); rec.Code != http.StatusOK {
		t.Fatalf("abrir deu %d", rec.Code)
	}
	if rec := f.requests(t, f.gm, "POST", f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("encerrar deu %d", rec.Code)
	}

	screen := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	// O CONTROLE: a cena guardada está listada. Sem ele, não achar "0 peças"
	// seria verdade também sobre um acervo que não desenhou nada.
	if !strings.Contains(screen, "Sala esquecida") {
		t.Fatal("a cena encerrada não apareceu no acervo")
	}
	if strings.Contains(screen, "0 peças") {
		t.Error(`a linha diz "0 peças" em vez de dizer que a cena está vazia`)
	}
	if !strings.Contains(screen, "cena vazia") {
		t.Error("a cena sem peça nenhuma não se anuncia como vazia")
	}
}

/*
A FAIXA DE QUEM VEM DEPOIS na tela.

Os casos de tradução moram no `web/table`; o que se prende aqui é que ela CHEGA
ao HTML dos dois papéis, e que a do jogador obedece à mesma redação que o resto
da Mesa.
*/

// A faixa chega aos dois papéis, e dá a volta na rodada.
func TestTheTurnStripReachesBothScreens(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	// A CENA COMEÇADA não basta: o `StartScene` deixa o turno em -1, que é "em
	// cena, ninguém na vez ainda". A faixa só existe DENTRO do combate, e é o
	// avanço que o inicia — pela porta de verdade, que é o botão mais clicado da
	// sessão.
	//
	// DOIS avanços, e o segundo é o caso difícil: a fila tem dois, então o segundo
	// turno é o ÚLTIMO da rodada, e "quem vem depois" está no TOPO da lista. É o
	// turno em que ler de cima para baixo não acha ninguém.
	f.posts(t, f.gm, f.tableUrl()+"/iniciativa/proxima-vez", "")
	f.posts(t, f.gm, f.tableUrl()+"/iniciativa/proxima-vez", "")

	// SÓ A FAIXA, e na ordem: os nomes estão também na fila, e procurá-los na página
	// mediria a fila. O jogador se lê como "você"; o mestre não é ninguém da fila.
	for _, c := range []struct {
		name string
		who  int64
		want []string
	}{
		{"mestre", f.gm, []string{"Arcanista", "Rodada 2", "Ogro cansado"}},
		{"jogador", f.player, []string{"você", "Rodada 2", "Ogro cansado"}},
	} {
		page := parsedPage(t, f.requests(t, c.who, http.MethodGet, f.tableUrl(), ""))
		strips := nodesWithClassToken(page, "ds-turns")
		if len(strips) == 0 {
			t.Fatalf("a página do %s não tem a faixa de turno", c.name)
		}
		// TODAS as que a página traz: a do mestre tem uma por largura, em cima no desktop e embaixo no celular.
		for _, strip := range strips {
			var turns []string
			for _, item := range elementsWhere(strip, func(node *html.Node) bool { return node.Data == "li" }) {
				// O nome, e não o monograma da peça, que é desenho: um turno sem nome escrito deixaria a faixa muda para o
				// leitor de tela.
				for _, name := range nodesWithClassToken(item, "ds-turn-name") {
					turns = append(turns, spacedText(name))
				}
				if attr(item, "class") == "ds-round-mark" {
					turns = append(turns, spacedText(item))
				}
			}
			if len(turns) < len(c.want) || !slices.Equal(turns[:len(c.want)], c.want) {
				t.Errorf("a faixa do %s diz %q, e devia começar por %q", c.name, turns, c.want)
			}
		}
	}
}

// A FAIXA É DE PEÇAS, as mesmas do mapa, e o PV é só do mestre (decisão do dono): o jogador vê quem vem, e não
// quanto falta para cair — nem quando o mestre deixou o PV à vista na fila.
func TestTheTurnStripShowsHitPointsOnlyToTheGm(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	current, full := int64(9), int64(20)
	if _, err := f.s.sessions.JoinQueue(context.Background(), f.sessionID, live.InitiativeEntry{
		Label: "Zumbi 2", Initiative: 5, Type: "npc", HpCurrent: &current, HpMax: &full,
	}); err != nil {
		t.Fatalf("semear o zumbi de PV à vista: %v", err)
	}
	f.posts(t, f.gm, f.tableUrl()+"/iniciativa/proxima-vez", "")

	stripOf := func(who int64) (rendered string, pieces []string) {
		page := parsedPage(t, f.requests(t, who, http.MethodGet, f.tableUrl(), ""))
		strips := nodesWithClassToken(page, "ds-turns")
		if len(strips) == 0 {
			t.Fatal("a página não tem a faixa de turno")
		}
		for _, piece := range nodesWithClassToken(strips[0], "ds-turn-piece") {
			pieces = append(pieces, spacedText(piece))
		}
		return renderNode(t, strips[0]), pieces
	}
	gm, gmPieces := stripOf(f.gm)
	player, playerPieces := stripOf(f.player)
	for _, want := range []string{"PV 12 de 130", "PV 9 de 20"} {
		if !strings.Contains(gm, want) {
			t.Errorf("a faixa do mestre não tem %q", want)
		}
	}
	// O ogro, o Arcanista e o segundo zumbi, que é a mesma figura com o número da cópia no selo.
	want := []string{"OC", "AR", "2"}
	if !strings.Contains(player, "library/allen/zumbi.webp") {
		t.Error("a faixa do jogador não mostra a figura do zumbi")
	}
	if len(gmPieces) < len(want) || !slices.Equal(gmPieces[:len(want)], want) || !slices.Equal(gmPieces, playerPieces) {
		t.Errorf("as peças são %q no mestre e %q no jogador, e deviam começar por %q nos dois", gmPieces, playerPieces, want)
	}
	// O PRÓXIMO é marcado nos dois papéis: é ele que ganha o nome escrito no celular, onde não há dica.
	for who, rendered := range map[string]string{"mestre": gm, "jogador": player} {
		if n := strings.Count(rendered, "data-next"); n != 1 {
			t.Errorf("a faixa do %s marca %d turnos como o próximo, esperado um", who, n)
		}
	}
	if strings.Contains(player, "PV ") {
		t.Errorf("a faixa do jogador mostra PV: %s", player)
	}
}

// O MESTRE NÃO É "VOCÊ" na faixa, nem quando um personagem dele está na fila: ele conduz todos, e a pílula com o nome
// tomaria o lugar da peça e da barra de PV que ele lê.
func TestTheGmsOwnCharacterIsAPieceLikeTheOthers(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	squire := seedCharacterAtLevel(t, f.s, f.gm, "Escudeiro", "Guerreiro", 3, 20, 5)
	seedMember(t, f.s, f.campaignID, squire)
	if _, err := f.s.sessions.JoinQueue(context.Background(), f.sessionID, live.InitiativeEntry{
		Label: "Escudeiro", Initiative: 5, Type: "character", CharacterID: &squire,
	}); err != nil {
		t.Fatalf("pôr o personagem do mestre na fila: %v", err)
	}
	f.posts(t, f.gm, f.tableUrl()+"/iniciativa/proxima-vez", "")

	page := parsedPage(t, f.requests(t, f.gm, http.MethodGet, f.tableUrl(), ""))
	squires := 0
	for _, turn := range nodesWithClassToken(page, "ds-turn") {
		if attr(turn, "data-mine") != "" || strings.Contains(textOf(turn), "você") {
			t.Errorf("a faixa do mestre trata um personagem como dele: %s", renderNode(t, turn))
		}
		if strings.Contains(textOf(turn), "Escudeiro") {
			squires++
		}
	}
	if squires == 0 {
		t.Error("o personagem do mestre não está na faixa pelo nome")
	}
}

// PASSAR A VEZ é só o ícone, e o nome de quem entra vai no rótulo e na dica: a faixa já diz quem vem.
func TestTheAdvanceIsAnIconThatNamesWhoComesNext(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	f.posts(t, f.gm, f.tableUrl()+"/iniciativa/proxima-vez", "")

	bar := findNode(parsedPage(t, f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "")), "id", "table-commands")
	button := findNode(bar, "aria-label", "Próximo: Arcanista")
	if button == nil {
		t.Fatal("a linha do turno não tem o botão que passa a vez para Arcanista")
	}
	if text := strings.TrimSpace(textOf(button)); text != "" {
		t.Errorf("o botão de passar a vez escreve %q, e devia ser só o ícone", text)
	}
	if findNode(bar, "title", "Próximo: Arcanista") == nil {
		t.Error("o botão de passar a vez não tem a dica com o nome")
	}
}

// FORA DE COMBATE não há faixa, e a frase de espera continua.
//
// É o estado em que a maior parte de uma sessão vive, e uma faixa vazia com as
// setas soltas seria enfeite dizendo nada.
func TestOutOfCombatTheHeaderKeepsWaiting(t *testing.T) {
	f := newSceneFixture(t)

	body := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()

	if !strings.Contains(body, "Aguardando iniciativa") {
		t.Error("fora de combate o cabeçalho não diz que espera a iniciativa")
	}
	if strings.Contains(body, "Ordem de turnos") {
		t.Error("desenhou a faixa dos turnos fora de combate")
	}
}
