package engine

import (
	"strings"
	"testing"
)

const (
	improvedCompanion  = "class.druida.companheiro-animal-aprimorado"
	magicalCompanion   = "class.druida.companheiro-animal-magico"
	legendaryCompanion = "class.druida.companheiro-animal-lendario"
)

// upgradedDruid é o druida com os companheiros de `kinds` e os aprimoramentos de `upgrades`, pelo id do poder: a
// escolha do Aprimorado e do Mágico é o par "companheiro:tipo novo", e a do Lendário, o companheiro.
func upgradedDruid(level int, kinds []string, upgrades map[string]string) Character {
	ch := druidWithCompanion(level, kinds...)
	powers := []string{animalCompanion}
	choices := []string{`"` + animalCompanion + `":["` + strings.Join(kinds, `","`) + `"]`}
	for power, pick := range upgrades {
		powers = append(powers, power)
		choices = append(choices, `"`+power+`":["`+pick+`"]`)
	}
	ch.ClassPowers = `["` + strings.Join(powers, `","`) + `"]`
	ch.PowerChoices = "{" + strings.Join(choices, ",") + "}"
	return ch
}

// O Companheiro Animal Aprimorado dá a um dos companheiros um segundo tipo, com os bônus do patamar dele (p62): o
// guardião veterano que vira guardião combatente dá +3 na Defesa e +3 no ataque. E ele continua sendo UM parceiro.
func TestTheImprovedCompanionAddsTheSecondTypeAtTheSameTier(t *testing.T) {
	world := BookRuleset(primeBook(t))
	base := upgradedDruid(7, []string{"guardiao"}, nil)
	improved := upgradedDruid(7, []string{"guardiao"}, map[string]string{improvedCompanion: "guardiao:combatente"})

	before, after := world.ComputeSheet(base, nil), world.ComputeSheet(improved, nil)
	if got := after.AttackAll.Total - before.AttackAll.Total; got != 3 {
		t.Errorf("guardião veterano aprimorado com combatente: o ataque subiu %d, e o combatente veterano dá +3", got)
	}
	if got := after.Defense.Total - before.Defense.Total; got != 0 {
		t.Errorf("o segundo tipo mexeu %d na Defesa, que já tinha o +3 do guardião", got)
	}
	partners, _ := world.PartnersOf(improved)
	if len(partners) != 1 || len(partners[0].Types) != 2 {
		t.Fatalf("o companheiro com dois tipos virou %v; é um parceiro só, guardião combatente", partnerNames(partners))
	}
}

// O Mágico dá um segundo tipo entre os mágicos (p62): o magivocador veterano soma +1 na CD das magias.
func TestTheMagicalCompanionAddsAMagicType(t *testing.T) {
	world := BookRuleset(primeBook(t))
	base := upgradedDruid(8, []string{"guardiao"}, nil)
	magical := upgradedDruid(8, []string{"guardiao"}, map[string]string{magicalCompanion: "guardiao:magivocador"})
	got := world.ComputeSheet(magical, nil).SpellDCBonus.Total - world.ComputeSheet(base, nil).SpellDCBonus.Total
	if got != 1 {
		t.Errorf("magivocador veterano: a CD das magias subiu %d, e a p261 dá +1", got)
	}
}

// O Lendário DOBRA os bônus do tipo ORIGINAL (p62), e só dele: o guardião mestre vai a +8 na Defesa e +4 nas
// resistências, e o combatente que o Aprimorado deu continua em +4.
func TestTheLegendaryCompanionDoublesOnlyTheOriginalType(t *testing.T) {
	world := BookRuleset(primeBook(t))
	base := upgradedDruid(18, []string{"guardiao"}, map[string]string{improvedCompanion: "guardiao:combatente"})
	legendary := upgradedDruid(18, []string{"guardiao"}, map[string]string{
		improvedCompanion: "guardiao:combatente", legendaryCompanion: "guardiao",
	})
	without := upgradedDruid(18, []string{}, nil)
	sheet, bare := world.ComputeSheet(legendary, nil), world.ComputeSheet(without, nil)
	if got := sheet.Defense.Total - bare.Defense.Total; got != 8 {
		t.Errorf("guardião mestre lendário: a Defesa subiu %d, e o dobro do +4 é +8", got)
	}
	if got := sheet.AttackAll.Total - world.ComputeSheet(base, nil).AttackAll.Total; got != 0 {
		t.Errorf("o Lendário mexeu %d no ataque do combatente, que é o segundo tipo e não dobra", got)
	}
}

