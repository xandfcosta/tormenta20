package sheet

import (
	"strings"
	"testing"
)

// O familiar coruja (p38): ao lançar uma magia de alcance toque, 1 PM a leva a alcance curto. É um aprimoramento do
// poder Familiar no diálogo de conjurar, como a Magia Pungente, e só com a coruja escolhida.
func TestTheOwlFamiliarIsAnAugmentOfTheTouchSpell(t *testing.T) {
	arcanist := func(species string) CharacterDTO {
		return CharacterDTO{
			Classes:      []ClassDTO{{ClassName: "Arcanista", Level: 5}},
			ClassPowers:  `["class.arcanista.familiar"]`,
			PowerChoices: `{"class.arcanista.familiar":["` + species + `"]}`,
		}
	}
	owl := powerLocksOf(t, arcanist("coruja"), "tranca-arcana")
	lock, listed := owl["Familiar: coruja"]
	if !listed || lock != "" {
		t.Fatalf("a coruja na Tranca Arcana, de toque: listada %v, trava %q; a magia de toque aceita a coruja (%v)", listed, lock, owl)
	}
	if lock := powerLocksOf(t, arcanist("coruja"), "alterar-tamanho")["Familiar: coruja"]; !strings.Contains(lock, "toque") {
		t.Errorf("a coruja numa magia de alcance curto trava com %q, e ela só vale na de toque", lock)
	}
	pm, refusal := CasterOf(arcanist("coruja")).Spell("tranca-arcana").AugmentPrice(nil, []PowerAugmentPick{{PowerID: "class.arcanista.familiar", Stacks: 1}})
	if refusal != "" || pm != 1 {
		t.Errorf("a coruja custa %d PM (recusa %q); o livro cobra 1", pm, refusal)
	}
	if _, listed := powerLocksOf(t, arcanist("gato"), "tranca-arcana")["Familiar: coruja"]; listed {
		t.Error("o familiar gato oferece o alcance da coruja")
	}
}
