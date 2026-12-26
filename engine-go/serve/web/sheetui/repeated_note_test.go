package sheetui

import (
	"testing"

	"t20engine/domain/engine"
)

// A PARCELA da conta não repete o nome de quem a deu: "Cáustica (cena)" em cima e "Cáustica" embaixo é a mesma coisa duas vezes.
func TestTheSumDoesNotRepeatTheNameOfTheSource(t *testing.T) {
	terms := withContributions(nil, 3, []engine.BreakdownContribution{
		{Source: "Cáustica (cena)", Note: "Cáustica", Amount: 2},
		{Source: "Capa", Note: "contra o frio", Amount: 1},
	})
	if len(terms) != 2 || terms[0].Note != "" || terms[1].Note != "contra o frio" {
		t.Errorf("as parcelas saíram %+v: só a nota que repete a procedência se cala", terms)
	}
}
