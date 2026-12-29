package sheetui

import (
	"fmt"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O DADO NA PRÉVIA DA CONJURAÇÃO (ver `spell_cast_preview.go`): uma linha por parcela, com o campo do total rolado na mão. A
// conta é a `sheet.CastAsked.Dice`, a mesma que a conjuração rola.

// spellHandFields é o máximo de parcelas de uma conjuração, e de campos "ou rolei": as quatro esferas da Barragem
// Elemental e a do catalisador.
const spellHandFields = 5

// spellRollPreview é o que a folha diz do dado: as parcelas, e o que vale além delas.
type spellRollPreview struct {
	Parts []spellRollPart
	// Maximized diz que as parcelas não rolam: saem no máximo (p62), e a folha não oferece o campo da mão.
	Maximized bool
	// Help é o que se diz embaixo: a parcela de cada poder, o dado que não sai na conjuração, ou o que falta escolher.
	Help string
}

// spellRollPart é uma parcela escrita ("6d6 de fogo") e a condição do texto dela.
type spellRollPart struct {
	Written string
	Note    string
}

// spellRollPreviewOf escreve o dado que a conjuração rolaria com estas escolhas. A escolha que falta vira a frase dela.
//
//	spellRollPreviewOf(dto, powers, onSheet, picks).Parts[0].Written // "8d6 de fogo"
func spellRollPreviewOf(dto sheet.CharacterDTO, powers sheet.SpellRollPowers, onSheet sheet.SpellOnTheSheet, picks sheet.CastPicks) spellRollPreview {
	dice, catalyst, err := sheet.DiceBeforeTheCast(dto, powers, onSheet, picks)
	if err != nil {
		return spellRollPreview{Help: capitalized(err.Error())}
	}
	if dice.Charges > 0 {
		return spellRollPreview{Help: fmt.Sprintf("Conjurar cria %d × %s. O dado se rola depois, em cada um, na aba Ações.",
			dice.Charges, onSheet.Actions(picks.Augments).Options[0].Name)}
	}
	if dice.ByText {
		return spellRollPreview{Help: "Um aprimoramento mudou o dado para um que não sai na conjuração: role pelo texto dele."}
	}
	preview := spellRollPreview{Maximized: dice.Maximize}
	for i, part := range dice.Parts {
		written := spellRollPart{Written: writtenSpellPart(part), Note: part.Note}
		if dice.Maximize {
			written = maximizedPart(part)
		}
		// O DADO A MAIS do catalisador é a última parcela, e leva a marca para não se ler como um dano da magia.
		if catalyst != nil && catalyst.Effect.Adds != nil && i == len(dice.Parts)-1 && part == *catalyst.Effect.Adds {
			written.Written += " a mais"
		}
		preview.Parts = append(preview.Parts, written)
	}
	preview.Help = writtenBonuses(dice)
	return preview
}

// maximizedPart é a parcela que não rola: "18 de cura", e a conta de onde ele saiu.
func maximizedPart(part book.SpellRoll) spellRollPart {
	dice, err := engine.ParseDiceSum(part.Dice)
	if err != nil {
		return spellRollPart{Written: writtenSpellPart(part), Note: part.Note}
	}
	_, highest := dice.Range()
	note := "o máximo de " + part.Dice
	if part.Note != "" {
		note += " · " + part.Note
	}
	return spellRollPart{Written: writtenSpellPart(book.SpellRoll{Dice: strconv.Itoa(highest), Kind: part.Kind}), Note: note}
}

// writtenBonuses é o que os poderes somam ao dado, nas palavras da faixa da mesa: "+4 · Arcano de Batalha".
func writtenBonuses(dice sheet.CastDice) string {
	var said []string
	for _, bonus := range dice.Bonuses {
		amount := book.WithSign(bonus.Amount)
		if bonus.Kind != "" {
			amount += " de " + bonus.Kind
		}
		said = append(said, amount+" · "+bonus.Name)
	}
	if dice.VitalShare {
		said = append(said, "outra criatura em alcance curto recupera metade da cura · Comunhão Vital")
	}
	if len(said) == 0 {
		return ""
	}
	return "E mais " + strings.Join(said, "; ")
}
