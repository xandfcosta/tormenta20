package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
)

// RerollOffersFor são os "rolar de novo" que esta ficha tem para a perícia
// rolada.
//
//	offers := RerollOffersFor(dto, "Diplomacia") // [Etiqueta 1 PM]
func RerollOffersFor(dto CharacterDTO, skill string) []book.SkillSpendOffer {
	return rerollOffersOf(dto, book.SkillSpendTarget{Skill: skill, Flags: sheetFlags(dto)})
}

// rerollOffersOf são as ofertas das ativações de rolar de novo que a ficha
// POSSUI, para o teste do alvo.
func rerollOffersOf(dto CharacterDTO, target book.SkillSpendTarget) []book.SkillSpendOffer {
	owned, index := []book.Activation{}, OwnedIndexOf(dto)
	for _, a := range book.Activations() {
		if a.SkillSpend != nil && a.SkillSpend.Kind == book.SpendReroll && index.Owns(a) {
			owned = append(owned, a)
		}
	}
	if len(owned) == 0 {
		return nil
	}
	target.Cost = AbilityCostRules(dto)
	return book.RerollOffers(owned, target)
}

// AttackRerollOffersFor são os "rolar de novo" que esta ficha tem para o
// ataque com a arma `weaponID`.
//
//	offers := AttackRerollOffersFor(dto, true, "espada-longa") // [Mestre em Arma 2 PM]
func AttackRerollOffersFor(dto CharacterDTO, melee bool, weaponID string) []book.SkillSpendOffer {
	skill := "Pontaria"
	if melee {
		skill = "Luta"
	}
	return rerollOffersOf(dto, book.SkillSpendTarget{
		Skill: skill, Flags: sheetFlags(dto), PowerPicks: PowerPicks(dto.PowerChoices), WeaponID: weaponID,
	})
}

// IncomeOf é a renda que o gesto Receber do poder soma ao dinheiro desta ficha: a do verbete vezes o nível na classe
// que o dá. Zero quando o poder não tem renda.
//
//	IncomeOf(dto, *book.ActivationOf("class.cavaleiro.titulo", "")) // 200 no 10º nível de cavaleiro
func IncomeOf(dto CharacterDTO, spec book.Activation) int {
	return spec.IncomePerLevel * ClassPowerLevel(dto, spec.ID)
}

// CumulativesInTheAir são os poderes cumulativos que ESTE personagem tem, com a
// postura deles acesa quando o golpe foi proposto e o gatilho casando.
//
// AS TRÊS CONDIÇÕES JUNTAS, e nenhuma é dispensável: sem a posse, todo bárbaro
// acumularia; sem a postura, a Sangue dos Inimigos valeria fora da fúria, que é
// metade do poder; sem o gatilho, um crítico subiria o bônus de um poder que
// só acumula ao derrubar.
//
// A PROPOSTA É UM RETRATO do personagem (decisão do dono), e por isso a postura de agora
// não entra: ligar a Fúria depois do crítico não sobe nada, e encerrá-la antes do ✓ não
// tira. Encerrada, ela já não leva embora o bônus gravado depois: ele fica até a cena
// acabar, ou até a próxima fúria acabar.
func CumulativesInTheAir(dto CharacterDTO, atProposal, triggers []string) []book.Activation {
	outside := []book.Activation{}
	for _, spec := range book.Activations() {
		if spec.Cumulative == nil || !slices.Contains(triggers, spec.Cumulative.On) {
			continue
		}
		// O Foco de Batalha é a própria postura: ele não pede outra postura, e acumula
		// pela dele.
		stance := spec.RequiresFlag
		if stance == "" && spec.Kind == "stance" {
			stance = spec.ID
		}
		if stance != "" && !slices.Contains(atProposal, stance) {
			continue
		}
		if !OwnsActivation(dto, spec) {
			continue
		}
		outside = append(outside, spec)
	}
	return outside
}

// RerollOfferPaidBy acha em `offers` o "rolar de novo" `key` e confere que a ficha paga o PM dele, para recusar antes
// de rolar. `what` é o que se rola de novo, na recusa.
//
//	offer, err := RerollOfferPaidBy(dto, AttackRerollOffersFor(dto, true, "espada-longa"), "mestre-em-arma", "este ataque")
func RerollOfferPaidBy(dto CharacterDTO, offers []book.SkillSpendOffer, key, what string) (book.SkillSpendOffer, error) {
	at := slices.IndexFunc(offers, func(o book.SkillSpendOffer) bool { return o.Key == key })
	if at < 0 {
		return book.SkillSpendOffer{}, fmt.Errorf("%s não tem %q para rolar de novo %s", dto.Name, key, what)
	}
	offer := offers[at]
	if offer.PM > int(dto.ManaAvailable()) {
		return book.SkillSpendOffer{}, fmt.Errorf("%s pede %d PM, e %s tem %d", offer.Name, offer.PM, dto.Name, dto.ManaAvailable())
	}
	return offer, nil
}
