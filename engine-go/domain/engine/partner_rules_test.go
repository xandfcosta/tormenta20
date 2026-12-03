package engine

import (
	"strings"
	"testing"

	"t20engine/domain/catalog/transcript"
)

const animalCompanion = "class.druida.companheiro-animal"

// druidWithCompanion é um druida só de druida, com o Companheiro Animal do tipo pedido.
func druidWithCompanion(level int, kinds ...string) Character {
	picks := ""
	if len(kinds) > 0 {
		picks = `"` + strings.Join(kinds, `","`) + `"`
	}
	return Character{
		Level: level, Wisdom: 2, Charisma: 1,
		Classes:      []CharacterClass{{ClassName: "Druida", Level: level}},
		ClassPowers:  `["` + animalCompanion + `"]`,
		PowerChoices: `{"` + animalCompanion + `":[` + picks + `]}`,
		Expertises: []CharacterExpertise{
			{Name: "Percepção", Attribute: "wisdom"}, {Name: "Sobrevivência", Attribute: "wisdom"},
		},
	}
}

// O guardião dá ao dono +2 na Defesa no iniciante, +3 no veterano e +4 no mestre (p261), e o Companheiro
// Animal muda de patamar no 7º e no 15º nível NA CLASSE (p62).
func TestTheGuardianCompanionRaisesItsOwnersDefenseByTier(t *testing.T) {
	world := BookRuleset(primeBook(t))
	defense := func(ch Character) int { return world.ComputeSheet(ch, nil).Defense.Total }

	for _, c := range []struct {
		level, bonus int
		tier         string
	}{{1, 2, "iniciante"}, {6, 2, "iniciante"}, {7, 3, "veterano"}, {14, 3, "veterano"}, {15, 4, "mestre"}} {
		// O controle é o mesmo druida com o poder e sem tipo escolhido: a diferença é só o parceiro.
		without, with := defense(druidWithCompanion(c.level)), defense(druidWithCompanion(c.level, "guardiao"))
		if with-without != c.bonus {
			t.Errorf("druida %d com guardião (%s): a Defesa subiu %d, e o livro dá +%d", c.level, c.tier, with-without, c.bonus)
		}
	}
}

// O patamar conta o nível NA CLASSE que dá o poder, e não o do personagem (decisão do dono): um druida 5 /
// guerreiro 3 é personagem de 8º nível e tem um companheiro ainda iniciante.
func TestTheCompanionTierCountsTheLevelInTheClass(t *testing.T) {
	world := BookRuleset(primeBook(t))
	multiclass := func(kinds ...string) Character {
		ch := druidWithCompanion(8, kinds...)
		ch.Classes = []CharacterClass{{ClassName: "Druida", Level: 5}, {ClassName: "Guerreiro", Level: 3}}
		return ch
	}
	without := world.ComputeSheet(multiclass(), nil).Defense.Total
	with := world.ComputeSheet(multiclass("guardiao"), nil).Defense.Total
	if with-without != 2 {
		t.Errorf("druida 5 / guerreiro 3 com guardião: a Defesa subiu %d; no 5º nível de druida ele é iniciante, +2", with-without)
	}
}

// O perseguidor dá +2 em Percepção e em Sobrevivência, e o +2 continua no veterano e no mestre (decisão do
// dono: o livro escreve "muda para" quando troca o bônus, e no perseguidor não escreve).
func TestTheTrackerCompanionKeepsItsSkillBonusAtEveryTier(t *testing.T) {
	world := BookRuleset(primeBook(t))
	skill := func(ch Character, name string) int {
		for _, e := range world.ComputeSheet(ch, nil).Expertises {
			if e.Name == name {
				return e.Total
			}
		}
		t.Fatalf("a ficha não tem a perícia %s", name)
		return 0
	}
	for _, level := range []int{1, 7, 15} {
		for _, name := range []string{"Percepção", "Sobrevivência"} {
			got := skill(druidWithCompanion(level, "perseguidor"), name) - skill(druidWithCompanion(level), name)
			if got != 2 {
				t.Errorf("druida %d com perseguidor: %s subiu %d, e o livro dá +2", level, name, got)
			}
		}
	}
}

