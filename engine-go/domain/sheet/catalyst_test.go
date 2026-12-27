package sheet

import (
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// OS DOZE CATALISADORES DO LIVRO (p160-161), cada um pelo que faz com uma conjuração: o dado, o custo ou a CD. O número
// esperado é escrito à mão, da página.

// catalystOfBook é o catalisador na mão, com o efeito do verbete.
func catalystOfBook(t *testing.T, id string) Catalyst {
	t.Helper()
	effect := catalystEffectOf(&id)
	if effect == nil {
		t.Fatalf("%s não é catalisador no catálogo", id)
	}
	return Catalyst{Name: id, Effect: *effect}
}

func spellByID(t *testing.T, id string) book.Spell {
	t.Helper()
	spell, found := book.SpellByID(id)
	if !found {
		t.Fatalf("a magia %q não existe no livro", id)
	}
	return spell
}

// castWithTheCatalyst é o dado da conjuração sem aprimoramento, com o catalisador.
func castWithTheCatalyst(t *testing.T, catalystID, spellID string) ([]book.SpellRoll, error) {
	t.Helper()
	catalyst, spell := catalystOfBook(t, catalystID), spellByID(t, spellID)
	asked := CastAsked{OnSheet: SpellOnTheSheet{Spell: spell, Known: true}, Catalyst: &catalyst}
	return asked.ImprovedByTheCatalyst(spell.Rolls)
}

func TestTheCatalystsThatChangeTheRoll(t *testing.T) {
	for _, c := range []struct{ why, catalyst, spell, want string }{
		{"a Baga soma 1d6 de fogo a qualquer dano", "baga-de-fogo", "relampago", "[6d6 eletricidade 1d6 fogo]"},
		{"o Líquen soma 1d6 de frio", "liquen-lilas", "bola-de-fogo", "[6d6 fogo 1d6 frio]"},
		{"a Terra soma 1d6 de trevas", "terra-cemiterio", "bola-de-fogo", "[6d6 fogo 1d6 trevas]"},
		{"o Dente soma um dado do mesmo tipo", "dente-dragao", "bola-de-fogo", "[7d6 fogo]"},
		{"o Dente soma um dado em cada dano", "dente-dragao", "coluna-de-chamas", "[7d6 fogo 7d6 luz]"},
		{"a Essência sobe o dado de fogo", "essencia-abissal", "bola-de-fogo", "[6d8 fogo]"},
		{"e não o de outro tipo", "essencia-abissal", "coluna-de-chamas", "[6d8 fogo 6d6 luz]"},
		{"o Ramo cura 1 PV a mais por dado", "ramo-verdejante", "curar-ferimentos", "[2d8+4 cura]"},
	} {
		parts, err := castWithTheCatalyst(t, c.catalyst, c.spell)
		if err != nil {
			t.Errorf("%s: %v", c.why, err)
			continue
		}
		if got := rollsWritten(parts); got != c.want {
			t.Errorf("%s: %s; want %s", c.why, got, c.want)
		}
	}
	// A melhora é desta conjuração: o verbete do livro continua o mesmo.
	if got := rollsWritten(spellByID(t, "bola-de-fogo").Rolls); got != "[6d6 fogo]" {
		t.Errorf("a Bola de Fogo do catálogo virou %s", got)
	}
}

// O Siroco rola 10d6, "metade corte, metade fogo" (p194): a Essência sobe só a metade de fogo (decisão do dono). O dado a
// mais do Dente não reparte nada, e a energia mista, já no d12, fica inteira.
func TestTheRaisedHalfOfASharedDamage(t *testing.T) {
	for _, c := range []struct{ why, catalyst, dice, kind, want string }{
		{"a metade de fogo sobe", "essencia-abissal", "10d6", "corte e fogo, metade de cada", "[5d6 corte 5d8 fogo]"},
		{"o Dente não reparte", "dente-dragao", "10d6", "corte e fogo, metade de cada", "[11d6 corte e fogo, metade de cada]"},
		{"o d12 não sobe", "essencia-abissal", "20d12", "fogo e eletricidade, metade de cada", "[20d12 fogo e eletricidade, metade de cada]"},
	} {
		catalyst := catalystOfBook(t, c.catalyst)
		if got := rollsWritten(catalyst.OnTheLaterRoll([]book.SpellRoll{{Dice: c.dice, Kind: c.kind}})); got != c.want {
			t.Errorf("%s: %s; want %s", c.why, got, c.want)
		}
	}
}

func TestEachStepOfTheRaisedDie(t *testing.T) {
	for from, want := range map[int]int{4: 6, 6: 8, 8: 10, 10: 12, 12: 12} {
		if got := raisedDie(from); got != want {
			t.Errorf("d%d subiu para d%d; want d%d (p161)", from, got, want)
		}
	}
}

func TestTheCatalystsOfASchool(t *testing.T) {
	for _, c := range []struct {
		catalyst, school string
		pm, dc           int
	}{
		{"musgo-purpura", "ilusao", 0, 2},
		{"ossos-monstro", "necromancia", 0, 2},
		{"saco-sal", "abjuracao", 0, 2},
		{"po-cristal", "encantamento", -1, 0},
		{"po-giz", "convocacao", -1, 0},
		{"seixo-ambar", "transmutacao", -1, 0},
	} {
		effect := catalystOfBook(t, c.catalyst).Effect
		if effect.School != c.school || effect.PMCost != c.pm || effect.DC != c.dc {
			t.Errorf("%s: %q, %d PM, %+d na CD; want %q, %d, %+d", c.catalyst, effect.School, effect.PMCost, effect.DC, c.school, c.pm, c.dc)
		}
	}
}

func TestWhichSpellsACatalystServes(t *testing.T) {
	for _, c := range []struct {
		why, catalyst, spell string
		want                 bool
	}{
		{"dano na magia que fere", "baga-de-fogo", "bola-de-fogo", true},
		{"dano na magia que não fere (p160)", "baga-de-fogo", "sono", false},
		{"dano na magia que só cura", "dente-dragao", "sopro-da-salvacao", false},
		{"dano no aprimoramento que fere mortos-vivos", "dente-dragao", "curar-ferimentos", true},
		{"dano só na vez de quem conjurou (p192)", "baga-de-fogo", "enxame-de-pestes", true},
		{"dano só na ação da magia (p194)", "dente-dragao", "furia-do-panteao", true},
		{"cura na vez de quem está no círculo (p184)", "ramo-verdejante", "circulo-da-restauracao", true},
		{"fogo na magia de eletricidade", "essencia-abissal", "relampago", false},
		{"cura na magia que fere", "ramo-verdejante", "bola-de-fogo", false},
		{"custo na escola dele", "po-cristal", "sono", true},
		{"custo noutra escola", "po-cristal", "bola-de-fogo", false},
		{"a cura que um aprimoramento traz (p203)", "ramo-verdejante", "raio-solar", true},
	} {
		if got := catalystServes(catalystOfBook(t, c.catalyst).Effect, spellByID(t, c.spell)); got != c.want {
			t.Errorf("%s: %s serve para %s = %v; want %v", c.why, c.catalyst, c.spell, got, c.want)
		}
	}
	// A CD só sobe onde alguém resiste: a magia da escola sem resistência não a oferece.
	served, silent := 0, 0
	moss := catalystOfBook(t, "musgo-purpura").Effect
	for _, spell := range book.Catalogs().Spells {
		if spell.School != "ilusao" {
			continue
		}
		if catalystServes(moss, spell) {
			served++
		} else if silent++; book.SpellResistanceWritten(spell) != "" {
			t.Errorf("o Musgo não serve para %s, que tem resistência", spell.Name)
		}
	}
	if served == 0 || silent == 0 {
		t.Errorf("a varredura das ilusões achou %d com resistência e %d sem; want das duas", served, silent)
	}
}

// O Raio Solar serve ao Ramo pela cura do aprimoramento 2; conjurado sem ele não cura, e o Ramo sairia gasto à toa.
func TestACatalystThatChangesNothingIsRefused(t *testing.T) {
	_, err := castWithTheCatalyst(t, "ramo-verdejante", "raio-solar")
	if err == nil || !strings.Contains(err.Error(), "não muda o dado") {
		t.Errorf("o Ramo no Raio Solar sem cura: %v; want a recusa", err)
	}
}

func TestTheCatalystInHandComesFirstAndOnce(t *testing.T) {
	berry, tooth, hand := "baga-de-fogo", "dente-dragao", "wielded"
	dto := CharacterDTO{Items: []ItemDTO{
		{ID: 1, CatalogID: &tooth, Name: "Dente-de-dragão", Quantity: 1},
		{ID: 2, CatalogID: &berry, Name: "Baga-de-fogo", Quantity: 3},
		{ID: 3, CatalogID: &berry, Name: "Baga-de-fogo", Quantity: 1, Equipped: &hand},
	}}
	got := CatalystsFor(dto, spellByID(t, "bola-de-fogo"))
	if len(got) != 2 || got[0].ItemID != 3 || got[0].Lock != "" || got[1].ItemID != 1 || got[1].Lock == "" {
		t.Errorf("os catalisadores da Bola de Fogo: %+v; want a baga da mão, livre, e o dente guardado, trancado", got)
	}
}

// O Aplicar da aba Efeitos reescreve a linha da magia que a própria ficha conjurou: o bônus entra, e o catalisador da
// conjuração fica, como os aprimoramentos dela. Conjurar de novo é que o troca.
func TestApplyingABonusKeepsTheCatalystOfTheCast(t *testing.T) {
	state := &CharacterState{}
	apply := func(w SpellEffectWrite) {
		t.Helper()
		applied, err := SpellEffectApplied(state.Effects, "ferver-sangue", w)
		if err != nil {
			t.Fatal(err)
		}
		applied.Effect.ID = 5
		if err := applied.applyTo(state); err != nil {
			t.Fatal(err)
		}
	}
	apply(SpellEffectWrite{Scope: "sustained", Cast: true, Catalyst: "baga-de-fogo"})
	apply(SpellEffectWrite{Scope: "sustained", Modifiers: []engine.Modifier{}})
	if got := state.Effects[0].Catalyst; got == nil || *got != "baga-de-fogo" {
		t.Errorf("depois do Aplicar, o catalisador é %v; want a baga", got)
	}
	apply(SpellEffectWrite{Scope: "sustained", Cast: true})
	if got := state.Effects[0].Catalyst; got != nil {
		t.Errorf("a conjuração nova, sem catalisador, ficou com %q", *got)
	}
}
