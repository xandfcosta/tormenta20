package sheet

import (
	"strings"
	"testing"
)

// O druida escolhe o Companheiro Animal quantas vezes quiser, mas "companheiros diferentes" (p61). Para a ficha o
// tipo é a única identidade do companheiro, então dois do mesmo tipo são o mesmo escolhido duas vezes — e a
// recusa também evita a pergunta, que o livro não responde, de se os dois bônus se acumulam (decisão do dono).
func TestTheDruidCannotTakeTwoCompanionsOfTheSameType(t *testing.T) {
	druid := func(picks string) CharacterDTO {
		return CharacterDTO{
			Level: 9, Charisma: 1,
			Classes:      []ClassDTO{{ClassName: "Druida", Level: 9}},
			ClassPowers:  `["class.druida.companheiro-animal"]`,
			PowerChoices: `{"class.druida.companheiro-animal":` + picks + `}`,
		}
	}
	if err := WithChoicesValid(druid(`["guardiao","combatente"]`)); err != nil {
		t.Fatalf("o controle já reprova — dois tipos diferentes: %v", err)
	}
	err := WithChoicesValid(druid(`["guardiao","guardiao"]`))
	if err == nil {
		t.Fatal("dois guardiões passaram; a p61 pede companheiros diferentes")
	}
	if !strings.Contains(err.Error(), "Guardião") {
		t.Errorf("a recusa %q não diz qual tipo repetiu", err)
	}
}
