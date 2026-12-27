package engine

import (
	"strings"
	"testing"
)

// O TESTE, que é a mecânica BASE do livro (p220-221).
//
//	"Um teste é uma rolagem de 1d20 + um modificador. Você passa no teste se este
//	 resultado for igual ou maior que a CD." (p220)
//
//	"Ao fazer um teste, um 20 natural (quando o resultado do d20 é 20) sempre é
//	 um sucesso, e um 1 natural (quando o resultado do d20 é 1) sempre é uma
//	 falha, não importando o valor a ser alcançado." (p221)
//
// A SOMA NÃO É O QUE SE PRENDE AQUI — `d20 + modificador` é aritmética, e um
// caso que a afirmasse estaria testando o compilador. O que esta regra carrega é
// o que a página diz ALÉM da soma: o d20 é um dado de 1 a 20, e os dois extremos
// dele não dependem de CD nenhuma.
//
// O NATURAL É DO DADO e não do total, e é essa a distinção inteira: um +19 que
// rolou 1 falha, e um −3 que rolou 20 passa.

// O D20 RECEBIDO É CONFERIDO, e é a mesma linha do `d20Of` do ataque: um número
// fora de 1..20 não é um dado, é um pedido montado à mão — e esta fatia ACEITA o
// valor que a mesa digitou, então a porta é mais larga do que a do ataque.
func TestADieOutsideOneToTwentyIsNotADie(t *testing.T) {
	for _, fora := range []int{0, 21, -1, 100} {
		if _, err := ResolveSkillTest(7, fora); err == nil {
			t.Errorf("o d20 %d foi aceito, e um d20 vai de 1 a 20", fora)
		} else if !strings.Contains(err.Error(), "d20") {
			t.Errorf("a recusa do %d não falou do d20: %v", fora, err)
		}
	}
	// O CONTROLE: as duas pontas VÁLIDAS passam. Sem ele, uma função que
	// recusasse tudo passaria no laço acima.
	for _, dentro := range []int{1, 20} {
		if _, err := ResolveSkillTest(7, dentro); err != nil {
			t.Errorf("o d20 %d foi recusado: %v", dentro, err)
		}
	}
}

// O NATURAL É DO DADO, e o modificador é o que separa as duas leituras: um 20 com −3 é natural com total 17, e um
// total 20 que saiu de um 13 não é. O 1 natural de quem tem +19 também soma 20, e continua sendo 1 natural.
func TestTheNaturalIsAboutTheDieAndNotTheTotal(t *testing.T) {
	for _, c := range []struct {
		name                string
		modifier, die       int
		total               int
		natural20, natural1 bool
	}{
		{"o 20 natural de quem tem −3", -3, 20, 17, true, false},
		{"o total 20 que saiu de um d20 13", 7, 13, 20, false, false},
		{"o 1 natural de quem tem +19", 19, 1, 20, false, true},
		{"o teste comum não é natural de nada", 7, 14, 21, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := ResolveSkillTest(c.modifier, c.die)
			if err != nil {
				t.Fatalf("resolver: %v", err)
			}
			if got.Roll != c.die || got.Modifier != c.modifier || got.Total != c.total {
				t.Errorf("a conta veio %+v, e %d + %d é %d", got, c.die, c.modifier, c.total)
			}
			if got.Natural20 != c.natural20 || got.Natural1 != c.natural1 {
				t.Errorf("20 natural %v e 1 natural %v; want %v e %v", got.Natural20, got.Natural1, c.natural20, c.natural1)
			}
		})
	}
}
