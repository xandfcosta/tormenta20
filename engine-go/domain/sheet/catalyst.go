package sheet

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O CATALISADOR (ver GLOSSARY): o item de uso único que melhora a magia em que se gasta (p160-161). Quem conjura o
// escolhe na folha da magia, um por conjuração, e ele precisa estar na mão. O que mexe no dado ou na CD vale em cada
// rolagem da magia, inclusive nas que vêm depois da conjuração (decisão do dono).

// Catalyst é um catalisador da mochila que serve para uma magia, ou o que uma magia em vigor já gastou — esse sem linha
// na mochila (`ItemID` e `Quantity` zero).
type Catalyst struct {
	ItemID    int64
	CatalogID string
	Name      string
	Quantity  int64
	Effect    book.CatalystEffect
	// Lock é por que ele não se gasta agora, vazio quando se pode: a folha o mostra trancado, e o servidor recusa com
	// a mesma frase.
	Lock string
}

// catalystEffectOf é o que o item faz como catalisador, ou nil no que não é um.
func catalystEffectOf(catalogID *string) *book.CatalystEffect {
	if catalogID == nil {
		return nil
	}
	entry := book.ItemByID(*catalogID)
	if entry == nil || entry.Consumable == nil {
		return nil
	}
	return entry.Consumable.Catalyst
}

// CatalystsFor são os catalisadores da mochila que servem para `spell`, os da mão na frente. O mesmo catalisador em
// duas linhas aparece uma vez, e a da mão vence: a guardada só diria que falta empunhar o que já está empunhado.
//
//	sheet.CatalystsFor(dto, spell) // na Bola de Fogo, a Baga-de-fogo na mão, e a Essência abissal guardada, trancada
func CatalystsFor(dto CharacterDTO, spell book.Spell) []Catalyst {
	var inHand, stowed []Catalyst
	seen := map[string]bool{}
	for _, wielded := range []bool{true, false} {
		for _, item := range dto.Items {
			effect := catalystEffectOf(item.CatalogID)
			if effect == nil || isWielded(item) != wielded || seen[*item.CatalogID] || !catalystServes(*effect, spell) {
				continue
			}
			seen[*item.CatalogID] = true
			if one := catalystFrom(item, *effect); wielded {
				inHand = append(inHand, one)
			} else {
				stowed = append(stowed, one)
			}
		}
	}
	return append(inHand, stowed...)
}

func catalystFrom(item ItemDTO, effect book.CatalystEffect) Catalyst {
	catalyst := Catalyst{ItemID: item.ID, CatalogID: *item.CatalogID, Name: item.Name, Quantity: item.Quantity, Effect: effect}
	if !isWielded(item) {
		catalyst.Lock = "guardado: empunhe na Mochila"
	}
	return catalyst
}

// catalystOfTheBook é o catalisador pelo id do verbete, nil no id vazio e no que não é um.
func catalystOfTheBook(catalogID string) *Catalyst {
	effect := catalystEffectOf(&catalogID)
	if effect == nil {
		return nil
	}
	return &Catalyst{CatalogID: catalogID, Name: book.ItemByID(catalogID).Name, Effect: *effect}
}

func isWielded(item ItemDTO) bool {
	return item.Equipped != nil && (*item.Equipped == "wielded" || *item.Equipped == "wielded2")
}

// catalystChosen confere o catalisador escolhido para esta magia, nil quando a conjuração não gasta nenhum.
func catalystChosen(dto CharacterDTO, spell book.Spell, itemID int64) (*Catalyst, error) {
	if itemID == 0 {
		return nil, nil
	}
	i := slices.IndexFunc(dto.Items, func(item ItemDTO) bool { return item.ID == itemID })
	if i < 0 {
		return nil, fmt.Errorf("o item %d não é desta ficha", itemID)
	}
	item := dto.Items[i]
	effect := catalystEffectOf(item.CatalogID)
	if effect == nil {
		return nil, fmt.Errorf("%s não é um catalisador", item.Name)
	}
	if !catalystServes(*effect, spell) {
		return nil, fmt.Errorf("%s não melhora %s: %s", item.Name, spell.Name, WrittenCatalyst(*effect))
	}
	catalyst := catalystFrom(item, *effect)
	if catalyst.Lock != "" {
		return nil, fmt.Errorf("%s está %s para gastá-lo na magia (p160)", item.Name, catalyst.Lock)
	}
	return &catalyst, nil
}

// catalystServes diz se o catalisador melhora esta magia: a da escola dele, a que tem resistência para a CD subir, e a
// que rola o dado que ele aumenta — "só funcionam em magias que já causem dano" (p160).
func catalystServes(effect book.CatalystEffect, spell book.Spell) bool {
	if effect.School != "" && effect.School != spell.School {
		return false
	}
	if effect.DC != 0 {
		return book.SpellResistanceWritten(spell) != ""
	}
	if effect.PMCost != 0 {
		return true
	}
	if _, improved := improvedByCatalyst(effect, spell.Rolls); improved {
		return true
	}
	if improvesAny(effect, rollsAfterTheCast(spell)) {
		return true
	}
	return slices.ContainsFunc(spell.Augments, func(a book.SpellAugment) bool {
		_, improved := improvedByCatalyst(effect, a.Rolls)
		return improved
	})
}

// rollsAfterTheCast são os dados do verbete que a magia rola depois de conjurada: o da vez, por versão, o de cada ação e
// o que ela deixa na criatura atingida. O dardo que rola o efeito normal da magia não entra: o dado dele é o da
// conjuração.
func rollsAfterTheCast(spell book.Spell) [][]book.SpellRoll {
	var rolls [][]book.SpellRoll
	if spell.TurnRoll != nil {
		for _, version := range spell.TurnRoll.Versions {
			rolls = append(rolls, version.Rolls)
		}
	}
	if spell.Actions != nil {
		for _, action := range spell.Actions.Options {
			rolls = append(rolls, action.Rolls)
		}
	}
	if spell.Lingering != nil {
		rolls = append(rolls, spell.Lingering.Rolls)
	}
	return rolls
}

