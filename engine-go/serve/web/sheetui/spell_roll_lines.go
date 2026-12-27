package sheetui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// AS LINHAS DO DADO DA MAGIA NA FOLHA (ver GLOSSARY, **dado da magia**): uma por parcela, com o campo do total
// rolado na mão, e elas ACOMPANHAM os aprimoramentos ligados na tela, como a prévia do custo. A regra é a do
// `SpellOnTheSheet.CastRoll`, que o servidor usa para conferir a mão: o que muda troca as parcelas (o de índice
// maior ligado vence), e o que aumenta soma à parcela do mesmo tipo; o aumento sem tipo ganha a linha dele, na
// posição seguinte às parcelas. A tela só mostra — quem decide é o servidor.

// spellRollLine é uma linha: Static é o texto antes de o Datastar chegar, Text a expressão que o recalcula, Show
// a expressão que a mostra (vazia: sempre), e BornHidden diz que ela nasce escondida. ByText é a linha do
// aprimoramento que tira o dado da conjuração: o que se rola pelo texto, ou em cada carga depois.
type spellRollLine struct {
	Static     string
	Text       string
	Show       string
	BornHidden bool
	ByText     bool
	Note       string
	// Extra marca a parcela que o catalisador acrescenta, para ela não se ler como um dano da magia.
	Extra  bool
	Signal string
	Label  string
}

// spellRollLinesOf monta as linhas de todos os modos da magia: o dado dela, e o de cada aprimoramento que o muda, com o
// que os catalisadores da mochila fazem neles.
func spellRollLinesOf(spell book.Spell, catalysts []catalystChoice) []spellRollLine {
	if len(spell.Rolls) == 0 {
		return nil
	}
	var changers, chargers []int
	for i, a := range spell.Augments {
		if a.ChangesTheRoll {
			changers = append(changers, i)
		}
		if a.Charges > 0 && a.Actions != nil {
			chargers = append(chargers, i)
		}
	}
	lines := rollModeLines(spell, catalysts, spell.Rolls, bothShown(noneOn(chargers), noneOn(changers)), false)
	// OS DARDOS DA LANÇA ÍGNEA valem em vez do efeito normal (p196): o servidor não rola nada ao conjurar.
	for _, i := range chargers {
		a := spell.Augments[i]
		lines = append(lines, spellRollLine{
			Static: fmt.Sprintf("Conjurar cria %d × %s. O dado se rola depois, em cada um, na aba Ações.", a.Charges, a.Actions.Options[0].Name),
			Show:   augmentSignal(i) + " > 0", BornHidden: true, ByText: true,
		})
	}
	for k, i := range changers {
		active := bothShown(noneOn(chargers), augmentSignal(i)+" > 0")
		if higher := noneOn(changers[k+1:]); higher != "" {
			active += " && " + higher
		}
		a := spell.Augments[i]
		if len(a.Rolls) == 0 {
			lines = append(lines, spellRollLine{
				Static: fmt.Sprintf("o aprimoramento %d muda o dado para um que não sai na conjuração: role pelo texto dele", i),
				Show:   active, BornHidden: true, ByText: true,
			})
			continue
		}
		lines = append(lines, rollModeLines(spell, catalysts, a.Rolls, active, true)...)
	}
	return lines
}

