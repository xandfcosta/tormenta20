package engine

import (
	"strings"
	"testing"

	"t20engine/domain/catalog/transcript"
)

const (
	knightsMount   = "class.cavaleiro.caminho-montaria"
	braveMount     = "class.cavaleiro.montaria-corajosa"
	druidCompanion = "class.druida.companheiro-animal"
)

// knightOnFoot é um cavaleiro humano (Médio, 9m) com espada longa e arco curto, e os poderes pedidos.
func knightOnFoot(level int, powers string) Character {
	ch := wielding(attributeSumHero("Cavaleiro", level, powers), "espada-longa", "arco-curto")
	ch.Races = []CharacterRace{{Race: "humano"}}
	ch.Expertises = []CharacterExpertise{{Name: "Furtividade", Attribute: "dexterity"}, {Name: "Cavalgar", Attribute: "dexterity"}}
	return ch
}

// druidWith é um druida humano com o Companheiro Animal da espécie pedida.
func druidWith(level int, companion string) Character {
	ch := attributeSumHero("Druida", level, `["`+druidCompanion+`"]`)
	ch.Races = []CharacterRace{{Race: "humano"}}
	ch.PowerChoices = `{"` + druidCompanion + `":["` + companion + `"]}`
	return ch
}

// onlyPartner é o único parceiro da ficha; o teste para se houver outro número.
func onlyPartner(t *testing.T, world *Ruleset, ch Character) Partner {
	t.Helper()
	partners, _ := world.PartnersOf(ch)
	if len(partners) != 1 {
		t.Fatalf("a ficha tem %d parceiros, e o teste esperava um: %+v", len(partners), partners)
	}
	return partners[0]
}

func cardAttack(t *testing.T, world *Ruleset, ch Character, weapon string) WeaponCard {
	t.Helper()
	card, _, err := boostedCard(t, world, ch, weapon, BoostChoice{})
	if err != nil {
		t.Fatalf("a carta de %s: %v", weapon, err)
	}
	return card
}

// A Montaria do cavaleiro é um cavalo de guerra veterano desde o 5º nível, e mestre no 11º (p55). Sem escolha
// guardada, ela é o cavalo: o "outro tipo de montaria" é critério do mestre, e se escolhe em Por nível.
func TestTheKnightsMountIsAHorseThatBecomesAMasterAtEleven(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, c := range []struct {
		level int
		want  string
	}{{5, "Cavalo veterano"}, {10, "Cavalo veterano"}, {11, "Cavalo mestre"}} {
		p := onlyPartner(t, world, knightOnFoot(c.level, `["`+knightsMount+`"]`))
		if got := p.Name() + " " + p.Tier; got != c.want || !p.Rideable {
			t.Errorf("cavaleiro %d com a Montaria: parceiro %q (montável: %v), e o livro dá %q montável", c.level, got, p.Rideable, c.want)
		}
	}
}

// A critério do mestre, a montaria do cavaleiro pode ser outra (p55): a espécie escolhida vence o cavalo.
func TestTheKnightsChosenSpeciesReplacesTheHorse(t *testing.T) {
	world := BookRuleset(primeBook(t))
	knight := knightOnFoot(5, `["`+knightsMount+`"]`)
	knight.PowerChoices = `{"` + knightsMount + `":["lobo-das-cavernas"]}`
	if p := onlyPartner(t, world, knight); p.Name() != "Lobo-das-cavernas" {
		t.Errorf("o cavaleiro escolheu o lobo-das-cavernas e recebeu %q", p.Name())
	}
}

// O benefício da montaria só vale MONTADO (p261). O cavalo veterano muda o deslocamento para 15m e dá +2 no
// ataque corpo a corpo (p262); montado, o ataque à distância sofre −2 (p261).
func TestTheHorseGivesItsBenefitOnlyMounted(t *testing.T) {
	world := BookRuleset(primeBook(t))
	foot := knightOnFoot(5, `["`+knightsMount+`"]`)
	horse := onlyPartner(t, world, foot)
	riding := foot
	riding.Mount = horse.Key()

	if got := world.ComputeSheet(foot, nil).Displacement.Total; got != SquaresForDisplacement(9) {
		t.Errorf("a pé, o humano anda %d quadrados; want %d (9m)", got, SquaresForDisplacement(9))
	}
	if got := world.ComputeSheet(riding, nil).Displacement.Total; got != SquaresForDisplacement(15) {
		t.Errorf("no cavalo veterano, %d quadrados; want %d (15m, p262)", got, SquaresForDisplacement(15))
	}
	melee := cardAttack(t, world, riding, "espada-longa").Attack - cardAttack(t, world, foot, "espada-longa").Attack
	ranged := cardAttack(t, world, riding, "arco-curto").Attack - cardAttack(t, world, foot, "arco-curto").Attack
	if melee != 2 || ranged != -2 {
		t.Errorf("montado: corpo a corpo %+d e à distância %+d; o livro dá +2 (cavalo veterano) e −2 (p261)", melee, ranged)
	}
}