// O LIMITE é do patamar do PERSONAGEM (p260): um parceiro até o 4º nível, dois do 5º ao 16º, três do 17º em
// diante. O que chegou além dele não beneficia o dono — continua na lista, marcado, e não soma.
func TestThePartnerBeyondTheLimitAddsNothing(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, c := range []struct {
		level   int
		inLimit []bool
	}{{4, []bool{true, false, false}}, {5, []bool{true, true, false}}, {16, []bool{true, true, false}}, {17, []bool{true, true, true}}} {
		partners, _ := world.PartnersOf(druidWithCompanion(c.level, "guardiao", "combatente", "perseguidor"))
		if len(partners) != 3 {
			t.Fatalf("druida %d com três companheiros: a lista tem %d parceiros; o que passa do limite também aparece", c.level, len(partners))
		}
		for i, p := range partners {
			if p.InLimit != c.inLimit[i] {
				t.Errorf("druida %d: o %dº parceiro (%s) InLimit=%v, e o limite do patamar diz %v", c.level, i+1, p.Name(), p.InLimit, c.inLimit[i])
			}
		}
	}

	// Pelo efeito: no 4º nível o combatente, que é o segundo, não põe o +2 no ataque.
	attack := func(ch Character) int {
		for _, it := range world.ActiveItemsFor(ch) {
			if it.SourceID == partnerSourcePrefix+animalCompanion+":combatente" {
				return it.Modifiers[0].Amount
			}
		}
		return 0
	}
	if got := attack(druidWithCompanion(4, "guardiao", "combatente")); got != 0 {
		t.Errorf("druida 4 com guardião e combatente: o combatente somou +%d, e ele passa do limite de um", got)
	}
	if got := attack(druidWithCompanion(5, "guardiao", "combatente")); got != 2 {
		t.Errorf("druida 5 com guardião e combatente: o combatente somou +%d, e no limite de dois ele dá +2", got)
	}
}

// Toda opção de um poder que dá parceiro é um TIPO do catálogo, e o tipo fixo também. O `PartnersOf` pula o tipo
// que não acha: sem este guarda, uma opção nova sumiria da lista e não ocuparia vaga no limite, em silêncio.
func TestEveryPartnerPowerOptionIsAPartnerType(t *testing.T) {
	book := primeBook(t)
	powers := 0
	check := func(id string, grant *transcript.PartnerGrant, choice *transcript.PowerChoice) {
		if grant == nil || grant.Upgrades != "" {
			return
		}
		powers++
		if grant.Type != "" && book.partnerTypes[grant.Type] == nil {
			t.Errorf("%s dá o tipo fixo %q, que não está em `transcript.PartnerTypes`", id, grant.Type)
		}
		if choice == nil || len(choice.Options) == 0 {
			if grant.Type == "" {
				t.Errorf("%s dá parceiro sem tipo fixo e sem escolha de tipo: de onde sairia o tipo?", id)
			}
			return
		}
		for _, o := range choice.Options {
			if book.partnerTypes[o.ID] == nil {
				t.Errorf("%s oferece o tipo %q (%s), que não está em `transcript.PartnerTypes`", id, o.ID, o.Name)
			}
		}
	}
	// O catálogo do motor não lê a escolha do poder geral: as opções se conferem na transcrição.
	for _, power := range transcript.ClassPowers {
		check(power.ID, power.Partner, power.Choice)
	}
	for _, power := range transcript.GeneralPowers {
		check(power.ID, power.Partner, power.Choice)
	}
	if powers == 0 {
		t.Fatal("nenhum poder declara parceiro: o guarda não mediu nada")
	}
}

// O tipo sem bônus constante também é parceiro: ele aparece e ocupa vaga no limite, mesmo sem somar nada.
func TestAPartnerWithoutConstantBonusStillTakesASlot(t *testing.T) {
	world := BookRuleset(primeBook(t))
	partners, limit := world.PartnersOf(druidWithCompanion(4, "ajudante", "guardiao"))
	if limit != 1 {
		t.Errorf("druida 4: o limite saiu %d, e até o 4º nível é um parceiro (p260)", limit)
	}
	if len(partners) != 2 || partners[0].Types[0].ID != "ajudante" || !partners[0].InLimit || partners[1].InLimit {
		t.Fatalf("druida 4 com ajudante e guardião: %+v; o ajudante ocupa a vaga, e o guardião passa do limite", partners)
	}
	if partners[0].Unmodeled == "" {
		t.Error("o ajudante não diz o que dá: o benefício em palavras é o que a ficha mostra")
	}
}

// A ficha mostra SÓ o patamar em que o parceiro está, então as palavras de cada patamar se leem sozinhas: o
// "Veterano: como acima…" e o "Mestre: muda para…" do livro viram a frase inteira. "o dado passa a 3d6" na folha
// do poder não diz de que dado se trata.
func TestEveryPartnerTierReadsOnItsOwn(t *testing.T) {
	tiers := 0
	for _, kind := range primeBook(t).partnerTypes {
		for _, tier := range kind.Tiers {
			tiers++
			for _, relative := range []string{"como acima", "passa a", "muda para"} {
				if strings.Contains(tier.Unmodeled, relative) {
					t.Errorf("%s %s diz %q, que remete ao patamar anterior: %q", kind.Name, tier.Tier, relative, tier.Unmodeled)
				}
			}
		}
	}
	if tiers == 0 {
		t.Fatal("nenhum patamar de parceiro: o guarda não mediu nada")
	}
}
