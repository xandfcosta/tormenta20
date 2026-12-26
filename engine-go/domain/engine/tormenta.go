package engine

import (
	"fmt"
	"slices"
)

// carismaLossFromPowers é a perda de Carisma por `powerCount` poderes da Tormenta (p136): o enésimo custa
// 1 + (n-1)/2, o que dá 1, 2, 4, 6, 9, 12…
func carismaLossFromPowers(powerCount int) int {
	total := 0
	for k := 1; k <= powerCount; k++ {
		total += 1 + (k-1)/2
	}
	return total
}

// tormentaPowersHeld são os poderes da Tormenta que a ficha tem, sem repetir, venham da classe, da origem ou da raça. Só
// o que a troca da Deformidade deu fica isento da perda de Carisma (p24).
func (r *Ruleset) tormentaPowersHeld(ch Character) []heldPower {
	held := []heldPower{}
	add := func(power heldPower) {
		repeated := slices.ContainsFunc(held, func(other heldPower) bool { return other.id == power.id })
		if r.isTormentaPower(power.id) && !repeated {
			held = append(held, power)
		}
	}
	for _, id := range parseChoiceSet(ch.ClassPowers).list {
		add(heldPower{id: id})
	}
	for _, id := range r.OriginPickedPowerIDs(ch) {
		add(heldPower{id: id})
	}
	for _, power := range r.raceHeld(ch) {
		add(power)
	}
	return held
}

// tormentaPowerCount são quantos poderes da Tormenta a ficha tem para os números que crescem e para os pré-requisitos
// (p136-137). O bônus de perícia da Deformidade "conta como um poder da Tormenta" (p24), e entra na conta.
func (r *Ruleset) tormentaPowerCount(ch Character) int {
	return len(r.tormentaPowersHeld(ch)) + r.deformitySkills(ch)
}

// TormentaPowersBesides são os poderes da Tormenta da ficha fora o de id dado, que ela pode ter ou não: é a conta do
// pré-requisito "quatro outros poderes da Tormenta".
//
//	world.TormentaPowersBesides(ch, "asas-insetoides") // 2
func (r *Ruleset) TormentaPowersBesides(ch Character, id string) int {
	count := r.tormentaPowerCount(ch)
	if slices.ContainsFunc(r.tormentaPowersHeld(ch), func(held heldPower) bool { return held.id == id }) {
		count--
	}
	return count
}

// deformitySkills são os bônus de perícia da Deformidade que a ficha não trocou por um poder.
func (r *Ruleset) deformitySkills(ch Character) int {
	count := 0
	for _, applied := range r.appliedRaces(ch) {
		for _, ability := range applied.race.Abilities {
			if !ability.isTormentaSwap() {
				continue
			}
			for _, pick := range applied.choice.abilityPicks[ability.ID] {
				if !r.isPower(pick) {
					count++
				}
			}
		}
	}
	return count
}

// GrownByTormenta são os modificadores com o `per: tormentaPowers` já resolvido para esta ficha: o número sai pronto e sem
// escala, como se o livro o tivesse escrito. O que não cresce com a Tormenta passa como está.
//
// A coleta o chama para o que vale sempre, e o uso de um poder para o que ele concede: o efeito em vigor guarda o número
// de quando o poder foi usado.
//
//	world.GrownByTormenta(ch, asas) // voo 9m com nenhum outro poder; 15m com quatro
func (r *Ruleset) GrownByTormenta(ch Character, mods []Modifier) []Modifier {
	others := max(0, r.tormentaPowerCount(ch)-1)
	grown := make([]Modifier, len(mods))
	for i, m := range mods {
		grown[i] = growWithTormenta(m, others)
	}
	return grown
}

func growWithTormenta(m Modifier, others int) Modifier {
	if m.Scale == nil || m.Scale.Per != "tormentaPowers" {
		return m
	}
	each := m.Scale.Each
	if each == 0 {
		each = amountInBookUnits(m.Target, m.Amount)
	}
	m.Amount += amountInEngineUnits(m.Target, each*float64(others/m.Scale.Step))
	m.Scale = nil
	return m
}

// tormentaActiveItems são os poderes da Tormenta que dão número sempre, cada um com o próprio nome.
func (r *Ruleset) tormentaActiveItems(ch Character) []ActiveItem {
	items := []ActiveItem{}
	for _, held := range r.tormentaPowersHeld(ch) {
		power := r.book.tormentaPowers[held.id]
		if len(power.Modifiers) == 0 {
			continue
		}
		items = append(items, ActiveItem{
			SourceID: held.id, Source: power.Name, Equipped: &vestedWear, Modifiers: r.GrownByTormenta(ch, power.Modifiers),
		})
	}
	return items
}

// tormentaCarismaItem é a perda de Carisma pelos poderes da Tormenta que contam para ela (p136).
func (r *Ruleset) tormentaCarismaItem(ch Character) *ActiveItem {
	count := 0
	for _, held := range r.tormentaPowersHeld(ch) {
		if !held.charismaExempt {
			count++
		}
	}
	if count == 0 {
		return nil
	}
	return &ActiveItem{
		// Sem id de verbete: a fonte é o CONJUNTO de poderes da Tormenta, e não
		// um deles. O id fica vazio de propósito.
		Source:   "Poderes da Tormenta",
		Equipped: &vestedWear,
		Modifiers: []Modifier{{
			Target:    ModifierTarget{K: "attribute", Name: "charisma"},
			Amount:    -carismaLossFromPowers(count),
			BonusType: "untyped",
			Note:      fmt.Sprintf("%d poder(es) da Tormenta (p136)", count),
		}},
	}
}
