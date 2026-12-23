package character

import (
	"t20engine/domain/book"
	"t20engine/domain/live"
)

// theHPCost rola o custo em PV do Usar, ou confere o total que a mesa rolou na mão (o dado da mesa é de
// primeira classe), pronto para a faixa da mesa: "Homúnculo · forma guardiã", 1d6 (4). Nil na ativação sem custo
// em PV. Ele roda ANTES de o PM sair, para o total impossível ser recusado sem cobrar nada.
func (roll dieRoller) theHPCost(spec book.Activation, told *int) (*SpellCast, error) {
	if spec.HPCost == nil {
		return nil, nil
	}
	var fromTheTable []int
	if told != nil {
		fromTheTable = []int{*told}
	}
	rolled, err := roll.theParts(spec.Name, []book.SpellRoll{{Dice: spec.HPCost.Dice, Note: "PV perdidos"}}, fromTheTable)
	if err != nil {
		return nil, err
	}
	return &SpellCast{Name: spec.Name, Kind: live.RollOfThePower, Option: spec.HPCost.Buys, Parts: rolled}, nil
}
