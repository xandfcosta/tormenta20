package table

import (
	"testing"

	"t20engine/domain/engine"
)

// Os guardas da SETA em TRÊS faixas.
//
// O pedido do dono: *"mostrar a distância possível em amarelo, em azul quando
// ultrapassa o deslocamento e está gastando a ação principal, e vermelho quando
// extrapola ambas"*. O livro dá os dois limiares (T20 p233: "Você pode trocar sua
// ação padrão por uma ação de movimento, para fazer duas ações de movimento, mas
// não pode fazer o inverso"), e não há terceira ação de movimento — então o teto
// é exatamente 2× o deslocamento.
//
// O que estes guardas prendem é o NÚMERO: em que ponto do plano cada cor começa.
// Se o fio azul é azul mesmo, quem responde é a folha de estilo e o olho.

func squaresAt(pairs ...[2]int) []engine.Square {
	qs := make([]engine.Square, len(pairs))
	for i, p := range pairs {
		qs[i] = engine.Square{X: p[0], Y: p[1]}
	}
	return qs
}

func brejoEm(pares ...[2]int) engine.MoveTerrain {
	hard := map[engine.Square]bool{}
	for _, q := range squaresAt(pares...) {
		hard[q] = true
	}
	return engine.MoveTerrain{Difficult: hard}
}

// ONDE CADA COR COMEÇA. Com deslocamento 6, o ouro acaba no centro da casa em que a ação de movimento acaba, o azul
// em que a ação padrão também acaba (12), e o resto é vermelho, porque não há terceira ação de movimento.
func TestTheArrowChangesColorWhereEachActionEnds(t *testing.T) {
	for _, c := range []struct {
		name            string
		folds           []engine.Square
		costs           []int
		budget          int
		gold, blue, red string
	}{
		{"cabe justo na ação de movimento", squaresAt([2]int{0, 0}, [2]int{6, 0}), []int{6}, 6,
			"M 0.5 0.5 L 6 0.5", "", ""},
		{"nove casas gastam a ação padrão", squaresAt([2]int{0, 0}, [2]int{9, 0}), []int{9}, 6,
			"M 0.5 0.5 L 6.5 0.5", "M 6.5 0.5 L 9 0.5", ""},
		// As duas viradas caem na MESMA perna: um corte em cadeia, o segundo sobre o resto do primeiro, trocaria as
		// cores de lugar com a linha ainda saindo.
		{"vinte casas passam das duas ações", squaresAt([2]int{0, 0}, [2]int{20, 0}), []int{20}, 6,
			"M 0.5 0.5 L 6.5 0.5", "M 6.5 0.5 L 12.5 0.5", "M 12.5 0.5 L 20 0.5"},
		// A ponta para meia casa antes do centro, medida ao longo da linha: 4,5 − 0,5/√2.
		{"quatro diagonais custam oito (p238)", squaresAt([2]int{0, 0}, [2]int{4, 4}), []int{8}, 6,
			"M 0.5 0.5 L 3.5 3.5", "M 3.5 3.5 L 4.146 4.146", ""},
		// As viradas em pernas diferentes: sem as dobras do miolo, o azul viraria uma reta por cima do mapa.
		{"o azul atravessa a dobra", squaresAt([2]int{0, 0}, [2]int{8, 0}, [2]int{8, 8}), []int{8, 8}, 6,
			"M 0.5 0.5 L 6.5 0.5", "M 6.5 0.5 L 8.5 0.5 L 8.5 4.5", "M 8.5 4.5 L 8.5 8"},
		// A perna custa 9 por causa do brejo (p238), e a ação de movimento paga dois terços dela: a virada segue o
		// NÚMERO escrito na seta, e não a casa em que a peça para, que é a da trilha.
		{"o brejo encurta o ouro pelo custo", squaresAt([2]int{0, 0}, [2]int{6, 0}), []int{9}, 6,
			"M 0.5 0.5 L 4.5 0.5", "M 4.5 0.5 L 6 0.5", ""},
		// Sem vez não há ação padrão para trocar: azul e vermelho inventariam um teto que a cena não tem.
		{"fora de combate não há faixa", squaresAt([2]int{0, 0}, [2]int{40, 0}), []int{40}, -1,
			"M 0.5 0.5 L 40 0.5", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			gold, blue, red := moveWires(c.folds, c.costs, c.budget)
			for _, wire := range []struct{ color, got, want string }{
				{"ouro", gold, c.gold}, {"azul", blue, c.blue}, {"vermelho", red, c.red},
			} {
				if wire.got != wire.want {
					t.Errorf("o %s saiu %q, queria %q", wire.color, wire.got, wire.want)
				}
			}
		})
	}
}

