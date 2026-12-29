package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/engine"
)

// castPrice é o PM de uma conjuração, com o que a recusa do limite por magia ainda pergunta dele.
type castPrice struct {
	total           int
	withoutAugments int
	// at é a magia com quem a lança e o corte do catalisador, como a conta a leu.
	at engine.SpellAt
}

// priceOf é o PM desta conjuração com tudo o que o muda: os aprimoramentos já somados em `augmentPm`, os cortes da ficha e o
// catalisador. A conta é uma só, para o que se cobra (`CastAskedOf`) e para o que a folha anuncia (`PmBeforeTheCast`).
func (s SpellOnTheSheet) priceOf(effects engine.ItemEffects, picks []AugmentPick, augmentPm int, catalyst *Catalyst) (castPrice, error) {
	basePm := SpellBasePmCost[s.Spell.Circle]
	// O TRUQUE zera a conjuração INTEIRA e não só a parte dele: "reduz seu custo
	// em PM para zero" (p171). Tratado como um aprimoramento de +0 PM, o custo
	// base ficava de pé e a versão mais simples da magia saía pelo preço da
	// normal.
	//
	// O `augmentPm` também vai a zero, e não por precaução: o truque é
	// `Exclusive`, então o `AugmentPrice` já recusou qualquer companhia e não
	// há segunda parcela — zerar aqui diz isso em voz alta em vez de depender de
	// uma invariante que mora noutra função.
	if s.ChoosesTheCantrip(picks) {
		basePm, augmentPm = 0, 0
	}
	// QUEM LANÇA a magia é a pergunta das duas contas, e não a lista do verbete: o bardo de evocação lança a
	// Bola de Fogo, que lista só o Arcanista (p44).
	price := castPrice{at: s.At()}
	price.total = effects.SpellPmCost(basePm, augmentPm, price.at)
	if catalyst != nil && catalyst.Effect.PMCost != 0 {
		withoutTheCut := price.total
		price.at.CatalystCut = catalyst.Effect.PMCost
		price.total = effects.SpellPmCost(basePm, augmentPm, price.at)
		// O CORTE QUE NÃO CORTA gastaria o item à toa: a magia já sai pelo piso de 1 PM (p226), ou de graça no truque.
		if price.total == withoutTheCut {
			return castPrice{}, fmt.Errorf("%s não baixa o custo de %s: ela já sai por %d PM", catalyst.Name, s.Spell.Name, price.total)
		}
	}
	price.withoutAugments = effects.SpellPmCost(basePm, 0, price.at)
	return price, nil
}

// PmBeforeTheCast é o PM que a conjuração de `onSheet` cobraria com estas escolhas, sem conferir se ele cabe. Os `effects`
// são os da ficha já calculada. O erro é uma frase para a folha: a escolha que o livro não aceita, ou o catalisador que não
// corta nada.
//
//	pm, err := sheet.PmBeforeTheCast(dto, computed.Effects(), onSheet, picks)
func PmBeforeTheCast(dto CharacterDTO, effects engine.ItemEffects, onSheet SpellOnTheSheet, picks CastPicks) (int, error) {
	augmentPm, refusal := onSheet.AugmentPrice(picks.Augments, picks.PowerAugments)
	if refusal != "" {
		return 0, errors.New(refusal)
	}
	catalyst, err := catalystChosen(dto, onSheet.Spell, picks.CatalystItem)
	if err != nil {
		return 0, err
	}
	price, err := onSheet.priceOf(effects, picks.Augments, augmentPm, catalyst)
	return price.total, err
}
