package book

import (
	"testing"

	"t20engine/domain/engine"
)

// A LINHA DE EFEITO QUE O USAR GRAVA é do livro, pela espécie da concessão: o efeito ativo grava os modificadores
// do uso; a chamada e a forma do parceiro gravam a linha vazia, que É a presença; a reserva de PV, a declaração e a
// ativação sem concessão não gravam linha nenhuma — quem as aplica é outro caminho.
func TestTheUseWritesTheEffectLineItsGrantSays(t *testing.T) {
	used := []engine.Modifier{{Target: engine.ModifierTarget{K: "defense"}, Amount: 2}}
	for _, c := range []struct {
		id         string
		writes     bool
		withTheUse bool
	}{
		{"class.bucaneiro.en-garde", true, true},
		{"class.paladino.caminho-montaria-sagrada", true, false},
		{"class.inventor.homunculo", true, false},
		{"class.cavaleiro.armadura-da-honra", false, false},
		{"class.guerreiro.ambidestria", false, false},
		{"class.inventor.invencao-potente", false, false},
	} {
		spec := ActivationOf(c.id, "")
		if spec == nil {
			t.Fatalf("a ativação %q sumiu do catálogo", c.id)
		}
		line, writes := spec.EffectLine(used)
		if writes != c.writes {
			t.Errorf("%s grava linha de efeito %v; want %v", c.id, writes, c.writes)
			continue
		}
		if writes && c.withTheUse && len(line) != len(used) {
			t.Errorf("%s gravou %+v; o efeito ativo grava os modificadores do uso", c.id, line)
		}
		if writes && !c.withTheUse && (line == nil || len(line) != 0) {
			t.Errorf("%s gravou %+v; a presença do parceiro é a linha vazia, e não nula", c.id, line)
		}
	}
}
