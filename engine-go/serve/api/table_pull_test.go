package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"t20engine/serve/web/table"

	"github.com/starfederation/datastar-go/datastar"
)

func TestThePullReachesWhoNeverChoseATab(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone") // a padrão, onde o jogador está sem ter escolhido
	crypt := f.openSecond(t, "Cripta")

	// O mestre vai até a cripta e a mostra à mesa.
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID, "")
	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID+"/mostrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("mostrar à mesa deu %d", rec.Code)
	}

	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()

	if !strings.Contains(forPlayer, "Cripta</h2>") {
		t.Fatal("o jogador que nunca escolheu aba não foi trazido: o puxão não alcança quem está na padrão")
	}
	// E ele SABE que foi trazido, com a saída junto: um mapa que troca sozinho no
	// meio de um turno é lido como defeito da tela.
	if !strings.Contains(forPlayer, "O mestre trouxe a mesa para Cripta") {
		t.Error("o mapa do jogador trocou sem nada dizer que foi o mestre")
	}
	if !strings.Contains(forPlayer, "Voltar para Taverna do Javali") {
		t.Error("a tira do puxão não oferece o caminho de volta")
	}
	// O MESTRE não lê a tira: ele acabou de fazer o gesto.
	forGM := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	if strings.Contains(forGM, "O mestre trouxe a mesa para") {
		t.Error("a cena contou ao mestre o que ele mesmo acabou de fazer")
	}
}

// PUXÃO É EMPURRÃO, NÃO TRAVA (decisão do dono).
//
// Depois de trazido, o jogador escolhe outra aba e FICA lá — o quadro seguinte
// do stream não pode devolvê-lo à cena do mestre. Uma trava disfarçada seria o
// pior dos dois mundos: a tela oferece o gesto de voltar e o servidor o desfaz,
// e a pessoa clica três vezes achando que o clique não pegou.
func TestAfterThePullThePlayerChoosesAgain(t *testing.T) {
	f := newSceneFixture(t)
	tavern := f.seedOpenBoard(t, "stone")
	crypt := f.openSecond(t, "Cripta")
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID, "")
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID+"/mostrar", "")

	// Ele usa a saída da tira e volta para a taverna.
	f.requests(t, f.player, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+tavern.ID, "")

	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(forPlayer, "Taverna do Javali</h2>") {
		t.Fatal("o puxão trouxe o jogador de volta depois de ele escolher: virou trava")
	}
	if strings.Contains(forPlayer, "O mestre trouxe a mesa para") {
		t.Error("a tira do puxão continuou acesa depois de a pessoa escolher: é um modo sem gesto que o desfaça")
	}
}

// O JOGADOR NÃO PUXA A MESA — a trava é do servidor.
//
// Ela é o ponto desta fatia: "parem tudo e olhem isto" é do mestre. Um jogador
// que puxasse tiraria dos outros cinco exatamente o que a fatia 1 lhes deu.
func TestThePlayerShowsNothingToTheTable(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	crypt := f.openSecond(t, "Cripta")

	rec := f.requests(t, f.player, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID+"/mostrar", "")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("o jogador puxou a mesa: %d", rec.Code)
	}
	// E a mesa não se moveu: o 403 não pode ter deixado rastro.
	forGM := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(gmBoardPlace(t, forGM), "Taverna do Javali") {
		t.Error("a tela do mestre saiu do lugar apesar do 403")
	}
	// O gesto nem aparece para ele: cortesia, não a trava.
	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if strings.Contains(forPlayer, "à mesa") {
		t.Error("o jogador recebeu o botão de mostrar à mesa")
	}
}

// O PUXÃO PARA UMA CENA ENCERRADA devolve a pessoa PARA A DELA, não para a padrão.
//
// O mestre mostra a cripta, a mesa salta, ele encerra a cripta. Sem esta queda,
// quem foi trazido ficaria olhando uma tela sem tabuleiro — e o gesto que causou
// isso foi de outra pessoa, então ele não teria como ligar uma coisa à outra.
//
// SÃO TRÊS CENAS de propósito, e a primeira versão deste caso tinha duas: com o
// jogador na padrão, "voltar para a escolha dele" e "cair na padrão" dão a MESMA
// tela, e a sabotagem que arranca a queda passou VERDE. Duas quedas diferentes
// só se distinguem quando a escolha da pessoa não é a padrão.
func TestAPullToAnEndedSceneGivesBackTheViewersOwnTab(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone") // "Taverna do Javali", a PADRÃO
	bridge := f.openSecond(t, "Ponte de Corda")
	crypt := f.openSecond(t, "Cripta")
	// O jogador escolheu a ponte — é dela que ele foi tirado.
	f.requests(t, f.player, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+bridge.ID, "")

	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID, "")
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID+"/mostrar", "")
	if pulled := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String(); !strings.Contains(pulled, "Cripta</h2>") {
		t.Fatal("o jogador não chegou a ser puxado: o resto do caso não mede nada")
	}

	// O mestre está na cripta e a encerra.
	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/encerrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("encerrar deu %d", rec.Code)
	}

	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if strings.Contains(forPlayer, "O mestre ainda não abriu um tabuleiro") {
		t.Fatal("o jogador ficou sem mapa porque a cena para onde ele foi PUXADO acabou")
	}
	if !strings.Contains(forPlayer, "Ponte de Corda</h2>") {
		t.Error("o jogador não voltou para a aba que ELE tinha escolhido quando o puxão morreu")
	}
	if strings.Contains(forPlayer, "O mestre trouxe a mesa para") {
		t.Error("a tira do puxão sobreviveu à cena que o puxão mostrava")
	}
}

