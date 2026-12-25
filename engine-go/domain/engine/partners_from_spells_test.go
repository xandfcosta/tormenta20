package engine

import (
	"slices"
	"strings"
	"testing"

	"t20engine/domain/catalog/transcript"
)

// broughtBy é a linha em vigor de uma magia com os parceiros que ela trouxe.
func broughtBy(partners ...EffectPartner) ActiveEffectRow {
	return ActiveEffectRow{ID: 41, CatalogID: "aliado-animal", Scope: "day", PartnerSource: "Aliado Animal", Partners: partners}
}

// O PARCEIRO DA MAGIA disputa a vaga por último: o que passa do limite é o temporário que o efeito fornece (p260), e
// não o que o personagem já tinha. A penalidade do permanente vale mesmo fora da vaga (p224).
func TestTheSpellPartnerTakesTheSeatThatIsLeft(t *testing.T) {
	world := BookRuleset(primeBook(t))
	ch := druidWithCompanion(4, "fortao")
	defense, mana := world.ComputeSheet(ch, nil).Defense.Total, world.VitalsForCharacter(ch).PmMax
	ch.ActiveEffects = []ActiveEffectRow{broughtBy(EffectPartner{Position: 1, Type: "guardiao", Tier: "veterano", MaxPmPenalty: 3})}
	partners, limit := world.PartnersOf(ch)
	if limit != 1 || len(partners) != 2 || !partners[0].InLimit || partners[1].InLimit {
		t.Fatalf("druida 4 com o companheiro e o aliado: limite %d, parceiros %+v; want a vaga com o companheiro", limit, partners)
	}
	if got := world.ComputeSheet(ch, nil).Defense.Total; got != defense {
		t.Errorf("o aliado fora do limite mudou a Defesa de %d para %d", defense, got)
	}
	if got := world.VitalsForCharacter(ch).PmMax; got != mana-3 {
		t.Errorf("o aliado permanente deixou o PM máximo em %d; want %d", got, mana-3)
	}
	ch.ClassPowers = "[]"
	if got := world.ComputeSheet(ch, nil).Defense.Total; got != defense+3 {
		t.Errorf("sem o companheiro, o guardião veterano deixou a Defesa em %d; want %d (p261)", got, defense+3)
	}
}

// TODA MAGIA QUE TRAZ PARCEIRO oferece tipos que existem no patamar dela: o motor pula o tipo que não acha, e a
// conjuração cobraria sem trazer ninguém.
func TestEverySpellPartnerIsATypeInItsTier(t *testing.T) {
	book := primeBook(t)
	spells := 0
	for _, spell := range transcript.Spells {
		if spell.Partner == nil {
			continue
		}
		spells++
		tiers := []string{spell.Partner.Tier}
		for _, augment := range spell.Augments {
			if augment.Partner != nil && augment.Partner.Tier != "" {
				tiers = append(tiers, augment.Partner.Tier)
			}
		}
		types := slices.Clone(spell.Partner.Types)
		varieties := map[string]bool{}
		for _, variety := range spell.Partner.Varieties {
			varieties[variety.ID] = true
			types = append(types, variety.Types...)
			if variety.Named == "" || variety.Nature == "" {
				t.Errorf("%s tem a variedade %q sem nome, e a folha e a recusa a dizem", spell.ID, variety.ID)
			}
			for _, id := range variety.Types {
				if kind := book.partnerTypes[id]; kind != nil && variety.Tier != "" && !slices.ContainsFunc(kind.Tiers, func(have PartnerTier) bool { return have.Tier == variety.Tier }) {
					t.Errorf("%s traz %s de tipo %q no patamar %q, que o tipo não tem", spell.ID, variety.Named, id, variety.Tier)
				}
			}
		}
		for _, augment := range spell.Augments {
			if augment.Partner != nil && augment.Partner.Variety != "" && !varieties[augment.Partner.Variety] {
				t.Errorf("%s tem um aprimoramento que traz %q, que não está nas `Varieties` dela", spell.ID, augment.Partner.Variety)
			}
		}
		if spell.Partner.Always != "" {
			types = append(types, spell.Partner.Always)
		}
		if len(types) == 0 {
			t.Errorf("%s declara um parceiro e não oferece tipo nenhum", spell.ID)
		}
		for _, id := range types {
			kind := book.partnerTypes[id]
			if kind == nil {
				t.Errorf("%s oferece o tipo %q, que não está em `transcript.PartnerTypes`", spell.ID, id)
				continue
			}
			for _, tier := range tiers {
				if tier == "" && len(varieties) > 0 {
					continue
				}
				if !slices.ContainsFunc(kind.Tiers, func(have PartnerTier) bool { return have.Tier == tier }) {
					t.Errorf("%s traz %q no patamar %q, que o tipo não tem", spell.ID, id, tier)
				}
			}
		}
	}
	if spells == 0 {
		t.Fatal("nenhuma magia traz parceiro: o guarda não mediu nada")
	}
}

// A magia que fala em parceiro e não traz um cobra o PM e não deixa nada na ficha, sem erro nenhum.
func TestEverySpellThatSpeaksOfAPartnerBringsOne(t *testing.T) {
	for _, spell := range transcript.Spells {
		if strings.Contains(strings.ToLower(spell.BaseEffect), "parceiro") && spell.Partner == nil {
			t.Errorf("%s fala em parceiro (%q) e não declara `Partner`: conjurá-la só cobraria o PM", spell.ID, spell.BaseEffect)
		}
	}
}

// O grupo da magia que se escolhe pela quantidade só alcança variedades que existem, e toda variedade está em um: a de
// fora nunca se escolheria, sem erro nenhum.
func TestEveryCountedPartnerGroupCoversTheVarieties(t *testing.T) {
	groups := 0
	for _, spell := range transcript.Spells {
		if spell.Partner == nil || len(spell.Partner.Groups) == 0 {
			continue
		}
		covered := map[string]int{}
		for _, group := range spell.Partner.Groups {
			groups++
			if group.Most < 1 {
				t.Errorf("%s: o grupo %q deixa no máximo %d parceiros; ele tem de deixar um ou mais", spell.ID, group.ID, group.Most)
			}
			for _, id := range group.Varieties {
				covered[id]++
			}
		}
		for _, variety := range spell.Partner.Varieties {
			if covered[variety.ID] != 1 {
				t.Errorf("%s: a variedade %q está em %d grupos; want um", spell.ID, variety.ID, covered[variety.ID])
			}
			delete(covered, variety.ID)
		}
		for id := range covered {
			t.Errorf("%s: um grupo cita a variedade %q, que a magia não tem", spell.ID, id)
		}
	}
	if groups == 0 {
		t.Fatal("nenhuma magia se escolhe pela quantidade: o guarda não mediu nada")
	}
}
