package engine

import (
	"strings"
	"testing"
)

// O PARCEIRO QUE VEM E VAI só está na ficha enquanto o efeito do poder que o chamou está em vigor (decisão do dono):
// o gesto Usar grava o efeito com a duração do livro, e o fim da cena, o descanso ou o Tirar o levam embora. O tipo
// é a escolha do poder, e o patamar é o que o livro fixa, qualquer que seja o nível.

const (
	oldMaster       = "origin-seguidor-unique"
	oldMasterUse    = "origin.seguidor.antigo-mestre"
	feudalAuthority = "class.cavaleiro.autoridade-feudal"
	harborFriends   = "class.bucaneiro.amigos-no-porto"
	sacredMount     = "class.paladino.caminho-montaria-sagrada"
)

// follower é um guerreiro da origem Seguidor com o Antigo Mestre, do tipo `kind`.
func follower(level int, kind string, classPowers string) Character {
	ch := attributeSumHero("Guerreiro", level, classPowers)
	ch.Origin, ch.OriginChoices = "seguidor", `["`+oldMaster+`"]`
	ch.PowerChoices = `{"` + oldMaster + `":["` + kind + `"]}`
	return ch
}

// summoned põe na ficha o efeito em vigor do poder `use`, como o gesto Usar o grava.
func summoned(ch Character, use, scope string) Character {
	ch.ActiveEffects = append(ch.ActiveEffects, ActiveEffectRow{CatalogID: use, Scope: scope, Modifiers: []Modifier{}})
	return ch
}

// O Antigo Mestre (p94) só ajuda na cena em que surge: sem o efeito, a ficha o mostra AUSENTE, sem vaga e sem
// bônus, e diz que ativação o chama (decisão do dono).
func TestTheOldMasterIsOnlyThereWhileSummoned(t *testing.T) {
	world := BookRuleset(primeBook(t))
	if p := onlyPartner(t, world, follower(1, "guardiao", `[]`)); !p.Absent || p.InLimit || p.CalledBy != oldMasterUse {
		t.Errorf("o Antigo Mestre sem ter surgido saiu ausente %v, soma %v, chamado por %q; ele só está presente na cena em que surge (p94)", p.Absent, p.InLimit, p.CalledBy)
	}
	p := onlyPartner(t, world, summoned(follower(1, "guardiao", `[]`), oldMasterUse, "scene"))
	if p.Name() != "Guardião" || p.Tier != "mestre" || !p.InLimit || p.Absent {
		t.Errorf("o Antigo Mestre que surgiu saiu %q %q (soma %v); o livro dá um parceiro mestre do tipo escolhido (p94)", p.Name(), p.Tier, p.InLimit)
	}
}

// O Antigo Mestre "não conta em seu limite" (p94): com a vaga do guerreiro de 1º nível tomada pelo Parceiro, os
// dois somam.
func TestTheOldMasterDoesNotTakeASlot(t *testing.T) {
	world := BookRuleset(primeBook(t))
	ch := follower(1, "guardiao", `["`+partnerGeneral+`"]`)
	ch.PowerChoices = `{"` + oldMaster + `":["guardiao"],"` + partnerGeneral + `":["fortao"]}`
	partners, limit := world.PartnersOf(summoned(ch, oldMasterUse, "scene"))
	if limit != 1 || len(partners) != 2 {
		t.Fatalf("guerreiro 1 com o Parceiro e o Antigo Mestre: limite %d, parceiros %+v", limit, partners)
	}
	for _, p := range partners {
		if !p.InLimit {
			t.Errorf("%s ficou de fora do limite; o Antigo Mestre não ocupa vaga (p94), e o fortão cabe", p.Label())
		}
	}
}

// A Autoridade Feudal (p54) e Amigos no Porto (p47) dão o parceiro do patamar que o livro fixa enquanto o efeito
// vive, e ele ocupa vaga como qualquer outro.
func TestTheCalledPartnerHasTheBookTierWhileInEffect(t *testing.T) {
	world := BookRuleset(primeBook(t))
	for _, c := range []struct {
		class, power, scope, kind, tier string
	}{
		{"Cavaleiro", feudalAuthority, "adventure", "fortao", "iniciante"},
		{"Bucaneiro", harborFriends, "day", "medico", "veterano"},
	} {
		ch := attributeSumHero(c.class, 6, `["`+c.power+`"]`)
		ch.PowerChoices = `{"` + c.power + `":["` + c.kind + `"]}`
		if p := onlyPartner(t, world, ch); !p.Absent || p.InLimit {
			t.Errorf("%s sem o efeito saiu ausente %v, soma %v; o parceiro só soma depois do gesto", c.power, p.Absent, p.InLimit)
		}
		p := onlyPartner(t, world, summoned(ch, c.power, c.scope))
		if p.Types[0].ID != c.kind || p.Tier != c.tier || !p.InLimit {
			t.Errorf("%s em vigor deu %q %q (soma %v); o livro dá %s %s", c.power, p.Types[0].ID, p.Tier, p.InLimit, c.kind, c.tier)
		}
	}
}

// O efeito de OUTRO poder não chama o parceiro: a presença é do efeito do poder que o dá.
func TestAnotherPowersEffectDoesNotCallThePartner(t *testing.T) {
	world := BookRuleset(primeBook(t))
	ch := summoned(follower(1, "guardiao", `[]`), "class.cavaleiro.estandarte", "scene")
	if p := onlyPartner(t, world, ch); !p.Absent {
		t.Errorf("o efeito do Estandarte chamou o Antigo Mestre (%+v); só o do Antigo Mestre o chama", p)
	}
}