// O Ginete tira as penalidades de atacar montado (p128, p262).
func TestGineteTakesTheRangedPenaltyAway(t *testing.T) {
	world := BookRuleset(primeBook(t))
	foot := knightOnFoot(5, `["`+knightsMount+`","ginete"]`)
	riding := foot
	riding.Mount = onlyPartner(t, world, foot).Key()
	if got := cardAttack(t, world, riding, "arco-curto").Attack - cardAttack(t, world, foot, "arco-curto").Attack; got != 0 {
		t.Errorf("montado com o Ginete, o arco mudou %+d; o Ginete tira o −2", got)
	}
}

// Montado, o personagem usa o tamanho da montaria no modificador de Furtividade (p261): o humano Médio (0) num
// cavalo Grande (−2).
func TestTheMountSizeReplacesTheRaceInStealth(t *testing.T) {
	world := BookRuleset(primeBook(t))
	foot := knightOnFoot(5, `["`+knightsMount+`"]`)
	riding := foot
	riding.Mount = onlyPartner(t, world, foot).Key()
	if got := expertiseTotal(t, world, riding, "Furtividade") - expertiseTotal(t, world, foot, "Furtividade"); got != -2 {
		t.Errorf("no cavalo, a Furtividade mudou %+d; o Grande dá −2 (p106) no lugar do Médio", got)
	}
}

// A Montaria Corajosa dá +1d6 no dano corpo a corpo, cumulativo com o que a montaria já dá (p54) — e só montado,
// porque é a montaria quem o concede.
func TestTheBraveMountAddsADieOnlyMounted(t *testing.T) {
	world := BookRuleset(primeBook(t))
	foot := knightOnFoot(6, `["`+knightsMount+`","`+braveMount+`"]`)
	riding := foot
	riding.Mount = onlyPartner(t, world, foot).Key()
	hasD6 := func(card WeaponCard) bool {
		for _, extra := range card.ExtraDamage {
			if extra.Dice == "1d6" {
				return true
			}
		}
		return false
	}
	if hasD6(cardAttack(t, world, foot, "espada-longa")) {
		t.Errorf("a pé, a espada já tem o +1d6 da Montaria Corajosa")
	}
	if !hasD6(cardAttack(t, world, riding, "espada-longa")) {
		t.Errorf("montado, a espada não tem o +1d6 da Montaria Corajosa: %+v", cardAttack(t, world, riding, "espada-longa").ExtraDamage)
	}
}

// O grifo iniciante é um filhote e não se monta; o veterano voa 18m com o cavaleiro (p262).
func TestTheGriffinCubCannotBeRidden(t *testing.T) {
	world := BookRuleset(primeBook(t))
	cub := druidWith(1, "grifo")
	if p := onlyPartner(t, world, cub); p.Rideable {
		t.Errorf("o grifo iniciante está montável; o livro diz que o filhote não pode ser montado")
	}
	if refusal := world.MountRefusal(cub, onlyPartner(t, world, cub).Key()); refusal == "" {
		t.Errorf("montar o grifo filhote não foi recusado")
	}
	grown := druidWith(7, "grifo")
	grown.Mount = onlyPartner(t, world, grown).Key()
	if got := world.ComputeSheet(grown, nil).FlySpeed; got != 18 {
		t.Errorf("no grifo veterano, voo %dm; want 18m (p262)", got)
	}
}

// O trobo mestre dá +5 nos testes de resistência de quem o monta (p262).
func TestTheMasterTroboRaisesResistanceMounted(t *testing.T) {
	world := BookRuleset(primeBook(t))
	foot := druidWith(15, "trobo")
	riding := foot
	riding.Mount = onlyPartner(t, world, foot).Key()
	gain := world.EffectsOf(riding, nil).ByTarget["resistance"].Total - world.EffectsOf(foot, nil).ByTarget["resistance"].Total
	if gain != 5 {
		t.Errorf("no trobo mestre, a resistência subiu %+d; o livro dá +5", gain)
	}
}

