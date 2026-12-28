package events

import (
	"sync"
	"testing"
	"time"
)

// O RECORTE é a regra deste pacote, e é o que se prende primeiro.
//
// Arranjar o resultado por ordem de chamada diria o que acontece COM quem
// recebe, e nada sobre QUEM recebe — que é justamente a decisão aqui. Um
// barramento que entrega a todo mundo passaria por qualquer teste que só
// afirmasse "o evento chegou".
func TestOnlyInterestedListenersReceive(t *testing.T) {
	var b Bus
	table7, to7 := b.Subscribe(OfSession(7))
	defer to7()
	table9, to9 := b.Subscribe(OfSession(9))
	defer to9()

	b.Publish(TurnAdvanced{SessionID: 7})

	select {
	case ev := <-table7.C:
		if _, ok := ev.(TurnAdvanced); !ok {
			t.Fatalf("a mesa 7 recebeu %T", ev)
		}
	default:
		t.Fatal("a mesa 7 não recebeu o turno da própria sessão")
	}
	select {
	case ev := <-table9.C:
		t.Fatalf("a mesa 9 recebeu %T de outra sessão", ev)
	default:
	}
}

// O interesse por PERSONAGEM atravessa a sessão, e é isso que faz a ficha dentro
// da mesa se atualizar quando o dono a edita de OUTRO lugar.
func TestCharacterInterestIgnoresSession(t *testing.T) {
	var b Bus
	sheet, stop := b.Subscribe(OfCharacter(14))
	defer stop()

	b.Publish(CharacterChanged{CharacterID: 14})

	select {
	case ev := <-sheet.C:
		if e, ok := ev.(CharacterChanged); !ok || e.CharacterID != 14 {
			t.Fatalf("chegou %#v", ev)
		}
	default:
		t.Fatal("quem escuta o personagem 14 não soube que ele mudou")
	}
}

// DOIS INTERESSES numa assinatura só — é como o stream da Mesa escuta a sessão e
// a própria ficha sem dois canais e dois `case`.
func TestOneSubscriptionWithTwoInterests(t *testing.T) {
	var b Bus
	sub, stop := b.Subscribe(OfSession(7), OfCharacter(14))
	defer stop()

	b.Publish(TurnAdvanced{SessionID: 7})
	b.Publish(CharacterChanged{CharacterID: 14})
	b.Publish(TurnAdvanced{SessionID: 8}) // de outra mesa: não é dela

	if n := len(sub.C); n != 2 {
		t.Fatalf("%d eventos na fila, esperado 2", n)
	}
}

// O VITAL de quem tem ficha alcança OS DOIS interesses com um evento só.
//
// O mestre fere pela fila, a mesa inteira precisa saber, e a ficha daquele
// jogador também — com UM evento, e não um canal por ouvinte.
func TestVitalsWithSheetReachBothTableAndSheet(t *testing.T) {
	var b Bus
	table, stopTable := b.Subscribe(OfSession(7))
	defer stopTable()
	sheet, stopSheet := b.Subscribe(OfCharacter(14))
	defer stopSheet()

	b.Publish(VitalsChanged{SessionID: 7, EntryID: "a", CharacterID: 14})

	if len(table.C) != 1 {
		t.Error("a mesa não soube do dano")
	}
	if len(sheet.C) != 1 {
		t.Error("a ficha do jogador ferido não soube do dano")
	}
}

// NPC não tem ficha, e o `CharacterID` zero não pode casar com ninguém.
//
// Sem esta regra, todo dano em monstro acordaria toda ficha do processo — o
// alvo zero casaria com um interesse zero, e é o tipo de defeito que só aparece
// como tráfego.
func TestNpcVitalsWakeNoSheet(t *testing.T) {
	var b Bus
	sheet, stop := b.Subscribe(OfCharacter(0))
	defer stop()

	b.Publish(VitalsChanged{SessionID: 7, EntryID: "ogro"})

	if n := len(sheet.C); n != 0 {
		t.Fatalf("%d eventos chegaram a um interesse de personagem zero", n)
	}
}

