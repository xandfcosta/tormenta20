package engine

import (
	"testing"
)

const (
	automaton      = "class.inventor.automato"
	homunculus     = "class.inventor.homunculo"
	partnerGeneral = "parceiro-poder"
)

// inventorWith é um inventor só de inventor, com os poderes pedidos e as escolhas deles.
func inventorWith(level int, powers string, choices string) Character {
	return Character{
		Level: level, Intelligence: 2, Wisdom: 1,
		Classes:      []CharacterClass{{ClassName: "Inventor", Level: level}},
		ClassPowers:  powers,
		PowerChoices: choices,
		Expertises: []CharacterExpertise{
			{Name: "Percepção", Attribute: "wisdom"}, {Name: "Iniciativa", Attribute: "dexterity"},
		},
	}
}

// O Autômato é um parceiro iniciante do tipo escolhido, que muda para veterano no 7º nível e para mestre no
// 15º (p69). O guardião mede o patamar: +2, +3 e +4 na Defesa (p261).
func TestTheAutomatonIsAPartnerThatGrowsWithTheInventor(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, c := range []struct {
		level, bonus int
		tier         string
	}{{1, 2, "iniciante"}, {6, 2, "iniciante"}, {7, 3, "veterano"}, {15, 4, "mestre"}} {
		without := world.ComputeSheet(inventorWith(c.level, `["`+automaton+`"]`, `{}`), nil).Defense.Total
		with := world.ComputeSheet(inventorWith(c.level, `["`+automaton+`"]`, `{"`+automaton+`":["guardiao"]}`), nil).Defense.Total
		if with-without != c.bonus {
			t.Errorf("inventor %d com autômato guardião (%s): a Defesa subiu %d, e o livro dá +%d", c.level, c.tier, with-without, c.bonus)
		}
	}
}

// O Vigilante (p261) é um dos tipos do Autômato: +2 em Percepção e em Iniciativa, e o +2 continua no veterano,
// como no perseguidor.
func TestTheWatcherAutomatonRaisesPerceptionAndInitiative(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, level := range []int{1, 7} {
		without := inventorWith(level, `["`+automaton+`"]`, `{}`)
		with := inventorWith(level, `["`+automaton+`"]`, `{"`+automaton+`":["vigilante"]}`)
		for _, name := range []string{"Percepção", "Iniciativa"} {
			if got := expertiseTotal(t, world, with, name) - expertiseTotal(t, world, without, name); got != 2 {
				t.Errorf("inventor %d com autômato vigilante: %s subiu %d, e o livro dá +2", level, name, got)
			}
		}
	}
}

// O Homúnculo é um ajudante iniciante (p69): o tipo é FIXO, sem escolha, e o patamar não sobe com o nível.
func TestTheHomunculusIsABeginnerHelperWithoutAChoice(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, level := range []int{1, 15} {
		partners, _ := world.PartnersOf(inventorWith(level, `["`+homunculus+`"]`, `{}`))
		if len(partners) != 1 {
			t.Fatalf("inventor %d com homúnculo: %d parceiros, e o homúnculo é um", level, len(partners))
		}
		p := partners[0]
		if p.Source != "Homúnculo" || p.Types[0].ID != "ajudante" || p.Tier != "iniciante" || !p.InLimit {
			t.Errorf("inventor %d com homúnculo: %s %s de %q (InLimit=%v); o livro dá um ajudante iniciante",
				level, p.Name(), p.Tier, p.Source, p.InLimit)
		}
	}
}

// O poder geral Parceiro (p130) dá um parceiro iniciante do tipo escolhido, e ele não sobe de patamar.
func TestTheGeneralPartnerPowerGivesABeginnerOfTheChosenType(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, level := range []int{5, 17} {
		without := world.ComputeSheet(inventorWith(level, `["`+partnerGeneral+`"]`, `{}`), nil).Defense.Total
		with := world.ComputeSheet(inventorWith(level, `["`+partnerGeneral+`"]`, `{"`+partnerGeneral+`":["guardiao"]}`), nil).Defense.Total
		if with-without != 2 {
			t.Errorf("personagem %d com o poder Parceiro guardião: a Defesa subiu %d, e o iniciante dá +2", level, with-without)
		}
	}
}

// O limite é um só para todo parceiro do personagem (p260), venha de poder de classe ou geral: no 4º nível, o
// autômato ocupa a vaga, e o do poder Parceiro, que vem depois, aparece marcado e não soma.
func TestPartnersFromEverySourceShareTheLimit(t *testing.T) {
	world := BookRuleset(primeBook(t))
	powers := `["` + automaton + `","` + partnerGeneral + `"]`
	choices := `{"` + automaton + `":["combatente"],"` + partnerGeneral + `":["guardiao"]}`
	partners, limit := world.PartnersOf(inventorWith(4, powers, choices))
	if limit != 1 || len(partners) != 2 {
		t.Fatalf("inventor 4 com autômato e Parceiro: limite %d e %d parceiros; o livro dá um de limite, e os dois aparecem", limit, len(partners))
	}
	if !partners[0].InLimit || partners[1].InLimit || partners[1].Source != "Parceiro" {
		t.Errorf("inventor 4: %s InLimit=%v, %s (%s) InLimit=%v; o do poder Parceiro passa do limite",
			partners[0].Name(), partners[0].InLimit, partners[1].Name(), partners[1].Source, partners[1].InLimit)
	}
	without := world.ComputeSheet(inventorWith(4, powers, `{"`+automaton+`":["combatente"]}`), nil).Defense.Total
	if got := world.ComputeSheet(inventorWith(4, powers, choices), nil).Defense.Total - without; got != 0 {
		t.Errorf("inventor 4: o guardião fora do limite somou +%d na Defesa", got)
	}
}

// QUEM CHEGOU DEPOIS fica de fora do limite (decisão do dono), e a ordem de chegada é a da lista de poderes da
// ficha, a mesma que a tela "Por nível" desenha, e não a do catálogo nem a do tipo de poder.
func TestThePartnerThatCameLaterIsTheOneBeyondTheLimit(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, c := range []struct {
		powers, choices, inLimit string
	}{
		{`["` + homunculus + `","` + automaton + `"]`, `{"` + automaton + `":["combatente"]}`, "Homúnculo"},
		{`["` + automaton + `","` + homunculus + `"]`, `{"` + automaton + `":["combatente"]}`, "Autômato"},
		{`["` + partnerGeneral + `","` + automaton + `"]`, `{"` + automaton + `":["combatente"],"` + partnerGeneral + `":["guardiao"]}`, "Parceiro"},
	} {
		partners, _ := world.PartnersOf(inventorWith(4, c.powers, c.choices))
		for _, p := range partners {
			if p.InLimit != (p.Source == c.inLimit) {
				t.Errorf("inventor 4 com %s: %s InLimit=%v; quem chegou primeiro é o %s", c.powers, p.Source, p.InLimit, c.inLimit)
			}
		}
		if len(partners) != 2 {
			t.Errorf("inventor 4 com %s: %d parceiros, e são dois", c.powers, len(partners))
		}
	}
}
