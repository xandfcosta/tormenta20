package live

import "testing"

// A CENA COMO O LIVRO A DEFINE (p252): um pedaço distinto da história, com um
// TIPO, e não um interruptor de combate.
//
// "Uma cena não é uma unidade de tempo fixa, mas um pedaço distinto da
// história… O mestre decide quando uma cena começa e termina." E só uma das
// três mede tempo em rodadas.

func TestOnlyTheActionSceneCountsRounds(t *testing.T) {
	st := EmptyRuntimeState()
	must(AppliedTo(st)(StartScene(st, SceneRoleplay)))
	if !st.InScene() {
		t.Fatal("uma cena de interpretação É uma cena")
	}
	if st.CountsRounds() {
		t.Errorf("só a cena de AÇÃO mede tempo em rodadas (p252)")
	}
	if st.TurnIndex != -1 || st.Round != 0 {
		t.Errorf("fora da cena de ação não há vez nem rodada, e veio turno %d rodada %d",
			st.TurnIndex, st.Round)
	}

	must(AppliedTo(st)(StartScene(st, SceneAction)))
	if !st.CountsRounds() {
		t.Errorf("a cena de AÇÃO mede tempo em rodadas")
	}
}

// A SESSÃO TEM UMA SEQUÊNCIA — "uma sessão típica tem em torno de três cenas"
// (p252) —, e é o número que permite dizer isso. Hoje a sessão tem um booleano,
// então ela tem no máximo UMA.
func TestEachSceneIsNumberedInSequence(t *testing.T) {
	st := EmptyRuntimeState()
	must(AppliedTo(st)(StartScene(st, SceneRoleplay)))
	if st.Scene.Number != 1 {
		t.Errorf("a primeira cena da sessão é a 1, e veio %d", st.Scene.Number)
	}
	must(AppliedTo(st)(EndScene(st)))
	must(AppliedTo(st)(StartScene(st, SceneAction)))
	if st.Scene.Number != 2 {
		t.Errorf("a cena depois da primeira é a 2, e veio %d", st.Scene.Number)
	}
	must(AppliedTo(st)(EndScene(st)))
	if st.InScene() {
		t.Error("encerrada, não há cena em curso")
	}
	if st.ScenesSoFar != 2 {
		t.Errorf("a sessão teve 2 cenas, e ela conta %d", st.ScenesSoFar)
	}
}

// "Uma cena pode ser INTERROMPIDA para dar lugar a outra… se os personagens
// estão discutindo na corte e de repente são atacados, a cena da discussão
// acaba e uma nova cena começa — um combate" (p252).
//
// Começar uma cena com outra em curso é isso, e não um erro: a anterior acaba.
func TestStartingASceneInterruptsTheOneInPlay(t *testing.T) {
	st := EmptyRuntimeState()
	must(AppliedTo(st)(StartScene(st, SceneRoleplay)))
	must(AppliedTo(st)(StartScene(st, SceneAction)))
	if st.Scene.Kind != SceneAction || st.Scene.Number != 2 {
		t.Errorf("a corte virou combate: cena 2, de ação — e veio %+v", st.Scene)
	}
}

// ENCERRAR DEVOLVE O COMBATE AO COMEÇO E GUARDA A FILA. É a regra que já
// existia, e ela continua: o mestre que encerra a briga do castelo não paga
// oito goblins digitados de novo.
func TestEndingASceneKeepsTheQueue(t *testing.T) {
	st := EmptyRuntimeState()
	st.Initiative = []InitiativeEntry{{ID: "a", Label: "Arwen"}}
	must(AppliedTo(st)(StartScene(st, SceneAction)))
	st.Round, st.TurnIndex, st.TurnsTaken = 3, 0, 7
	must(AppliedTo(st)(EndScene(st)))
	if len(st.Initiative) != 1 {
		t.Error("encerrar não esvazia a fila — quem esvazia é o recomeçar do combate")
	}
	if st.Round != 0 || st.TurnIndex != -1 || st.TurnsTaken != 0 {
		t.Errorf("encerrada, a contagem volta ao começo, e veio %d/%d/%d",
			st.Round, st.TurnIndex, st.TurnsTaken)
	}
}

// O SEGUNDO "PRONTO" NA FAIXA DO ESTANDARTE NÃO DECIDE NADA, como o segundo Roubo de Mana contra a mesma criatura; e
// o fato repetido, se chegar, é recusado.
func TestFoldingTheBannerAgainDecidesNothing(t *testing.T) {
	st := EmptyRuntimeState()
	must(AppliedTo(st)(StartScene(st, SceneAction)))
	must(AppliedTo(st)(DismissBanner(st, 7)))

	again, err := DismissBanner(st, 7)
	if err != nil || len(again) != 0 {
		t.Errorf("a faixa já recolhida decidiu %v (erro %v), e não há o que recolher", again, err)
	}
	if err := (BannerFolded{KnightID: 7}).applyTo(st); err == nil {
		t.Error("o fato que recolhe a faixa já recolhida foi aceito")
	}
}

// A vez seguinte começa cheia: o "uma ação só" é de quem estava enjoado.
func TestRefreshingTheTurnDropsTheOneActionLimit(t *testing.T) {
	st := EmptyRuntimeState()
	st.Scene = &Scene{Kind: SceneAction, OneActionOnly: true}
	RefreshTurn(st)
	if st.Scene.OneActionOnly {
		t.Error("a vez nova herdou o limite do enjoado da anterior")
	}
}
