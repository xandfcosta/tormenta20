package book

import "testing"

// O aprimoramento que só a escolha do poder faz existir (a coruja do Familiar, p38) leva a opção no nome, como a
// tela a escreve: pelo NOME da opção, e não pelo id, que perde o acento ("falcao"). E entre parênteses, porque a
// linha do diálogo de conjurar já junta o nome à descrição com dois-pontos.
func TestThePickedAugmentIsNamedByTheOptionName(t *testing.T) {
	choice := &PowerChoice{Options: []PowerChoiceOption{{ID: "falcao", Name: "Falcão"}}}
	got := powerAugment("class.arcanista.familiar", "Familiar", choice, SpellAugment{WhenPicked: "falcao"})
	if got.Name != "Familiar (falcão)" {
		t.Errorf("o aprimoramento do falcão se chama %q; want %q", got.Name, "Familiar (falcão)")
	}
}
