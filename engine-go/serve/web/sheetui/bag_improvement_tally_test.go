package sheetui

import (
	"testing"

	"t20engine/domain/engine"
)

// O item específico já paga no preço dele as melhorias que traz: a segunda custa a diferença da tabela. A melhoria da mesa ocupa
// vaga e não tem preço.
func TestTheTallyDiscountsWhatTheItemAlreadyBrings(t *testing.T) {
	ofTheTable := engine.TableImprovementPrefix + "1"
	for _, c := range []struct {
		name         string
		builtIn      int
		improvements []string
		slots, price string
		full         bool
	}{
		{"uma no item específico que traz uma", 1, []string{"melhoria-cruel"}, "2 de 4 melhorias · 1 já no item", "T$ 2700", false},
		{"nenhuma no item específico", 1, nil, "1 de 4 melhorias · 1 já no item", "T$ 0", false},
		{"uma do livro e uma da mesa", 0, []string{"melhoria-cruel", ofTheTable}, "2 de 4 melhorias", "T$ 300", false},
		{"a da mesa toma a quarta vaga", 3, []string{ofTheTable}, "4 de 4 melhorias · 3 já no item", "T$ 0", true},
	} {
		got := tallyOf(itemSheet{BuiltInSlots: c.builtIn}, c.improvements, "")
		want := improvementTally{Slots: c.slots, Price: "Preço a mais no item: " + c.price, Full: c.full}
		if got != want {
			t.Errorf("%s: %+v; o esperado é %+v", c.name, got, want)
		}
	}
}