func improvesAny(effect book.CatalystEffect, rolls [][]book.SpellRoll) bool {
	return slices.ContainsFunc(rolls, func(parts []book.SpellRoll) bool {
		_, improved := improvedByCatalyst(effect, parts)
		return improved
	})
}

// LastsIn diz se o catalisador ainda melhora alguma rolagem desta magia depois da conjuração, para a folha avisar.
func (c Catalyst) LastsIn(spell book.Spell) bool {
	if c.Effect.DC != 0 {
		return spell.TurnRoll != nil || spell.Actions != nil || spell.Lingering != nil && spell.Lingering.RepeatsSave
	}
	return improvesAny(c.Effect, rollsAfterTheCast(spell))
}

// OnTheLaterRoll são as parcelas de uma rolagem depois da conjuração, melhoradas; iguais sem catalisador, ou quando ele
// não alcança nenhuma: a cura do Manto de Luz não leva a baga, e a recusa já aconteceu ao conjurar.
func (c *Catalyst) OnTheLaterRoll(parts []book.SpellRoll) []book.SpellRoll {
	if c == nil {
		return parts
	}
	improved, _ := improvedByCatalyst(c.Effect, parts)
	return improved
}

// ImprovedByTheCatalyst são as parcelas desta conjuração, já com os aprimoramentos, com o catalisador dela. O que mexe no
// dado e não acha nenhum para mexer, nem agora nem nas rolagens que a magia deixa para depois, é recusado: gastar o item
// sem efeito seria o app calar o erro.
func (asked CastAsked) ImprovedByTheCatalyst(parts []book.SpellRoll) ([]book.SpellRoll, error) {
	catalyst := asked.Catalyst
	if catalyst == nil || catalyst.Effect.PMCost != 0 || catalyst.Effect.DC != 0 {
		return parts, nil
	}
	improved, changed := improvedByCatalyst(catalyst.Effect, parts)
	later := rollsAfterTheCast(asked.OnSheet.Spell)
	if asked.OnSheet.Charges(asked.Augments) > 0 {
		later = append(later, asked.OnSheet.Spell.Rolls)
	}
	if !changed && !improvesAny(catalyst.Effect, later) {
		return nil, fmt.Errorf("%s não muda o dado desta conjuração de %s: %s",
			catalyst.Name, asked.OnSheet.Spell.Name, WrittenCatalyst(catalyst.Effect))
	}
	return improved, nil
}

// improvedByCatalyst devolve as parcelas melhoradas, e se alguma mudou.
func improvedByCatalyst(effect book.CatalystEffect, parts []book.SpellRoll) ([]book.SpellRoll, bool) {
	out, changed := slices.Clone(parts), false
	for i, part := range out {
		dice, err := engine.ParseDiceSum(part.Dice)
		if err != nil {
			continue
		}
		better := ImprovedDice(effect, part.Kind, dice)
		if better != dice {
			out[i].Dice, changed = better.String(), true
		}
	}
	if effect.Adds != nil && slices.ContainsFunc(out, book.IsDamageRoll) {
		return append(out, *effect.Adds), true
	}
	return out, changed
}

// ImprovedDice é a soma de uma parcela depois do catalisador; igual à de antes quando ele não a alcança.
//
// O dado a mais do Dente-de-dragão entra em cada dano da magia (decisão do dono), e não no aumento sem tipo da Lança
// Ígnea: ele é dado a mais do mesmo dano, e não outro dano.
func ImprovedDice(effect book.CatalystEffect, kind string, dice engine.DiceSum) engine.DiceSum {
	roll := book.SpellRoll{Kind: kind}
	if effect.OneMoreDie && kind != "" && book.IsDamageRoll(roll) {
		dice.Count++
	}
	if effect.RaisesDiceOf != "" && strings.Contains(kind, effect.RaisesDiceOf) {
		dice.Faces = raisedDie(dice.Faces)
	}
	if book.IsHealingRoll(roll) {
		dice.Bonus += effect.HealingPerDie * dice.Count
	}
	return dice
}

// raisedDie é o dado uma categoria acima, de d4 até d12, o máximo (p161).
func raisedDie(faces int) int {
	if faces < 4 || faces > 10 {
		return faces
	}
	return faces + 2
}

// WrittenCatalyst é o que o catalisador faz, escrito para a folha e a recusa.
//
//	sheet.WrittenCatalyst(effect) // "+1d6 de dano de fogo", na Baga-de-fogo
func WrittenCatalyst(effect book.CatalystEffect) string {
	school := strings.ToLower(book.SchoolName(effect.School))
	switch {
	case effect.Adds != nil:
		return "+" + effect.Adds.Dice + " de dano de " + effect.Adds.Kind
	case effect.OneMoreDie:
		return "+1 dado em cada dano da magia"
	case effect.RaisesDiceOf != "":
		return "dados de dano de " + effect.RaisesDiceOf + " sobem uma categoria"
	case effect.HealingPerDie != 0:
		return fmt.Sprintf("%s PV por dado de cura", book.WithSign(effect.HealingPerDie))
	case effect.DC != 0:
		return fmt.Sprintf("%s na CD das magias de %s", book.WithSign(effect.DC), school)
	default:
		return fmt.Sprintf("%s PM nas magias de %s", book.WithSign(effect.PMCost), school)
	}
}
