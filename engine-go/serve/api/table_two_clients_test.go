package api

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

// O REALTIME COM DOIS CLIENTES na Mesa: o mestre age por um pedido, e o FLUXO DO JOGADOR, aberto por HTTP de
// verdade, é quem tem de aprender. Um handler que publicasse para a sala errada, ou só para quem clicou, passa
// em todo teste de handler e reprova aqui. O navegador não acrescenta nada a esta pergunta — o remendo que
// pousa na outra tela é o caso do `table-two-clients.spec.ts`, que fica.
//
// Cada região chega num quadro próprio, então o caso ancora no quadro DA REGIÃO: o nome de um combatente
// também aparece na barra de alvo, que é outro quadro, e procurar o nome no fluxo inteiro passaria verde
// sobre uma fila que não mudou.

// regionFrame casa o quadro que remenda a região `id`, e só ele.
func regionFrame(id string, wanted func(frame string) bool) func(string) bool {
	return func(frame string) bool {
		return strings.Contains(frame, `<div id="`+id+`"`) && wanted(frame)
	}
}

func trackerFrame(wanted func(frame string) bool) func(string) bool {
	return regionFrame("table-tracker", wanted)
}

// frameMarkup tira o envelope do SSE e devolve o HTML do quadro.
func frameMarkup(frame string) string {
	var markup strings.Builder
	for _, row := range strings.Split(frame, "\n") {
		if rest, ok := strings.CutPrefix(row, "data: elements "); ok {
			markup.WriteString(rest)
		}
	}
	return markup.String()
}

func TestTheConditionTheGmAppliesReachesThePlayersQueue(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	_, npc := sceneIds(t, f)
	player := opensStream(t, liveServer(t, f), f, f.player, f.tableUrl()+"/fluxo")
	// O CONTROLE: a linha chega limpa antes. Sem ele, uma condição que já estivesse lá faria o caso passar sem
	// nada ter atravessado.
	player.waitsFor(t, 3*time.Second, "a fila do jogador não chegou com o ogro e sem condição", trackerFrame(func(frame string) bool {
		return strings.Contains(frame, "Ogro cansado") && queueBadgeIn(frameMarkup(frame), "Abalado") == nil
	}))

	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/iniciativa/"+npc+"/condicao/abalado", ""); rec.Code != http.StatusOK {
		t.Fatalf("aplicar a condição deu %d", rec.Code)
	}
	player.waitsFor(t, eventReach, "o mestre aplicou Abalado e a fila do jogador não mostrou o crachá", trackerFrame(func(frame string) bool {
		return queueBadgeIn(frameMarkup(frame), "Abalado") != nil
	}))
}

// A CENA como cortina da fila: encerrar tira a fila da mesa e a deixa inteira na tela do mestre. As duas metades
// importam — continuar na tela do mestre é o que separa "redigi o que vai para a mesa" de "apaguei a fila".
func TestEndingTheSceneTakesTheQueueFromThePlayerAndNotFromTheGm(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	srv := liveServer(t, f)
	player := opensStream(t, srv, f, f.player, f.tableUrl()+"/fluxo")
	gm := opensStream(t, srv, f, f.gm, f.tableUrl()+"/fluxo")
	player.waitsFor(t, 3*time.Second, "a fila do jogador não chegou com o ogro", trackerFrame(containing("Ogro cansado")))
	gm.waitsFor(t, 3*time.Second, "a fila do mestre não chegou com o ogro", trackerFrame(containing("Ogro cansado")))

	f.posts(t, f.gm, f.tableUrl()+"/cena/encerrar", "{}")
	player.waitsFor(t, eventReach, "a cena acabou e a fila continuou na tela do jogador", trackerFrame(func(frame string) bool {
		return !strings.Contains(frame, "Ogro cansado")
	}))
	gm.waitsFor(t, eventReach, "a cena acabou e a tela do mestre não a mostrou fechada", trackerFrame(containing("Iniciar uma cena de Ação")))
	// Lido do ESTADO e não de um quadro: o mestre que não recebe quadro novo da fila continua vendo a de antes,
	// e o que esta metade pergunta é se a fila foi apagada.
	if kept := len(stateOf(t, f.s.tableHost().Sessions(), f.sessionID).Initiative); kept != 2 {
		t.Fatalf("encerrar a cena deixou %d de 2 na fila do mestre: isso é apagar, não redigir", kept)
	}

	// E volta pelo mesmo caminho: a fila estava guardada o tempo todo.
	f.posts(t, f.gm, f.tableUrl()+"/cena/iniciar/acao", "{}")
	player.waitsFor(t, eventReach, "a cena recomeçou e a fila não voltou à tela do jogador", trackerFrame(containing("Ogro cansado")))
}

// O TABULEIRO atravessa a mesa, e a CORTINA o esconde sem apagá-lo: o mesmo mecanismo, estado que sai REDIGIDO
// por papel.
func TestTheBoardReachesThePlayerAndTheCurtainHidesIt(t *testing.T) {
	f := newSceneFixture(t)
	srv := liveServer(t, f)
	player := opensStream(t, srv, f, f.player, f.tableUrl()+"/fluxo")
	gm := opensStream(t, srv, f, f.gm, f.tableUrl()+"/fluxo")
	// O CONTROLE é o quadro do mapa VAZIO, e não um quadro qualquer da carga: as regiões chegam uma a uma, e
	// o mapa lido depois do gesto passaria verde sem nada ter atravessado.
	player.waitsFor(t, 3*time.Second, "a Mesa do jogador não desenhou o mapa vazio", containing("O mestre ainda não abriu um tabuleiro."))
	const theBoard = `aria-label="Tabuleiro · Cripta de teste"`

	if rec := f.requests(t, f.gm, http.MethodPost, f.tableUrl()+"/tabuleiro/abrir",
		`{"new_place":"Cripta de teste","new_ground":"stone"}`); rec.Code != http.StatusOK {
		t.Fatalf("abrir o tabuleiro deu %d", rec.Code)
	}
	player.waitsFor(t, eventReach, "o tabuleiro do mestre não chegou à mesa", containing(theBoard))

	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/cortina/fechar", "{}")
	player.waitsFor(t, eventReach, "a cortina fechou e a mesa não viu o pano no lugar do tabuleiro", func(frame string) bool {
		return strings.Contains(frame, `aria-label="Cortina"`) && !strings.Contains(frame, theBoard)
	})
	gm.waitsFor(t, eventReach, "a cortina apagou o tabuleiro do MESTRE", func(frame string) bool {
		return strings.Contains(frame, "Abrir a cortina") && strings.Contains(frame, theBoard)
	})

	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/cortina/abrir", "{}")
	player.waitsFor(t, eventReach, "a cortina abriu e o tabuleiro não voltou à mesa", containing(theBoard))

	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/encerrar", "{}")
	player.waitsFor(t, eventReach, "o tabuleiro encerrou e continuou na mesa", func(frame string) bool {
		return strings.Contains(frame, "ds-board") && !strings.Contains(frame, theBoard)
	})
}
