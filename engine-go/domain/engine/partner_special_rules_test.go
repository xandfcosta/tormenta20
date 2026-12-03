package engine

import (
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