// rollModeLines são as linhas de um modo: as parcelas com os aumentos somados, a do aumento sem tipo, e a que o
// catalisador acrescenta.
func rollModeLines(spell book.Spell, catalysts []catalystChoice, parts []book.SpellRoll, show string, bornHidden bool) []spellRollLine {
	lines := []spellRollLine{}
	for j, part := range parts {
		dice, err := engine.ParseDiceSum(part.Dice)
		if err != nil {
			continue
		}
		count, bonus := strconv.Itoa(dice.Count), strconv.Itoa(dice.Bonus)
		for i, a := range spell.Augments {
			for _, add := range a.Adds {
				more, err := engine.ParseDiceSum(add.Dice)
				if err != nil || add.Kind == "" || add.Kind != part.Kind {
					continue
				}
				count += fmt.Sprintf(" + %d * %s", more.Count, augmentSignal(i))
				bonus += fmt.Sprintf(" + %d * %s", more.Bonus, augmentSignal(i))
			}
		}
		count, faces, bonus := withTheCatalysts(catalysts, part.Kind, dice, count, bonus)
		lines = append(lines, rollLine(spell, part, faces, count, bonus, show, bornHidden, j+1))
	}
	var untyped []int
	for i, a := range spell.Augments {
		for _, add := range a.Adds {
			more, err := engine.ParseDiceSum(add.Dice)
			if err != nil || add.Kind != "" {
				continue
			}
			untyped = append(untyped, i)
			on := bothShown(show, augmentSignal(i)+" > 0")
			count := fmt.Sprintf("%d * %s", more.Count, augmentSignal(i))
			bonus := fmt.Sprintf("%d * %s", more.Bonus, augmentSignal(i))
			lines = append(lines, rollLine(spell, add, strconv.Itoa(more.Faces), count, bonus, on, true, len(parts)+1))
		}
	}
	return append(lines, catalystLines(spell, catalysts, parts, untyped, show)...)
}

// catalystLines é a parcela que o catalisador acrescenta, a última da conjuração. O número dela muda com o aumento sem
// tipo, que é uma parcela a mais na frente quando ligado: por isso a magia que o tem escreve a linha nas duas posições,
// e uma aparece de cada vez.
func catalystLines(spell book.Spell, catalysts []catalystChoice, parts []book.SpellRoll, untyped []int, show string) []spellRollLine {
	if !slices.ContainsFunc(parts, book.IsDamageRoll) {
		return nil
	}
	lines := []spellRollLine{}
	for _, c := range spendable(catalysts) {
		if c.Effect.Adds == nil {
			continue
		}
		dice, err := engine.ParseDiceSum(c.Effect.Adds.Dice)
		if err != nil {
			continue
		}
		at := func(shown string, position int) {
			line := rollLine(spell, *c.Effect.Adds, strconv.Itoa(dice.Faces), strconv.Itoa(dice.Count), strconv.Itoa(dice.Bonus), shown, true, position)
			line.Extra = true
			lines = append(lines, line)
		}
		on := bothShown(show, c.picked())
		off := noneOn(untyped)
		at(bothShown(on, off), len(parts)+1)
		if off != "" {
			at(on+" && !"+off, len(parts)+2)
		}
	}
	return lines
}

// bothShown junta duas condições de mostrar; a vazia é "sempre".
func bothShown(first, second string) string {
	if first == "" {
		return second
	}
	if second == "" {
		return first
	}
	return first + " && " + second
}

func rollLine(spell book.Spell, part book.SpellRoll, faces, count, bonus, show string, bornHidden bool, position int) spellRollLine {
	kind := ""
	if part.Kind != "" {
		kind = " de " + part.Kind
	}
	written := part.Dice + kind
	return spellRollLine{
		Static: written,
		Text: fmt.Sprintf("(%s) + 'd' + %s + ((%s) > 0 ? '+' + (%s) : '') + '%s'",
			count, faces, bonus, bonus, strings.ReplaceAll(kind, "'", "\\'")),
		Show: show, BornHidden: bornHidden, Note: part.Note,
		Signal: "spell_hand_" + strconv.Itoa(position),
		Label:  fmt.Sprintf("O total da parcela %d que você rolou na mesa para %s", position, spell.Name),
	}
}

// noneOn é "nenhum destes aprimoramentos está ligado", ou vazio sem nenhum.
func noneOn(indexes []int) string {
	if len(indexes) == 0 {
		return ""
	}
	on := make([]string, 0, len(indexes))
	for _, i := range indexes {
		on = append(on, augmentSignal(i)+" > 0")
	}
	return "!(" + strings.Join(on, " || ") + ")"
}
