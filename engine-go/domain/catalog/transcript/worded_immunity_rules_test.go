package transcript

import "testing"

// immunitiesThatBarNoCondition são as imunidades escritas que não recusam condição nenhuma, e por quê.
var immunitiesThatBarNoCondition = map[string]string{
	"Imune a cansaço, metabólicos e veneno":            "o tipo construto da raça já as recusa (p228)",
	"Imune a cansaço, metabólicos, trevas e veneno":    "o tipo morto-vivo da raça já as recusa (p228)",
	"Imune a encantamento":                             "é escola de magia, e nenhuma condição diz de que escola veio",
	"Imune a encantamento (você e aliados devotos)":    "é escola de magia, e nenhuma condição diz de que escola veio",
	"Imune a efeitos prejudiciais de itens ingeríveis": "depende de como o veneno entrou, e quem sabe é o mestre",
	"Imune a dano por queda, exceto inconsciente":      "é dano, e não condição",
	"Imune a calor/frio extremos":                      "é o ambiente, e não uma condição",
	"Imune a condições mentais ou físicas, à escolha":  "a magia gravada antes da escolha não diz qual proteção é",
}

// TODA IMUNIDADE ESCRITA DIZ O QUE BARRA: a ficha que escreve "Imune a medo" e aceita Abalado se contradiz. E o que
// ela barra tem de existir: condição ou tipo de efeito com outro nome não barraria nada, calado.
func TestEveryWordedImmunityBarsAConditionOrSaysWhyNot(t *testing.T) {
	conditions, effectTypes := map[string]bool{}, map[string]bool{}
	for _, c := range Conditions {
		conditions[c.ID] = true
		for _, tag := range c.Tags {
			effectTypes[tag] = true
		}
	}
	seen := map[string]bool{}
	check := func(owner string, worded []WordedEffect) {
		for _, effect := range worded {
			for _, id := range effect.Conditions {
				if !conditions[id] {
					t.Errorf("%s: %q não é condição do livro", owner, id)
				}
			}
			for _, kind := range effect.EffectTypes {
				if !effectTypes[kind] {
					t.Errorf("%s: %q não é tipo de efeito de condição nenhuma", owner, kind)
				}
			}
			if effect.Category != WordedImmunity {
				continue
			}
			seen[effect.Text] = true
			bars := len(effect.Conditions)+len(effect.EffectTypes) > 0
			if _, excused := immunitiesThatBarNoCondition[effect.Text]; bars == excused {
				t.Errorf("%s: %q tem de dizer as condições (Conditions) ou o tipo de efeito (EffectTypes) que barra, "+
					"ou entrar em immunitiesThatBarNoCondition com o porquê — um dos dois", owner, effect.Text)
			}
		}
	}
	for _, p := range ClassPowers {
		check(p.Name, p.WordedEffects)
	}
	for _, p := range GrantedPowers {
		check(p.Name, p.WordedEffects)
	}
	for _, p := range TormentaPowers {
		check(p.Name, p.WordedEffects)
	}
	for _, partner := range PartnerTypes {
		for _, tier := range partner.Tiers {
			check(partner.Name, tier.WordedEffects)
		}
	}
	for _, a := range Activations {
		if a.Grant != nil {
			check(a.Name, a.Grant.WordedEffects)
		}
	}
	for _, o := range Origins {
		check(o.UniquePower.Name, o.UniquePower.WordedEffects)
	}
	for _, r := range RaceDefinitions {
		for _, a := range r.Abilities {
			check(a.Name, a.WordedEffects)
		}
	}
	for _, s := range Spells {
		if s.Buff == nil {
			continue
		}
		check(s.Name, s.Buff.WordedEffects)
		for _, choice := range s.Buff.Choices {
			check(s.Name+" · "+choice.Name, choice.WordedEffects)
		}
	}
	for text := range immunitiesThatBarNoCondition {
		if !seen[text] {
			t.Errorf("a exceção %q não é mais o texto de imunidade nenhuma", text)
		}
	}
}
