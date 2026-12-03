package engine

import (
	"strings"
	"testing"

	"t20engine/domain/catalog/transcript"
)

const (
	squire   = "class.cavaleiro.escudeiro"
	page     = "class.cavaleiro.pajem"
	familiar = "class.arcanista.familiar"
)

// arcanistWithFamiliar é um arcanista humano com o Familiar da espécie pedida.
func arcanistWithFamiliar(level int, species string) Character {
	ch := attributeSumHero("Arcanista", level, `["`+familiar+`"]`)
	ch.Races = []CharacterRace{{Race: "humano"}}
	ch.PowerChoices = `{"` + familiar + `":["` + species + `"]}`
	ch.Expertises = []CharacterExpertise{
		{Name: "Furtividade", Attribute: "dexterity"}, {Name: "Fortitude", Attribute: "constitution"},
	}
	return ch
}

// O escudeiro e o pajem "não contam em seu limite de parceiros" (p54): o cavaleiro de 1º nível tem limite um, e o
// guardião do poder Parceiro, que veio depois deles, ainda cabe.
func TestTheSquireAndThePageDoNotTakeASlot(t *testing.T) {
	world := BookRuleset(primeBook(t))
	knight := attributeSumHero("Cavaleiro", 1, `["`+squire+`","`+page+`","`+partnerGeneral+`"]`)
	knight.PowerChoices = `{"` + partnerGeneral + `":["guardiao"]}`
	partners, limit := world.PartnersOf(knight)
	if limit != 1 || len(partners) != 3 {
		t.Fatalf("cavaleiro 1 com escudeiro, pajem e guardião: limite %d, parceiros %+v; o livro dá limite um e os três na lista", limit, partners)
	}
	for _, p := range partners[:2] {
		if !p.Special || !p.InLimit {
			t.Errorf("%s: especial %v, soma %v; o parceiro especial fica fora do limite e sempre soma (p54)", p.Name(), p.Special, p.InLimit)
		}
	}
	if guardian := partners[2]; guardian.Special || !guardian.InLimit {
		t.Errorf("o guardião não coube no limite: %+v; o escudeiro e o pajem não ocupam a vaga", guardian)
	}
}

// O especial que chega DEPOIS de o limite encher também soma: ele não disputa a vaga, nem a primeira nem a última.
func TestTheSquireCountsEvenAfterTheLimitIsFull(t *testing.T) {
	world := BookRuleset(primeBook(t))
	knight := attributeSumHero("Cavaleiro", 1, `["`+partnerGeneral+`","`+squire+`"]`)
	knight.PowerChoices = `{"` + partnerGeneral + `":["guardiao"]}`
	partners, _ := world.PartnersOf(knight)
	if len(partners) != 2 || !partners[0].InLimit || !partners[1].Special || !partners[1].InLimit {
		t.Errorf("cavaleiro 1 com guardião e depois escudeiro: %+v; o guardião enche o limite, e o escudeiro soma assim mesmo (p54)", partners)
	}
}

// O familiar é um parceiro especial da espécie escolhida (p38): sem patamar, e fora do limite (decisão do dono).
func TestTheFamiliarIsASpecialPartnerOfTheChosenSpecies(t *testing.T) {
	world := BookRuleset(primeBook(t))
	p := onlyPartner(t, world, arcanistWithFamiliar(1, "gato"))
	if p.Name() != "Gato" || !p.Special || !p.InLimit || p.Tier != "" {
		t.Errorf("o familiar gato saiu %q (especial %v, soma %v, patamar %q); o livro dá um gato, parceiro especial sem patamar", p.Name(), p.Special, p.InLimit, p.Tier)
	}
}

// O parceiro especial não tem patamar, e o do p260 tem: o poder que dá um especial não declara níveis, e o tipo
// especial não tem patamar com nome. Sem este guarda, um tipo especial num poder com patamares sumiria da lista
// antes do nível dele, ou um tipo comum num poder sem patamares nunca apareceria.
func TestEverySpecialPartnerHasNoTierAndEveryOtherHasTiers(t *testing.T) {
	special := map[string]bool{}
	for _, kind := range transcript.PartnerTypes {
		special[kind.ID] = kind.Special
		for _, tier := range kind.Tiers {
			if kind.Special != (tier.Tier == "") {
				t.Errorf("o tipo %s (especial %v) tem o patamar %q: o especial tem um benefício sem patamar, e o comum só patamares com nome", kind.ID, kind.Special, tier.Tier)
			}
		}
	}
	checked := 0
	check := func(id string, grant *transcript.PartnerGrant, choice *transcript.PowerChoice) {
		if grant == nil || grant.Upgrades != "" {
			return
		}
		kinds := []string{grant.Type}
		if choice != nil {
			for _, o := range choice.Options {
				kinds = append(kinds, o.ID)
			}
		}
		for _, kind := range kinds {
			if kind == "" {
				continue
			}
			checked++
			if special[kind] != (len(grant.Tiers) == 0) {
				t.Errorf("%s dá o tipo %s (especial %v) com %d patamares: o especial vem sem patamares, e o comum com eles", id, kind, special[kind], len(grant.Tiers))
			}
		}
	}
	for _, p := range transcript.ClassPowers {
		check(p.ID, p.Partner, p.Choice)
	}
	for _, p := range transcript.GeneralPowers {
		check(p.ID, p.Partner, p.Choice)
	}
	if checked == 0 {
		t.Fatal("nenhum poder dá parceiro: o guarda não mediu nada")
	}
}

