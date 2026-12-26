package sheet

import (
	"slices"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// BodyTrait é um sentido ou uma imunidade que o personagem tem agora, com quem o dá.
type BodyTrait struct {
	// Text é a frase do livro ("Visão no escuro").
	Text   string
	Givers []TraitGiver
}

// TraitGiver é quem dá o sentido ou a imunidade: a raça, o poder, o parceiro, ou a magia em vigor.
type TraitGiver struct {
	Name string
	// Scope é até quando dura, na grafia da coluna `scope`; vazio no que é do personagem.
	Scope string
}

// SensesAndImmunities são os sentidos e as imunidades da ficha, os sentidos primeiro, para o jogador os ler num lugar só
// em vez de procurar em cada poder. O mesmo texto por dois caminhos sai uma vez, com os dois.
//
// A imunidade daqui RECUSA a condição que ela nomeia (`grantedImmunities`); o resto do que o livro diz, o app escreve e o
// mestre aplica. A imunidade a DANO da Fonte Elemental (p27) é modificador, porque o golpe a conta, e por isso se lê
// dos efeitos da ficha.
//
//	sheet.SensesAndImmunities(osteon) // [{Visão no escuro [{Osteon }]} {Imune a cansaço, … [{Osteon }]}]
func SensesAndImmunities(dto CharacterDTO) []BodyTrait {
	var senses, immunities []BodyTrait
	// A ficha que não monta não tem parceiro nem efeito a ler, e a aba Combate dela nem se desenha; o que o verbete
	// escreve vale igual.
	givers, _ := wordedGiversOf(dto)
	for _, giver := range givers {
		for _, effect := range giver.worded {
			switch effect.Category {
			case book.WordedSense:
				senses = withTrait(senses, effect.Text, giver.TraitGiver)
			case book.WordedImmunity:
				immunities = withTrait(immunities, effect.Text, giver.TraitGiver)
			}
		}
	}
	if effects, _, err := CharacterEffects(dto); err == nil {
		for _, line := range engine.DamageTakenFrom(effects).Immune {
			immunities = withTrait(immunities, "Imune a dano de "+line.Type, TraitGiver{Name: line.Source})
		}
	}
	return append(senses, immunities...)
}

// wordedGiver é quem dá efeitos em texto à ficha, com eles.
type wordedGiver struct {
	TraitGiver
	worded []book.WordedEffect
}

// wordedGiversOf são todos os que dão efeito em texto à ficha: os poderes, da raça à origem, as magias em vigor e os
// parceiros que somam. O bloco da aba Combate e a recusa da condição leem daqui, e por isso não se contradizem. O erro
// é o da ficha que não monta, e vem com o que se leu sem ela.
func wordedGiversOf(dto CharacterDTO) ([]wordedGiver, error) {
	var givers []wordedGiver
	for _, power := range OwnedPowers(dto) {
		givers = append(givers, wordedGiver{TraitGiver{Name: traitGiverName(power)}, power.WordedEffects})
	}
	for _, effect := range dto.ActiveEffects {
		givers = append(givers, wordedGiver{TraitGiver{Name: spellWithChoice(effect), Scope: effect.Scope}, SpellWordedEffects(effect)})
	}
	if dto.Ruleset == nil {
		return givers, nil
	}
	character, err := EngineCharacterFrom(dto)
	if err != nil {
		return givers, err
	}
	partners, _ := dto.Ruleset.PartnersOf(character)
	for _, partner := range partners {
		if partner.InLimit {
			givers = append(givers, wordedGiver{TraitGiver{Name: partner.GiverName()}, partner.WordedEffects()})
		}
	}
	return givers, nil
}

// grantedImmunities são as imunidades que barram condição, com a fobia da raça que cada uma deixa passar.
func grantedImmunities(dto CharacterDTO) ([]engine.GrantedImmunity, error) {
	givers, err := wordedGiversOf(dto)
	if err != nil {
		return nil, err
	}
	var granted []engine.GrantedImmunity
	var phobias []string
	for _, giver := range givers {
		for _, effect := range giver.worded {
			if effect.Category == book.WordedPhobia {
				phobias = append(phobias, effect.Conditions...)
			}
		}
	}
	for _, giver := range givers {
		for _, effect := range giver.worded {
			if effect.Category != book.WordedImmunity {
				continue
			}
			immunity := engine.GrantedImmunity{By: giver.Name, Conditions: effect.Conditions, EffectTypes: effect.EffectTypes}
			if effect.SparesPhobias {
				immunity.Spares = phobias
			}
			granted = append(granted, immunity)
		}
	}
	return granted, nil
}

// SpellWordedEffects são os efeitos em texto da magia que deixou o efeito na ficha, lidos do livro, os da versão
// escolhida na que se escolhe; nenhum no efeito que não é magia.
//
//	sheet.SpellWordedEffects(velocidade) // [{action, "+1 ação (padrão ou movimento) por turno"} …]
func SpellWordedEffects(effect EffectDTO) []book.WordedEffect {
	spell, known := book.SpellByID(effect.CatalogID)
	if !known || spell.Buff == nil {
		return nil
	}
	if choice, chosen := ChosenBuff(effect); chosen {
		return choice.WordedEffects
	}
	return spell.Buff.WordedEffects
}

// spellWithChoice é a magia com a versão escolhida: "Invulnerabilidade, proteção mental".
func spellWithChoice(effect EffectDTO) string {
	name := spellName(effect.CatalogID)
	if choice, chosen := ChosenBuff(effect); chosen {
		return name + ", " + strings.ToLower(choice.Name)
	}
	return name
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