// O aprimoramento que aponta para um companheiro que o druida não tem não faz nada: a escolha a recusa ao gravar,
// e o motor não inventa um parceiro a partir dela.
func TestAnUpgradeOfAMissingCompanionAddsNothing(t *testing.T) {
	world := BookRuleset(primeBook(t))
	orphan := upgradedDruid(7, []string{"guardiao"}, map[string]string{improvedCompanion: "perseguidor:combatente"})
	partners, _ := world.PartnersOf(orphan)
	if len(partners) != 1 || len(partners[0].Types) != 1 {
		t.Errorf("o Aprimorado de um perseguidor que não existe mudou os parceiros: %v", partnerNames(partners))
	}
}

// partnerNames é a lista que a mensagem de falha mostra: o nome e o patamar de cada parceiro.
func partnerNames(partners []Partner) []string {
	out := make([]string, len(partners))
	for i, p := range partners {
		out[i] = p.Name() + " " + p.Tier
	}
	return out
}

// O aprimoramento aponta para um poder que DÁ parceiro, e diz uma coisa que o motor sabe fazer. Um `Upgrades`
// com o id errado, ou um `Gives` escrito de outro jeito, não acharia parceiro nenhum, em silêncio.
func TestEveryPartnerUpgradePointsAtAPartnerAndSaysWhatItGives(t *testing.T) {
	book := primeBook(t)
	givers := map[string]bool{}
	for _, p := range book.classPowers {
		if p.Partner != nil && len(p.Partner.Tiers) > 0 {
			givers[p.ID] = true
		}
	}
	upgrades := 0
	for _, p := range book.classPowers {
		if p.Partner == nil || p.Partner.Upgrades == "" {
			continue
		}
		upgrades++
		if !givers[p.Partner.Upgrades] {
			t.Errorf("%s aprimora o parceiro de %q, que não dá parceiro", p.ID, p.Partner.Upgrades)
		}
		switch p.Partner.Gives {
		case PartnerSecondType, PartnerDoubled:
		case PartnerBenefit:
			if len(p.Partner.Modifiers) == 0 {
				t.Errorf("%s dá %q ao parceiro, e não diz quais modificadores", p.ID, PartnerBenefit)
			}
		default:
			t.Errorf("%s dá %q ao parceiro; o motor sabe %q, %q e %q", p.ID, p.Partner.Gives, PartnerSecondType, PartnerDoubled, PartnerBenefit)
		}
	}
	if upgrades == 0 {
		t.Fatal("nenhum poder aprimora parceiro: o guarda não mediu nada")
	}
}

// O benefício do tipo original que não é bônus constante também dobra, e a ficha diz isso em palavras: o fortão
// lendário mostra o dado dele marcado "em dobro", e o do segundo tipo fica como está.
func TestTheLegendaryCompanionMarksTheOriginalWordsAsDoubled(t *testing.T) {
	druid := upgradedDruid(18, []string{"fortao"}, map[string]string{
		legendaryCompanion: "fortao", improvedCompanion: "fortao:atirador",
	})
	partners, _ := BookRuleset(primeBook(t)).PartnersOf(druid)
	if len(partners) != 1 {
		t.Fatalf("o fortão lendário e aprimorado é um parceiro só, e vieram %v", partnerNames(partners))
	}
	words := strings.Split(partners[0].Unmodeled, " · ")
	if len(words) != 2 || !strings.HasPrefix(words[0], "em dobro: ") || strings.HasPrefix(words[1], "em dobro") {
		t.Errorf("o fortão lendário marca em dobro só o dado do fortão, e não o do atirador: %q", partners[0].Unmodeled)
	}
}
