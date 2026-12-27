package api

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// O COMANDO DA MESA RESPONDE SÓ OS SINAIS, e quem entrega a cena é o fluxo.
//
// O fluxo acorda em todo gesto (o piso `SessionChanged` do `respondGm`) e manda
// só a região que mudou. Uma resposta que trouxesse a Mesa inteira desenharia o
// gesto duas vezes — eram ~353 KB por clique, e no arrasto do pincel, por casa
// cruzada. Decisão do dono: o gesto do mestre depende do fluxo de pé.
func TestATableCommandRepliesOnlyItsSignals(t *testing.T) {
	cases := []struct {
		name, path, body string
		refused          bool
	}{
		{"o gesto avulso", "/iniciativa/por-no-mapa", "{}", false},
		{"a recusa, sem tabuleiro para pintar", "/tabuleiro/terreno", stroke("dificil", 1, 1, 3, 1), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newSceneFixture(t)
			reply := f.posts(t, f.gm, f.tableUrl()+c.path, c.body)
			// O CONTROLE: a resposta chegou e diz se houve recusa. Sem ele, uma
			// resposta vazia passaria por "não trouxe a cena".
			if refusal := tableRefusal(t, reply); (refusal != "") != c.refused {
				t.Fatalf("%s respondeu com a recusa %q, e recusar devia ser %v", c.path, refusal, c.refused)
			}
			if strings.Contains(reply, "datastar-patch-elements") {
				t.Errorf("a resposta de %s trouxe HTML da cena (%d bytes): quem desenha é o fluxo", c.path, len(reply))
			}
		})
	}
}

// O GESTO CONTÍNUO também: o pincel publica a cada casa, e o fluxo já desenha cada uma.
func TestTheBrushStrokeRepliesOnlyItsSignals(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	reply := f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/terreno", stroke("dificil", 1, 1, 3, 1))
	if !strings.Contains(reply, "command_error") {
		t.Fatalf("a resposta do pincel não trouxe o sinal da recusa:\n%.300s", reply)
	}
	if strings.Contains(reply, "datastar-patch-elements") {
		t.Errorf("a resposta do pincel trouxe HTML (%d bytes): quem desenha é o fluxo", len(reply))
	}
}

// O GESTO CHEGA À TELA DE QUEM CLICOU PELO FLUXO DELA, na hora: é a metade que a
// resposta sem cena passou a depender. O avanço da cena é o botão mais clicado
// da sessão, e o mestre que inicia a cena tem de ver o "Encerrar a cena".
func TestTheGestureReachesTheClickersOwnStream(t *testing.T) {
	f := newSceneFixture(t)
	srv := liveServer(t, f)
	table := opensStream(t, srv, f, f.gm, f.tableUrl()+"/fluxo")
	// O CONTROLE: a cena nasce fechada. Sem ele, "Encerrar a cena" depois não
	// distinguiria o gesto de uma tela que já estava assim.
	table.waitsFor(t, 3*time.Second, "a Mesa do mestre não desenhou a cena fechada", containing("Iniciar uma cena de Ação"))

	f.posts(t, f.gm, f.tableUrl()+"/cena/iniciar/acao", "{}")
	table.waitsFor(t, eventReach, "o mestre iniciou a cena e a tela dele não a mostrou aberta", containing("Encerrar a cena"))
}

// framesUntil devolve todo quadro lido até um satisfazer `wanted`, com ele, ou reprova com `what` no prazo.
func (s *liveStream) framesUntil(t *testing.T, within time.Duration, what string, wanted func(frame string) bool) []string {
	t.Helper()
	var read []string
	s.waitsFor(t, within, what, func(frame string) bool {
		read = append(read, frame)
		return wanted(frame)
	})
	return read
}

// framesUntilQueued põe `name` na fila e devolve todo quadro lido até a fila com esse nome chegar.
//
// Quem procura um quadro que NÃO deve chegar usa o nome como marca de fim: o fluxo escreve as regiões em ordem, uma
// passada depois da outra, então a fila com um nome posto DEPOIS da passada medida prova que a passada inteira já foi
// lida. Parar no primeiro quadro esperado deixaria de ler as regiões que vêm depois dele, e esperar um silêncio
// deixaria o resultado por conta da máquina.
func (s *liveStream) framesUntilQueued(t *testing.T, f sceneFixture, name string) []string {
	t.Helper()
	if _, err := f.s.tableHost().Sessions().JoinQueue(t.Context(), f.sessionID, npc(name, 1)); err != nil {
		t.Fatalf("pôr %q na fila: %v", name, err)
	}
	return s.framesUntil(t, 3*time.Second, "a fila com "+name+" não chegou", func(frame string) bool {
		return strings.Contains(frame, `id="table-tracker"`) && strings.Contains(frame, name)
	})
}

// anyFrame diz se algum quadro traz a região `id`.
func anyFrame(frames []string, id string) bool {
	return slices.ContainsFunc(frames, containing(`id="`+id+`"`))
}

// A CASA PINTADA CHEGA PELO FLUXO, e só a região do mapa: o acervo, a maior região
// da Mesa, não muda quando alguém pinta, e o hash do fluxo a cala.
func TestTheBrushStrokeReachesTheStreamAlone(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	table := opensStream(t, liveServer(t, f), f, f.gm, f.tableUrl()+"/fluxo")
	// O CONTROLE: a carga fria traz o acervo, então a ausência dele depois do traço é resposta.
	if !anyFrame(table.framesUntilQueued(t, f, "Fim da carga"), "table-archive") {
		t.Fatal("a carga fria não trouxe o acervo: a ausência dele depois do traço não provaria nada")
	}

	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/terreno", stroke("dificil", 1, 1, 3, 1))
	after := table.framesUntil(t, eventReach, "a casa pintada não chegou ao mapa pelo fluxo", func(frame string) bool {
		return strings.Contains(frame, `id="table-board"`) && strings.Contains(frame, "board-difficult")
	})
	after = append(after, table.framesUntilQueued(t, f, "Fim do traço")...)
	if anyFrame(after, "table-archive") {
		t.Error("o traço repintou o acervo, que não muda ao pintar uma casa")
	}
}
