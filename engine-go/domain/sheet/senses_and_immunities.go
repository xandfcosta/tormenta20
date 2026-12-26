package sheet

import (
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// BodyTrait é um sentido ou uma imunidade que o personagem tem agora, com quem o dá.
type BodyTrait struct {
	// Text é a frase do livro ("Visão no escuro").
	Text   string
	Givers []TraitGiver
}

// TraitGiver é quem dá o sentido ou a imunidade: a raça, o poder, ou a magia em vigor.
type TraitGiver struct {
	Name string
	// Scope é até quando dura, na grafia da coluna `scope`; vazio no que é do personagem.
	Scope string
}

// SensesAndImmunities são os sentidos e as imunidades da ficha, os sentidos primeiro, para o jogador os ler num lugar só
// em vez de procurar em cada poder. O mesmo texto por dois caminhos sai uma vez, com os dois.
//
// O app ESCREVE a imunidade e não a aplica: quem diz que o efeito é de medo é o mestre. A exceção é a imunidade a
// DANO da Fonte Elemental (p27), que é modificador porque o golpe a conta, e por isso se lê dos efeitos da ficha.
//
//	sheet.SensesAndImmunities(osteon) // [{Visão no escuro [{Osteon }]} {Imune a cansaço, … [{Osteon }]}]
func SensesAndImmunities(dto CharacterDTO) []BodyTrait {
	var senses, immunities []BodyTrait
	collect := func(worded []book.WordedEffect, giver TraitGiver) {
		for _, effect := range worded {
			switch effect.Category {
			case book.WordedSense:
				senses = withTrait(senses, effect.Text, giver)
			case book.WordedImmunity:
				immunities = withTrait(immunities, effect.Text, giver)
			}
		}
	}
	for _, power := range OwnedPowers(dto) {
		collect(power.WordedEffects, TraitGiver{Name: traitGiverName(power)})
	}
	for _, effect := range dto.ActiveEffects {
		collect(SpellWordedEffects(effect), TraitGiver{Name: spellName(effect.CatalogID), Scope: effect.Scope})
	}
	// A ficha que não monta não tem efeito a ler, e a aba Combate dela nem se desenha; o que o verbete escreve vale igual.
	if effects, _, err := CharacterEffects(dto); err == nil {
		for _, line := range engine.DamageTakenFrom(effects).Immune {
			immunities = withTrait(immunities, "Imune a dano de "+line.Type, TraitGiver{Name: line.Source})
		}
	}
	return append(senses, immunities...)
}

// SpellWordedEffects são os efeitos em texto da magia que deixou o efeito na ficha, lidos do livro; nenhum no efeito que não é magia.
//
//	sheet.SpellWordedEffects(velocidade) // [{action, "+1 ação (padrão ou movimento) por turno"} …]
func SpellWordedEffects(effect EffectDTO) []book.WordedEffect {
	spell, known := book.SpellByID(effect.CatalogID)
	if !known || spell.Buff == nil {
		return nil
	}
	return spell.Buff.WordedEffects
}

func spellName(id string) string {
	spell, _ := book.SpellByID(id)
	return spell.Name
}

// traitGiverName é a RAÇA na habilidade de raça, que é o nome que o jogador conhece, e o do poder em todo o resto.
func traitGiverName(power OwnedPower) string {
	if power.Source == PowerFromRace {
		return power.Owner
	}
	return power.Name
}

func withTrait(traits []BodyTrait, text string, giver TraitGiver) []BodyTrait {
	at := slices.IndexFunc(traits, func(t BodyTrait) bool { return t.Text == text })
	if at < 0 {
		return append(traits, BodyTrait{Text: text, Givers: []TraitGiver{giver}})
	}
	if !slices.Contains(traits[at].Givers, giver) {
		traits[at].Givers = append(traits[at].Givers, giver)
	}
	return traits
}