// QUEM JÁ ESTAVA NA ABA também é trazido — para a SUPERFÍCIE do tabuleiro.
//
// É o caso mais comum da mesa, e ele quase passou em branco: o jogador abre a
// sessão na superfície **Mesa**, que é a padrão, e fica na aba padrão. Um puxão
// para essa mesma aba não muda cena nenhuma para ele — e sem a tira e sem o
// empurrão de superfície, "parem tudo e olhem isto" não faria absolutamente nada
// na tela de quem nunca tocou em nada.
func TestAPullToTheTabThePlayerIsAlreadyOnStillTellsThem(t *testing.T) {
	f := newSceneFixture(t)
	tavern := f.seedOpenBoard(t, "stone") // a padrão, onde o jogador já está
	f.openSecond(t, "Cripta")

	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+tavern.ID+"/mostrar", ""); rec.Code != http.StatusOK {
		t.Fatalf("mostrar à mesa deu %d", rec.Code)
	}

	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(forPlayer, "O mestre trouxe a mesa para Taverna do Javali") {
		t.Fatal("a tela do jogador trocou de superfície sem nada dizer por quê")
	}
	// A SAÍDA existe mesmo sem ter para onde voltar: a aba ativa é um `<h2>` e
	// não se clica, então sem este botão a tira seria um modo que a pessoa não
	// tem como desfazer.
	if !strings.Contains(forPlayer, "Continuar aqui") {
		t.Error("a tira ficou sem gesto que a desfaça para quem já estava na aba")
	}
	if strings.Contains(forPlayer, "Voltar para") {
		t.Error("a tira ofereceu voltar para a aba em que a pessoa já está")
	}
}

// O EMPURRÃO DE SUPERFÍCIE é UMA VEZ POR PUXÃO, e é ele que separa o empurrão da
// trava (decisão do dono).
//
// A superfície é sinal do NAVEGADOR, então o servidor só a alcança escrevendo
// nela pelo stream. Escrever a cada quadro seria uma trava disfarçada: a pessoa
// que tenta voltar para a Mesa é devolvida ao mapa 200ms depois, para sempre, e
// conclui que o botão está quebrado — sem erro em lugar nenhum.
//
// Mede o FIO, e não o estado: o que este caso prende é quantas vezes o remendo
// de sinal SAI, que é a coisa que a pessoa sente.
func TestTheSurfaceIsPushedOncePerPull(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	crypt := f.openSecond(t, "Cripta")
	f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID+"/mostrar", "")

	wire := httptest.NewRecorder()
	sse := datastar.NewSSE(wire, httptest.NewRequest(http.MethodGet, "/", nil))

	// O primeiro quadro empurra; os dois seguintes, não.
	pushed := table.PushForMap(f.s.tableScene, sse, f.sessionID, f.player, 0)
	pushed = table.PushForMap(f.s.tableScene, sse, f.sessionID, f.player, pushed)
	table.PushForMap(f.s.tableScene, sse, f.sessionID, f.player, pushed)

	if n := strings.Count(wire.Body.String(), "tabuleiro"); n != 1 {
		t.Fatalf("o stream empurrou a superfície %d vezes num puxão só: é uma trava, não um empurrão", n)
	}
	if pushed == 0 {
		t.Error("o empurrão não ficou registrado na conexão, então o quadro seguinte o repetiria")
	}

	// E DEPOIS de a pessoa escolher, não há mais o que empurrar.
	f.requests(t, f.player, http.MethodPost, f.tableUrl()+"/tabuleiro/aba/"+crypt.ID, "")
	secondWire := httptest.NewRecorder()
	table.PushForMap(f.s.tableScene, datastar.NewSSE(secondWire, httptest.NewRequest(http.MethodGet, "/", nil)), f.sessionID, f.player, 0)
	if strings.Contains(secondWire.Body.String(), "tabuleiro") {
		t.Error("uma conexão nova levou o empurrão de um puxão que a pessoa já tinha consumido")
	}
}
