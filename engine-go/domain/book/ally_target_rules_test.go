package book

import "testing"

// O ALIADO COMO ALVO (ALE-647, fatia 3, decisão do dono): a Cura pelas Mãos, a Coragem e a Libertação podem ter um
// aliado como alvo (p82-83), e é nelas que a Caridade corta. A Aura e a Égide alcançam aliados numa ÁREA, sem alvo,
// e ficam de fora; os julgamentos que marcam um inimigo também.
func TestTheAllyTargetedPaladinAbilitiesAreMarked(t *testing.T) {
	for id, want := range map[string]bool{
		"class.paladino.cura-pelas-maos-1d8-1-pv": true,
		"class.paladino.julgamento-coragem":       true,
		"class.paladino.julgamento-libertacao":    true,
		"class.paladino.aura-sagrada":             false,
		"class.paladino.julgamento-zelo":          false,
	} {
		spec := ActivationOf(id, "")
		if spec == nil {
			t.Fatalf("%s não está no catálogo de ativações", id)
		}
		if spec.AllyTarget != want {
			t.Errorf("%s marca aliado como alvo = %v; want %v", id, spec.AllyTarget, want)
		}
	}
}