// O RÓTULO conta o que a perna CUSTA, e não a distância geométrica dela.
//
// Decisão do dono, tomada com este caso na mão: quatro casas de brejo custam 8
// quadrados, que são 12,0m — enquanto a régua, que ignora terreno de propósito
// ("uma flecha não atravessa o brejo mais devagar"), diria 6,0m para a mesma
// linha. A divergência é aceita porque o metro do rótulo precisa ser o mesmo
// metro do deslocamento: é ele que explica onde cada cor começa.
func TestTheLegLabelCountsTheCostAndNotTheGeometry(t *testing.T) {
	folds := squaresAt([2]int{0, 0}, [2]int{4, 0})
	swamp := brejoEm([2]int{1, 0}, [2]int{2, 0}, [2]int{3, 0}, [2]int{4, 0})

	legs := moveLegs(folds, legsCosts(folds, swamp))

	if len(legs) != 1 {
		t.Fatalf("uma perna virou %d rótulos", len(legs))
	}
	if legs[0].Label != "12,0m" {
		t.Errorf("o rótulo saiu %q; quatro casas de brejo custam 8 quadrados, que são 12,0m", legs[0].Label)
	}
	if legs[0].MidX != 2.5 || legs[0].MidY != 0.5 {
		t.Errorf("o rótulo pousou em (%v,%v), esperado no meio da perna", legs[0].MidX, legs[0].MidY)
	}
}

// Uma perna por dobra, e o rótulo de cada uma no meio DELA.
//
// Sem isto, uma polilinha ganharia um número só — e o pedido é a distância
// "entre paradas", que é justamente o que uma soma esconde.
func TestEachLegGetsItsOwnLabel(t *testing.T) {
	folds := squaresAt([2]int{0, 0}, [2]int{2, 0}, [2]int{2, 4})

	legs := moveLegs(folds, legsCosts(folds, engine.MoveTerrain{}))

	if len(legs) != 2 {
		t.Fatalf("duas pernas viraram %d rótulos", len(legs))
	}
	if legs[0].Label != "3,0m" || legs[1].Label != "6,0m" {
		t.Errorf("os rótulos saíram %q e %q, esperados 3,0m e 6,0m", legs[0].Label, legs[1].Label)
	}
	if legs[1].MidX != 2.5 || legs[1].MidY != 2.5 {
		t.Errorf("o segundo rótulo pousou em (%v,%v), esperado no meio da segunda perna", legs[1].MidX, legs[1].MidY)
	}
}

// A FRASE DO RODAPÉ nomeia as ações, que é a pergunta que o dono pôs primeiro:
// "se eles precisam gastar a ação de movimento e a ação principal".
//
// Ela é a mesma leitura das cores, em palavras — quem não distingue azul de
// vermelho no mapa lê aqui.
func TestTheFooterNamesTheActionsSpent(t *testing.T) {
	cases := []struct {
		cost, budget int
		sentence     string
	}{
		{cost: 4, budget: 6, sentence: "ação de movimento"},
		{cost: 6, budget: 6, sentence: "ação de movimento"},
		{cost: 7, budget: 6, sentence: "ação de movimento + ação principal"},
		{cost: 12, budget: 6, sentence: "ação de movimento + ação principal"},
		{cost: 13, budget: 6, sentence: "não cabe no turno"},
	}
	for _, c := range cases {
		if got := spentActions(&moveView{Cost: c.cost, Budget: c.budget}); got != c.sentence {
			t.Errorf("custo %d sobre deslocamento %d disse %q, esperado %q", c.cost, c.budget, got, c.sentence)
		}
	}
}

// A LEGENDA mostra as TRÊS faixas e acende a da vez.
//
// O dono: *"não tem um modo do usuário saber o que as cores indicam"*. Mostrar
// só a faixa ativa ensinaria a cor do momento e esconderia a escala — quem nunca
// passou do deslocamento não descobriria o azul, que é a informação que muda a
// decisão. Por isso o guarda prende as duas metades: que as três SAEM, e que
// exatamente uma está acesa.
func TestTheLegendShowsTheThreeBandsAndLightsTheCurrentOne(t *testing.T) {
	cases := []struct {
		cost, budget, lit int
	}{
		{cost: 4, budget: 6, lit: 0},
		{cost: 7, budget: 6, lit: 1},
		{cost: 13, budget: 6, lit: 2},
	}
	for _, c := range cases {
		caption := moveLegend(&moveView{Cost: c.cost, Budget: c.budget})
		if len(caption) != 3 {
			t.Fatalf("custo %d: a legenda saiu com %d faixas, e a escala tem três", c.cost, len(caption))
		}
		lit := 0
		for i, f := range caption {
			if !f.Active {
				continue
			}
			lit++
			if i != c.lit {
				t.Errorf("custo %d sobre deslocamento %d acendeu a faixa %d, esperada a %d", c.cost, c.budget, i, c.lit)
			}
		}
		if lit != 1 {
			t.Errorf("custo %d acendeu %d faixas, e a leitura só faz sentido com uma", c.cost, lit)
		}
	}
}

// A LEGENDA e a FRASE dizem a mesma coisa, porque saem da mesma lista.
//
// Sem isto, as duas envelhecem separadas — e o pior sintoma possível é a tela
// dizendo "gasta a ação principal" ao lado de uma bolinha que diz outra coisa.
func TestTheLitLegendAndTheSentenceAreTheSameText(t *testing.T) {
	m := &moveView{Cost: 8, Budget: 6}

	for _, f := range moveLegend(m) {
		if f.Active && f.Text != spentActions(m) {
			t.Errorf("a legenda acesa diz %q e a frase diz %q", f.Text, spentActions(m))
		}
	}
}
