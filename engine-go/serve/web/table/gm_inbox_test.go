package table

import "testing"

// O QUE ESPERA O MESTRE e o que só está em andamento (ver GLOSSARY, **pedido**). O sino conta o primeiro, e uma
// conta que incluísse o segundo nunca voltaria a zero com um teste estendido aberto.
func TestTheBellCountsOnlyWhatTheGmCanAnswer(t *testing.T) {
	gm := func(change func(*View)) View {
		v := View{GM: &viewGm{}}
		change(&v)
		return v
	}
	cases := []struct {
		name string
		view View
		want int
	}{
		{"a mesa parada", gm(func(*View) {}), 0},
		{"o ataque para julgar", gm(func(v *View) { v.Attack = &attackProposal{Stage: stageJudge} }), 1},
		{"a manobra para decidir", gm(func(v *View) { v.Attack = &attackProposal{Stage: stageManeuver} }), 1},
		{"o ataque à espera do dano, que é de quem atacou", gm(func(v *View) { v.Attack = &attackProposal{Stage: stageDamage} }), 0},
		{"o dano para confirmar", gm(func(v *View) { v.Attack = &attackProposal{Stage: stageConfirm} }), 1},
		{"o ataque encerrado", gm(func(v *View) { v.Attack = &attackProposal{Stage: stageSettled} }), 0},
		{"o teste de quem sangra", gm(func(v *View) { v.Bleeding = &bleedingView{Die: "d20", CanAnswer: true} }), 1},
		{"o teste já respondido, só com a frase", gm(func(v *View) { v.Bleeding = &bleedingView{Line: "estabilizou"} }), 0},
		{"dois Estandartes são um pedido", gm(func(v *View) { v.Banners = []bannerBand{{Done: "/a"}, {Done: "/b"}} }), 1},
		{"o movimento proposto", gm(func(v *View) { v.Board.Movement = &moveView{Mine: true, TokenID: "p1"} }), 1},
		{"o ataque e o movimento juntos", gm(func(v *View) {
			v.Attack = &attackProposal{Stage: stageJudge}
			v.Board.Movement = &moveView{Mine: true, TokenID: "p1"}
		}), 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := requestsWaiting(c.view); got != c.want {
				t.Errorf("o sino conta %d, e devia contar %d", got, c.want)
			}
		})
	}
}

// A CHAVE do pedido muda quando ele PEDE OUTRA COISA, e só então: é ela que faz o aviso aparecer. O dano rolado
// pede uma confirmação que o julgamento não pedia; mais uma parada no mesmo movimento não pede nada de novo.
func TestARequestIsNewOnlyWhenItAsksSomethingElse(t *testing.T) {
	judge, confirm := attackRequestKey(&attackProposal{Stage: stageJudge}), attackRequestKey(&attackProposal{Stage: stageConfirm})
	if judge == "" || judge == confirm {
		t.Errorf("o dano rolado não reabre o aviso: julgar tem a chave %q e confirmar tem %q", judge, confirm)
	}
	if one, two := moveRequestKey(&moveView{Mine: true, TokenID: "p1", Cost: 2}), moveRequestKey(&moveView{Mine: true, TokenID: "p1", Cost: 5}); one == "" || one != two {
		t.Errorf("mais uma parada reabre o aviso do mesmo movimento: %q virou %q", one, two)
	}
	if moveRequestKey(&moveView{Mine: true, TokenID: "p1"}) == moveRequestKey(&moveView{Mine: true, TokenID: "p2"}) {
		t.Error("o movimento de outra peça não reabre o aviso")
	}
}

// DOIS QUE SANGRAM em vezes seguidas pedem o mesmo d20, e são dois testes: o segundo também avisa.
func TestTheNextOneBleedingIsANewRequest(t *testing.T) {
	first := bleedingRequestKey(&bleedingView{Line: "Ogro sangra", Die: "d20", CanAnswer: true})
	second := bleedingRequestKey(&bleedingView{Line: "Arcanista sangra", Die: "d20", CanAnswer: true})
	if first == "" || first == second {
		t.Errorf("o teste do segundo a sangrar não reabre o aviso: os dois têm a chave %q", first)
	}
}
