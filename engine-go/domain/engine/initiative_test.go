package engine

import "testing"

func TestTheInitiativeBonusIsTheExpertiseTotal(t *testing.T) {
	sheet := ComputedSheet{Expertises: []ExpertiseBreakdown{
		{Name: "Atletismo", Total: 12},
		{Name: "Iniciativa", Total: 8},
		{Name: "Percepção", Total: 5},
	}}
	if bonus := InitiativeTotal(sheet); bonus != 8 {
		t.Errorf("o bônus deu %d, e a perícia Iniciativa desta ficha soma 8", bonus)
	}
}

// ZERO é resposta, e não falha: ficha sem classe não tem perícia computada, e
// recusar deixaria o jogador fora da fila por causa de uma ficha incompleta.
func TestASheetWithoutTheExpertiseRollsTheBareD20(t *testing.T) {
	if bonus := InitiativeTotal(ComputedSheet{}); bonus != 0 {
		t.Errorf("a ficha sem perícia nenhuma deu %d, e o d20 pelado vale", bonus)
	}
	noInitiative := ComputedSheet{Expertises: []ExpertiseBreakdown{{Name: "Atletismo", Total: 12}}}
	if bonus := InitiativeTotal(noInitiative); bonus != 0 {
		t.Errorf("a ficha sem Iniciativa deu %d", bonus)
	}
}
