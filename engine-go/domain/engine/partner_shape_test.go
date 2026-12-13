package engine

import "testing"

// A FORMA DO PARCEIRO (decisão do dono): o Usar da forma guardiã grava um efeito de cena, e enquanto ele vive o
// Homúnculo é TAMBÉM guardião iniciante (p69). É o mesmo parceiro, com dois tipos, na mesma vaga.

// O Homúnculo (p69) é um ajudante iniciante; na forma guardiã ele soma os +2 na Defesa do guardião iniciante
// (p261) sem virar um segundo parceiro, e o fim do efeito o devolve a ajudante.
func TestTheGuardianShapeMakesTheHomunculusAlsoAGuardian(t *testing.T) {
	world := BookRuleset(primeBook(t))
	inventor := inventorWith(7, `["`+homunculus+`"]`, `{}`)
	if p := onlyPartner(t, world, inventor); p.Label() != "ajudante iniciante" || p.Absent || !p.InLimit {
		t.Fatalf("o Homúnculo fora da forma saiu %q (ausente %v, soma %v); ele é um ajudante iniciante sempre presente (p69)", p.Label(), p.Absent, p.InLimit)
	}
	shaped := summoned(inventor, homunculus, "scene")
	if p := onlyPartner(t, world, shaped); p.Label() != "ajudante guardião iniciante" || !p.InLimit {
		t.Errorf("o Homúnculo na forma guardiã saiu %q (soma %v); o livro o faz também guardião iniciante (p69)", p.Label(), p.InLimit)
	}
	without := world.ComputeSheet(inventor, nil).Defense.Total
	if with := world.ComputeSheet(shaped, nil).Defense.Total; with != without+2 {
		t.Errorf("a forma guardiã levou a Defesa de %d a %d; o guardião iniciante dá +2 (p261)", without, with)
	}
}
