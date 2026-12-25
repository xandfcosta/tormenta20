package sheet

import (
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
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
	lock, listed := owl["Familiar (coruja)"]
	if !listed || lock != "" {
		t.Fatalf("a coruja na Tranca Arcana, de toque: listada %v, trava %q; a magia de toque aceita a coruja (%v)", listed, lock, owl)
	}
	if lock := powerLocksOf(t, arcanist("coruja"), "alterar-tamanho")["Familiar (coruja)"]; !strings.Contains(lock, "toque") {
		t.Errorf("a coruja numa magia de alcance curto trava com %q, e ela só vale na de toque", lock)
	}
	pm, refusal := CasterOf(arcanist("coruja")).Spell("tranca-arcana").AugmentPrice(nil, []PowerAugmentPick{{PowerID: "class.arcanista.familiar", Stacks: 1}})
	if refusal != "" || pm != 1 {
		t.Errorf("a coruja custa %d PM (recusa %q); o livro cobra 1", pm, refusal)
	}
	if _, listed := powerLocksOf(t, arcanist("gato"), "tranca-arcana")["Familiar (coruja)"]; listed {
		t.Error("o familiar gato oferece o alcance da coruja")
	}
}

// O familiar borboleta (p38) sobe em +1 a CD dos testes de Vontade das magias de quem o tem. A linha da magia na
// aba Magias lê a CD pelo `SpellOnTheSheet.DC`, e é ele que tem de saber de que teste a magia é: o Sono (Vontade)
// sobe, e o Toque Vampírico (Fortitude) não.
func TestTheButterflyFamiliarRaisesTheDCOfTheWillSpellOnTheSheet(t *testing.T) {
	catalogs, err := book.EngineCatalogs()
	if err != nil {
		t.Fatalf("primar os catálogos: %v", err)
	}
	dcOf := func(species, spellID string) int {
		t.Helper()
		dto := CharacterDTO{
			Ruleset: engine.BookRuleset(catalogs), Classes: []ClassDTO{{ClassName: "Arcanista", Level: 5}},
			Intelligence: 4, ClassPowers: `["class.arcanista.familiar"]`,
			PowerChoices: `{"class.arcanista.familiar":["` + species + `"]}`,
		}
		computed, err := Compute(dto)
		if err != nil {
			t.Fatalf("computar a ficha: %v", err)
		}
		dc, has := CasterOf(dto).Spell(spellID).DC(computed)
		if !has {
			t.Fatalf("a arcanista de 5º sem CD para %s", spellID)
		}
		return dc
	}
	if butterfly, cat := dcOf("borboleta", "sono"), dcOf("gato", "sono"); butterfly != cat+1 {
		t.Errorf("a CD do Sono é %d com a borboleta e %d com o gato; a borboleta sobe a de Vontade em +1 (p38)", butterfly, cat)
	}
	if butterfly, cat := dcOf("borboleta", "toque-vampirico"), dcOf("gato", "toque-vampirico"); butterfly != cat {
		t.Errorf("a CD do Toque Vampírico é %d com a borboleta e %d com o gato; a borboleta só sobe a de Vontade", butterfly, cat)
	}
}

// O familiar passado a outro personagem (p260) leva os gestos dele: a coruja e o corvo não se oferecem a quem o passou.
func TestThePassedFamiliarTakesItsGesturesAway(t *testing.T) {
	lender := func(species, helping string) CharacterDTO {
		dto := CharacterDTO{
			Classes: []ClassDTO{{ClassName: "Arcanista", Level: 5}}, ClassPowers: `["class.arcanista.familiar"]`,
			PowerChoices: `{"class.arcanista.familiar":["` + species + `"]}`,
		}
		if helping != "" {
			dto.LentPartners = []engine.PartnerLoan{{Partner: "class.arcanista.familiar:" + species, AllyName: helping}}
		}
		return dto
	}
	offersRaven := func(dto CharacterDTO) bool {
		for _, offer := range SkillSpendOffersFor(dto, engine.ComputedSheet{}, "Misticismo") {
			if offer.ID == "class.arcanista.familiar" {
				return true
			}
		}
		return false
	}
	for _, c := range []struct {
		helping string
		offered bool
	}{{"", true}, {"Ladina", false}} {
		if _, owl := powerLocksOf(t, lender("coruja", c.helping), "tranca-arcana")["Familiar (coruja)"]; owl != c.offered {
			t.Errorf("com o familiar ajudando %q, a coruja se oferece: %v; want %v", c.helping, owl, c.offered)
		}
		if raven := offersRaven(lender("corvo", c.helping)); raven != c.offered {
			t.Errorf("com o familiar ajudando %q, o corvo se oferece: %v; want %v", c.helping, raven, c.offered)
		}
	}
}
