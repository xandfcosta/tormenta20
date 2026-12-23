package sheet

import (
	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O PM PAGO NO TESTE DE PERÍCIA (ALE-489): quais gastos a ficha tem para uma
// perícia. A conta é do `book.SkillSpendOffers`; aqui se resolve a POSSE e o
// que a perícia é nesta ficha.

// SkillSpendOffersFor são os gastos que esta ficha pode fazer num teste de
// `skill`, já com o valor de cada um.
//
//	offers := SkillSpendOffersFor(dto, computed, "Diplomacia")
func SkillSpendOffersFor(dto CharacterDTO, computed engine.ComputedSheet, skill string) []book.SkillSpendOffer {
	return PrepareSkillSpends(dto, computed).For(skill)
}

// SkillSpends é o que os gastos de PM de uma ficha pedem e que NÃO depende da
// perícia: as ativações que ela possui, os atributos, os totais e as flags
// acesas. A página de Perícias o prepara uma vez e pergunta perícia a
// perícia — prepará-lo por perícia remontava os poderes e rodava o motor dos
// itens 29 vezes por página (ALE-520).
type SkillSpends struct {
	computed engine.ComputedSheet
	owned    []book.Activation
	target   book.SkillSpendTarget
}

// PrepareSkillSpends monta o que os gastos pedem, uma vez por ficha.
//
//	spends := PrepareSkillSpends(dto, computed)
//	for _, skill := range skills { offers := spends.For(skill) }
func PrepareSkillSpends(dto CharacterDTO, computed engine.ComputedSheet) SkillSpends {
	prepared := SkillSpends{computed: computed}
	index := OwnedIndexOf(dto)
	for _, a := range book.Activations() {
		if a.SkillSpend != nil && index.Owns(a) {
			prepared.owned = append(prepared.owned, a)
		}
	}
	if len(prepared.owned) == 0 {
		return prepared
	}
	attributes := map[string]int{}
	for key, attr := range computed.Attributes {
		attributes[key] = attr.Total
	}
	totals, trainedIn := map[string]int{}, map[string]bool{}
	for _, e := range computed.Expertises {
		totals[e.Name], trainedIn[e.Name] = e.Total, e.Trained
	}
	prepared.target = book.SkillSpendTarget{
		TrainingBonus: engine.TrainingBonusForLevel(int(dto.Level)), Attributes: attributes,
		Totals: totals, TrainedIn: trainedIn,
		Flags: sheetFlags(dto), PowerPicks: PowerPicks(dto.PowerChoices),
		Cost: AbilityCostRules(dto),
	}
	return prepared
}

// For são os gastos num teste de `skill`, já com o valor de cada um.
func (s SkillSpends) For(skill string) []book.SkillSpendOffer {
	if len(s.owned) == 0 {
		return nil
	}
	target := s.target
	target.Skill, target.Trained, target.TrainedOnly = skill, IsTrained(s.computed, skill), TrainedOnly(skill)
	target.Attribute = bookAttributeOf(s.computed, skill)
	return book.SkillSpendOffers(s.owned, target)
}

// bookAttributeOf é o atributo da perícia no LIVRO — o Palpite Fundamentado
// fala da perícia "originalmente baseada" em Int ou Sab (p90), e não do
// atributo que a ficha trocou. A perícia inventada usa o dela.
func bookAttributeOf(computed engine.ComputedSheet, skill string) string {
	for _, e := range book.Expertises() {
		if e.Name == skill {
			return e.Attribute
		}
	}
	for _, e := range computed.Expertises {
		if e.Name == skill {
			return e.Attribute
		}
	}
	return ""
}

// sheetFlags são as flags acesas na ficha — a cena paga do Detetive (p91).
func sheetFlags(dto CharacterDTO) map[string]bool {
	effects, _, err := CharacterEffects(dto)
	if err != nil {
		return nil
	}
	return effects.Flags
}

// TrainedOnly diz se o livro só deixa rolar a perícia com treino (p115). O
// ofício inventado pelo jogador é sempre "só treinada", como a tela já o trata:
// inventar um saber e não tê-lo treinado não é um estado que signifique nada.
func TrainedOnly(skill string) bool {
	for _, e := range book.Expertises() {
		if e.Name == skill {
			return e.TrainedOnly
		}
	}
	return true
}

// IsTrained diz se a perícia é treinada na ficha computada.
func IsTrained(computed engine.ComputedSheet, name string) bool {
	for _, e := range computed.Expertises {
		if e.Name == name {
			return e.Trained
		}
	}
	return false
}

// ExpertiseTotalOf acha o valor da perícia na ficha COMPUTADA, pelo nome que a
// tela mostra.
//
// Pelo NOME e não por um id, porque é o nome que a perícia inventada tem: o
// Ofício que o jogador criou não está em catálogo nenhum, e um id o deixaria de
// fora da única parte do gesto que lhe interessa.
func ExpertiseTotalOf(computed engine.ComputedSheet, name string) (int, bool) {
	for _, expertise := range computed.Expertises {
		if expertise.Name == name {
			return expertise.Total, true
		}
	}
	return 0, false
}
