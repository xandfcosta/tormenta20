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

// O Aprimorado escolhe o par "companheiro:tipo novo" (p62): o companheiro tem de ser um que o druida tem, e o
// tipo novo, um tipo que ele ainda não é.
func TestTheImprovedCompanionPairsAnOwnedCompanionWithANewType(t *testing.T) {
	druid := func(pick string) CharacterDTO {
		return CharacterDTO{
			Level: 7, Charisma: 1,
			Classes:     []ClassDTO{{ClassName: "Druida", Level: 7}},
			ClassPowers: `["class.druida.companheiro-animal","class.druida.companheiro-animal-aprimorado"]`,
			PowerChoices: `{"class.druida.companheiro-animal":["guardiao"],` +
				`"class.druida.companheiro-animal-aprimorado":["` + pick + `"]}`,
		}
	}
	if err := WithChoicesValid(druid("guardiao:combatente")); err != nil {
		t.Fatalf("o controle já reprova — guardião que recebe combatente: %v", err)
	}
	// A recusa diz o valor e os pares que a ficha pode escolher, com o rótulo da tela.
	for _, pick := range []string{"perseguidor:combatente", "guardiao:guardiao", "guardiao:dragao", "combatente"} {
		err := WithChoicesValid(druid(pick))
		if err == nil {
			t.Errorf("o Aprimorado aceitou %q", pick)
			continue
		}
		if !strings.Contains(err.Error(), pick) || !strings.Contains(err.Error(), "Guardião → Combatente") {
			t.Errorf("a recusa de %q não diz o valor e os pares da ficha: %v", pick, err)
		}
	}
}

// O Mágico só oferece os tipos mágicos, e o companheiro não está entre eles: o nome dele sai do Companheiro
// Animal, e não da opção crua.
func TestTheMagicalCompanionRefusalNamesTheCompanionByTheBook(t *testing.T) {
	dto := CharacterDTO{
		Level: 8, Charisma: 1,
		Classes:     []ClassDTO{{ClassName: "Druida", Level: 8}},
		ClassPowers: `["class.druida.companheiro-animal","class.druida.companheiro-animal-magico"]`,
		PowerChoices: `{"class.druida.companheiro-animal":["guardiao"],` +
			`"class.druida.companheiro-animal-magico":["perseguidor:medico"]}`,
	}
	err := WithChoicesValid(dto)
	if err == nil || !strings.Contains(err.Error(), "Guardião → Médico") {
		t.Errorf("a recusa do Mágico não nomeia o par pelo livro: %v", err)
	}
}
