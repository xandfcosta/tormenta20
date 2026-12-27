package sheetui

import (
	"fmt"
	"strconv"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O CATALISADOR NA FOLHA DA MAGIA (ver GLOSSARY): um campo só, com o que serve para ela; o guardado aparece trancado,
// dizendo por quê. A prévia do dado e do custo segue a escolha, e quem confere e gasta é o servidor.

// catalystChoice é um catalisador no campo da folha.
type catalystChoice struct {
	sheet.Catalyst
	// Lasts diz que ele vale também nas rolagens depois da conjuração.
	Lasts bool
}

// catalystChoicesOf são os catalisadores da mochila que servem para a magia.
func catalystChoicesOf(catalysts []sheet.Catalyst, spell book.Spell) []catalystChoice {
	choices := make([]catalystChoice, 0, len(catalysts))
	for _, catalyst := range catalysts {
		choices = append(choices, catalystChoice{Catalyst: catalyst, Lasts: catalyst.LastsIn(spell)})
	}
	return choices
}

func (c catalystChoice) value() string { return strconv.FormatInt(c.ItemID, 10) }

// label é o que a opção diz: "Baga-de-fogo ×2 · +1d6 de dano de fogo", e no trancado o porquê no lugar do efeito.
func (c catalystChoice) label() string {
	name := c.Name
	if c.Quantity > 1 {
		name += " ×" + strconv.FormatInt(c.Quantity, 10)
	}
	if c.Lock != "" {
		return name + " · " + c.Lock
	}
	return name + " · " + sheet.WrittenCatalyst(c.Effect)
}

// spending é o que a folha avisa com ele escolhido: o que se gasta, e que ele segue valendo na magia que rola depois.
func (c catalystChoice) spending() string {
	if c.Lasts {
		return "Conjurar gasta 1 " + c.Name + ", que vale em todas as rolagens da magia."
	}
	return "Conjurar gasta 1 " + c.Name + "."
}

// picked é a expressão "é este o escolhido".
func (c catalystChoice) picked() string { return "$spell_catalyst == '" + c.value() + "'" }

// spendable são os que se podem gastar agora: só eles mexem na prévia.
func spendable(choices []catalystChoice) []catalystChoice {
	free := []catalystChoice{}
	for _, c := range choices {
		if c.Lock == "" {
			free = append(free, c)
		}
	}
	return free
}

// withTheCatalysts soma às expressões de uma parcela o que cada catalisador faz com ela, pela mesma conta que o servidor
// usa (`sheet.ImprovedDice`). As faces viram expressão só quando algum as muda.
func withTheCatalysts(choices []catalystChoice, kind string, dice engine.DiceSum, count, bonus string) (newCount, faces, newBonus string) {
	newCount, faces, newBonus = count, strconv.Itoa(dice.Faces), bonus
	for _, c := range spendable(choices) {
		better := sheet.ImprovedDice(c.Effect, kind, dice)
		if more := better.Count - dice.Count; more != 0 {
			newCount += fmt.Sprintf(" + (%s ? %d : 0)", c.picked(), more)
		}
		if better.Faces != dice.Faces {
			faces = fmt.Sprintf("(%s ? %d : %s)", c.picked(), better.Faces, faces)
		}
		// POR DADO, e os aprimoramentos somam dado: a conta é sobre a expressão dos dados, e não sobre os da base.
		if better.Bonus != dice.Bonus {
			newBonus += fmt.Sprintf(" + (%s ? %d * (%s) : 0)", c.picked(), c.Effect.HealingPerDie, count)
		}
	}
	return newCount, faces, newBonus
}

// withTheCatalystCut desconta do custo o catalisador que o corta, sem descer de 1 PM (p226).
func withTheCatalystCut(choices []catalystChoice, cost string) string {
	for _, c := range spendable(choices) {
		if cut := -c.Effect.PMCost; cut != 0 {
			cost = fmt.Sprintf("(%s ? Math.max(1, %s - %d) : %s)", c.picked(), cost, cut, cost)
		}
	}
	return cost
}