// A borboleta, a cobra e o lagarto sobem em +1 a CD de UM teste de resistência contra as magias do arcanista
// (p38): a magia que se resiste com outro teste não muda.
func TestTheFamiliarRaisesTheDCOfOneResistanceTest(t *testing.T) {
	world := BookRuleset(primeBook(t))
	base := world.ComputeSheet(arcanistWithFamiliar(1, "corvo"), nil)
	for species, save := range map[string]string{"borboleta": "vontade", "cobra": "fortitude", "lagarto": "reflexos"} {
		sheet := world.ComputeSheet(arcanistWithFamiliar(1, species), nil)
		for _, other := range []string{"vontade", "fortitude", "reflexos"} {
			at := SpellAt{Tradition: "arcana", ResistanceTest: other}
			want := 0
			if other == save {
				want = 1
			}
			if got := sheet.ForSpell("spellDC", at).Total - base.ForSpell("spellDC", at).Total; got != want {
				t.Errorf("familiar %s: a CD contra %s subiu %d, e o livro dá +%d", species, other, got, want)
			}
		}
	}
}

// O gato dá +2 em Furtividade (p38); a visão no escuro fica em palavras, como todo sentido.
func TestTheCatFamiliarGivesStealth(t *testing.T) {
	world := BookRuleset(primeBook(t))
	gain := expertiseTotal(t, world, arcanistWithFamiliar(1, "gato"), "Furtividade") -
		expertiseTotal(t, world, arcanistWithFamiliar(1, "corvo"), "Furtividade")
	if gain != 2 {
		t.Errorf("o familiar gato deu %+d em Furtividade, e o livro dá +2", gain)
	}
}

// O rato deixa usar o atributo-chave em Fortitude (p38); o sapo soma o atributo-chave aos PV (p38). O
// atributo-chave do arcanista é o do caminho: Carisma no feiticeiro.
func TestTheRatAndTheToadUseTheKeyAttribute(t *testing.T) {
	world := BookRuleset(primeBook(t))
	sorcerer := func(species string) Character {
		ch := arcanistWithFamiliar(1, species)
		ch.ClassChoices = `{"Arcanista":{"caminho":"feiticeiro"}}`
		ch.Charisma, ch.Constitution = 3, 1
		return ch
	}
	if gain := expertiseTotal(t, world, sorcerer("rato"), "Fortitude") - expertiseTotal(t, world, sorcerer("corvo"), "Fortitude"); gain != 2 {
		t.Errorf("feiticeiro com Car 3 e Con 1 e o rato: a Fortitude subiu %+d, e com o Carisma no lugar sobe +2", gain)
	}
	if gain := world.VitalsForCharacter(sorcerer("sapo")).PvMax - world.VitalsForCharacter(sorcerer("corvo")).PvMax; gain != 3 {
		t.Errorf("feiticeiro com Car 3 e o sapo: os PV subiram %+d, e o livro soma o atributo-chave, +3", gain)
	}
}

// Com o falcão, o arcanista não pode ser surpreendido e nunca fica desprevenido (p38): as duas condições se
// recusam com o nome do familiar.
func TestTheFalconBarsSurpriseAndFlatFooted(t *testing.T) {
	world := BookRuleset(primeBook(t))
	effects := world.EffectsOf(arcanistWithFamiliar(1, "falcao"), nil)
	for _, condition := range []string{"surpreendido", "desprevenido"} {
		if by, barred := ConditionBarredByAPower(effects, condition); !barred || !strings.Contains(by, "falcão") {
			t.Errorf("o familiar falcão não barrou %s (barrado %v, por %q)", condition, barred, by)
		}
	}
}

// O Amigo Especial (p85) dá um animal de estimação: um parceiro especial, fora do limite, que dá +2 na perícia que a
// ficha escolheu. A escolha é a perícia, e não o tipo do parceiro.
func TestTheSpecialFriendPetGivesTwoInTheChosenExpertise(t *testing.T) {
	const friend = "origin-amigo-animais-unique"
	world := BookRuleset(primeBook(t))
	hero := func(picks string) Character {
		ch := attributeSumHero("Guerreiro", 1, `[]`)
		ch.Origin, ch.OriginChoices, ch.PowerChoices = "amigo-dos-animais", `["`+friend+`"]`, picks
		ch.Expertises = []CharacterExpertise{{Name: "Atletismo", Attribute: "strength"}}
		return ch
	}
	p := onlyPartner(t, world, hero(`{"`+friend+`":["Atletismo"]}`))
	if !p.Special || !p.InLimit || p.Source != "Amigo Especial" {
		t.Errorf("o animal do Amigo Especial saiu %+v; o livro dá um parceiro especial fora do limite (p85)", p)
	}
	gain := expertiseTotal(t, world, hero(`{"`+friend+`":["Atletismo"]}`), "Atletismo") - expertiseTotal(t, world, hero(`{}`), "Atletismo")
	if gain != 2 {
		t.Errorf("o animal com Atletismo escolhido deu %+d em Atletismo, e o livro dá +2", gain)
	}
}