// A FILA CHEIA descarta e CONTA. O contrato é o dos canais que este barramento
// substituiu — o evento é a notícia, a verdade está no store —, mas o descarte
// deixa de ser invisível.
func TestFullQueueDropsAndCounts(t *testing.T) {
	var b Bus
	sub, stop := b.Subscribe(OfSession(7))
	defer stop()

	for i := 0; i < queueSize+3; i++ {
		b.Publish(BoardChanged{SessionID: 7})
	}

	if n := len(sub.C); n != queueSize {
		t.Errorf("%d eventos na fila, e ela tem %d lugares", n, queueSize)
	}
	if p := sub.Dropped(); p != 3 {
		t.Errorf("%d descartados, esperado 3 — descarte que não se conta é descarte invisível", p)
	}
}

// O leitor lento NÃO segura quem escreve. É a garantia que os três canais
// originais documentam, e a que não se pode perder na troca.
func TestSlowListenerDoesNotBlockTheWriter(t *testing.T) {
	var b Bus
	_, stop := b.Subscribe(OfSession(7))

	published := make(chan struct{})
	go func() {
		for i := 0; i < 1000; i++ {
			b.Publish(BoardChanged{SessionID: 7})
		}
		close(published)
	}()

	// Sem ninguém drenando a fila: se `Publish` bloqueasse, a suíte inteira
	// travava até o timeout do `go test` em vez de reprovar ESTE teste.
	// O `stop` fica fora de `defer`: ele pega o mesmo mutex que um `Publish`
	// travado segura, e o `t.Fatal` ficaria preso nele.
	select {
	case <-published:
		stop()
	case <-time.After(5 * time.Second):
		t.Fatal("Publish bloqueou com um ouvinte que não drena: 1000 publicações não terminaram em 5s")
	}
}

// A BAIXA limpa o registro. Sem ela, cada aba fechada deixa um canal para sempre
// e o `Publish` percorre uma lista que só cresce.
func TestUnsubscribeRemovesTheListener(t *testing.T) {
	var b Bus
	_, stop := b.Subscribe(OfSession(7))
	if n := b.Listeners(); n != 1 {
		t.Fatalf("%d ouvintes depois de assinar, esperado 1", n)
	}
	stop()
	if n := b.Listeners(); n != 0 {
		t.Errorf("%d ouvintes depois da baixa, esperado 0", n)
	}
}

// QUEM FICA RECEBE CADA EVENTO UMA VEZ ENQUANTO OUTRAS ABAS ENTRAM E SAEM. Sem a trava, a lista se reescreve no meio da
// entrega, e quem fica perde o evento ou o recebe repetido. A conta não depende do `-race`, que o portão não liga.
func TestTheListenerThatStaysGetsEachEventOnceWhileOthersComeAndGo(t *testing.T) {
	var b Bus
	// As que saem estão NA FRENTE de quem fica: é a saída delas que muda a posição dele na lista.
	const inFront = 2_000
	leaving := make([]func(), inFront)
	for i := range leaving {
		_, leaving[i] = b.Subscribe(OfSession(8))
	}
	stays, stop := b.Subscribe(OfSession(7))
	defer stop()

	var tabs sync.WaitGroup
	tabs.Go(func() {
		for _, leave := range leaving {
			leave()
		}
	})
	// Duas entrando ao mesmo tempo: é o par de entradas que se atropela sem a trava.
	for range 2 {
		tabs.Go(func() {
			for range inFront {
				_, leave := b.Subscribe(OfSession(8))
				leave()
			}
		})
	}
	const published = 2_000
	for range published {
		b.Publish(TurnAdvanced{SessionID: 7})
	}
	tabs.Wait()

	if got := int64(len(stays.C)) + stays.Dropped(); got != published {
		t.Errorf("quem ficou viu %d eventos, entre a fila e os descartados, e saíram %d", got, published)
	}
	if n := b.Listeners(); n != 1 {
		t.Errorf("sobraram %d ouvintes, e só um ficou", n)
	}
}