// O que estar montado faz vem de UMA fonte (decisão do dono): o bônus da espécie entra pelo "montado", junto do
// deslocamento e do −2, e não pelo parceiro.
func TestTheSpeciesBonusComesFromBeingMounted(t *testing.T) {
	world := BookRuleset(primeBook(t))
	riding := druidWith(15, "trobo")
	riding.Mount = onlyPartner(t, world, riding).Key()
	for _, c := range world.EffectsOf(riding, nil).ByTarget["resistance"].Contributions {
		if strings.HasPrefix(c.SourceID, partnerSourcePrefix) {
			t.Errorf("o bônus do trobo veio do parceiro (%s, %+d); ele vem de estar montado", c.Source, c.Amount)
		}
		if c.SourceID == ridingSourceID && c.Amount != 5 {
			t.Errorf("montado no trobo mestre, a resistência ganhou %+d; o livro dá +5", c.Amount)
		}
	}
}

// Só se monta uma montaria MAIOR que o personagem (p261): o humano Médio não monta o pônei Médio, e o hynne
// Pequeno monta.
func TestOnlyALargerMountCanBeRidden(t *testing.T) {
	world := BookRuleset(primeBook(t))
	human := druidWith(1, "ponei")
	if refusal := world.MountRefusal(human, onlyPartner(t, world, human).Key()); !strings.Contains(refusal, "Médio") {
		t.Errorf("o humano montou o pônei, ou a recusa não diz o tamanho: %q", refusal)
	}
	hynne := human
	hynne.Races = []CharacterRace{{Race: "hynne"}}
	if refusal := world.MountRefusal(hynne, onlyPartner(t, world, hynne).Key()); refusal != "" {
		t.Errorf("o hynne Pequeno não montou o pônei Médio: %q", refusal)
	}
}

// A montaria que passou do limite não dá nada, nem montada (p260). O druida de 1º nível tem limite um: o
// Companheiro Animal ocupa a vaga, e o cavalo do poder Parceiro, que veio depois, fica de fora.
func TestAMountBeyondTheLimitGivesNothingMounted(t *testing.T) {
	world := BookRuleset(primeBook(t))
	foot := druidWith(1, "guardiao")
	foot.ClassPowers = `["` + druidCompanion + `","` + partnerGeneral + `"]`
	foot.PowerChoices = `{"` + druidCompanion + `":["guardiao"],"` + partnerGeneral + `":["cavalo"]}`
	partners, _ := world.PartnersOf(foot)
	if len(partners) != 2 || partners[1].InLimit {
		t.Fatalf("esperava o cavalo fora do limite: %+v", partners)
	}
	riding := foot
	riding.Mount = partners[1].Key()
	if got := world.ComputeSheet(riding, nil).Displacement.Total; got != SquaresForDisplacement(9) {
		t.Errorf("no cavalo fora do limite, %d quadrados; ele não soma, e o humano anda 9m", got)
	}
}

// A ficha que escolheu "montaria" antes de as espécies existirem continua com o parceiro, mas ele não se monta
// e pede a espécie.
func TestTheBareMountAsksForTheSpecies(t *testing.T) {
	world := BookRuleset(primeBook(t))
	p := onlyPartner(t, world, druidWith(1, "montaria"))
	if p.Rideable || !strings.Contains(p.Unmodeled, "espécie") {
		t.Errorf("a montaria sem espécie: montável %v, %q; ela não se monta e pede a espécie", p.Rideable, p.Unmodeled)
	}
}

// Nenhum poder oferece mais a montaria sem espécie: no lugar dela vêm as espécies da p262 (decisão do dono).
func TestNoPartnerPowerOffersAMountWithoutItsSpecies(t *testing.T) {
	check := func(id string, choice *transcript.PowerChoice) {
		if choice == nil || choice.Kind != "companion" {
			return
		}
		for _, o := range choice.Options {
			if o.ID == "montaria" {
				t.Errorf("%s oferece a montaria sem espécie; ofereça as espécies da p262", id)
			}
		}
	}
	for _, p := range transcript.ClassPowers {
		check(p.ID, p.Choice)
	}
	for _, p := range transcript.GeneralPowers {
		check(p.ID, p.Choice)
	}
}