// O AUSENTE NÃO OCUPA VAGA: a Autoridade Feudal pega antes do Parceiro, e sem o povo conclamado os dois parceiros do
// Parceiro cabem no limite dois do cavaleiro de 6º nível.
func TestTheAbsentPartnerDoesNotTakeASlot(t *testing.T) {
	world := BookRuleset(primeBook(t))
	ch := attributeSumHero("Cavaleiro", 6, `["`+feudalAuthority+`","`+partnerGeneral+`"]`)
	ch.PowerChoices = `{"` + feudalAuthority + `":["fortao"],"` + partnerGeneral + `":["guardiao","combatente"]}`
	partners, limit := world.PartnersOf(ch)
	if limit != 2 || len(partners) != 3 {
		t.Fatalf("cavaleiro 6 com a Autoridade Feudal e dois parceiros: limite %d, parceiros %+v", limit, partners)
	}
	for _, p := range partners[1:] {
		if !p.InLimit {
			t.Errorf("%s ficou fora do limite; o povo que não foi conclamado não ocupa vaga", p.Label())
		}
	}
}

// O gesto Usar lê a lista de parceiros: sem o tipo escolhido não há parceiro que a ativação chame, e o Usar
// cobraria o PM sem chamar ninguém.
func TestThePartnerTypeMustBeChosenBeforeTheCall(t *testing.T) {
	world := BookRuleset(primeBook(t))
	calls := func(ch Character, use string) bool {
		partners, _ := world.PartnersOf(ch)
		_, called := PartnerCalledBy(partners, use)
		return called
	}
	ch := attributeSumHero("Cavaleiro", 6, `["`+feudalAuthority+`"]`)
	if calls(ch, feudalAuthority) {
		t.Errorf("a Autoridade Feudal sem tipo escolhido tem quem chamar; o Usar cobraria 2 PM e não chamaria ninguém")
	}
	ch.PowerChoices = `{"` + feudalAuthority + `":["fortao"]}`
	if !calls(ch, feudalAuthority) {
		t.Errorf("a Autoridade Feudal com o fortão escolhido não tem quem chamar")
	}
	if !calls(follower(1, "guardiao", `[]`), oldMasterUse) {
		t.Errorf("o Antigo Mestre com o guardião escolhido não tem quem chamar; a escolha mora no poder de origem")
	}
}

// mountedPaladin é o paladino de 5º nível no caminho da Montaria Sagrada, com um cavalo.
func mountedPaladin() Character {
	ch := attributeSumHero("Paladino", 5, `["`+sacredMount+`"]`)
	ch.ClassChoices = `{"Paladino":{"caminho":"montaria-sagrada"}}`
	ch.PowerChoices = `{"` + sacredMount + `":["cavalo"]}`
	return ch
}

// A Montaria Sagrada (p84) só está ao lado do paladino depois de invocada, até o fim da cena; antes ela é a montaria
// ausente, que não se monta.
func TestTheSacredMountIsOnlyThereOnceInvoked(t *testing.T) {
	world := BookRuleset(primeBook(t))
	ch := mountedPaladin()
	if p := onlyPartner(t, world, ch); !p.Absent || p.InLimit || !strings.Contains(p.MountRefusal, "não está presente") {
		t.Errorf("a montaria sem invocar saiu ausente %v, soma %v, recusa %q; ela só vem com a invocação (p84)", p.Absent, p.InLimit, p.MountRefusal)
	}
	p := onlyPartner(t, world, summoned(ch, sacredMount, "scene"))
	if p.Absent || !p.InLimit || p.Tier != "veterano" {
		t.Errorf("a montaria invocada saiu ausente %v, soma %v, %q; o livro dá um parceiro veterano (p84)", p.Absent, p.InLimit, p.Tier)
	}
}

// A VARIANTE MUNDANA (p84) é regra da mesa (decisão do dono): "o parceiro de [poder] fica sempre presente". Com ela
// ligada, a montaria está com o paladino sem invocação, e a linha diz que regra a mantém; o paladino de outra mesa
// continua invocando.
func TestATableRuleKeepsTheCalledPartnerPresent(t *testing.T) {
	rule := TableRule{ID: "r1", Name: "Montaria mundana", Applies: EveryoneIn(),
		Effect: RuleEffect{Kind: RuleKeepsPartner, Power: sacredMount}}
	world := RulesetOf(primeBook(t), Amendments{Rules: []TableRule{rule}})
	p := onlyPartner(t, world, mountedPaladin())
	if p.Absent || !p.InLimit || p.KeptBy != "Montaria mundana" {
		t.Errorf("com a regra, a montaria saiu ausente %v, soma %v, mantida por %q; a regra a deixa sempre presente", p.Absent, p.InLimit, p.KeptBy)
	}
	if !world.RuleReaches(mountedPaladin(), rule) {
		t.Error("a prévia do editor diz que a regra não alcança o paladino da montaria")
	}
	if world.RuleReaches(follower(1, "guardiao", `[]`), rule) {
		t.Error("a prévia do editor diz que a regra da montaria alcança quem não tem a Montaria Sagrada")
	}
	if p := onlyPartner(t, BookRuleset(primeBook(t)), mountedPaladin()); !p.Absent {
		t.Error("sem a regra, a montaria está presente sem invocação")
	}
}
