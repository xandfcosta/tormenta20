package sheetui

import (
	"strings"

	"t20engine/domain/sheet"
)

// wordedLines são os efeitos em texto do efeito em vigor, uma frase cada, com a versão escolhida na frente: "Proteção mental: imune a…".
func wordedLines(e sheet.EffectDTO) []string {
	var lines []string
	choice, chosen := sheet.ChosenBuff(e)
	for _, worded := range sheet.EffectWordedEffects(e) {
		if chosen {
			lines = append(lines, choice.Name+": "+strings.ToLower(worded.Text[:1])+worded.Text[1:])
			continue
		}
		lines = append(lines, worded.Text)
	}
	return lines
}

// effectInOneLine é o que o efeito faz, os números e depois o texto: "Defesa +10 · Imune a encantamento". Os números que
// esperam a mesma situação se juntam, e ela sai uma vez: "Ataque +4 e Dano +4 contra o inimigo de maior ND".
func effectInOneLine(e sheet.EffectDTO) string {
	var parts, numbers []string
	summed := sheet.SummedModifiers(e)
	for i, row := range modifierRowsOf(summed) {
		numbers = append(numbers, row.Label+" "+row.Value)
		situation := situationOf(summed[i])
		if situation != "" && i+1 < len(summed) && situationOf(summed[i+1]) == situation {
			continue // o próximo espera a mesma situação, e fecha a frase com ela
		}
		parts = append(parts, strings.TrimSuffix(strings.Join(numbers, " e ")+" "+situation, " "))
		numbers = nil
	}
	return strings.Join(append(parts, wordedLines(e)...), " · ")
}

// situationOf é quando o modificador vale, nas palavras do livro, e vazio no que vale sempre.
func situationOf(m sheet.StoredModifier) string {
	if m.Condition == nil {
		return ""
	}
	return m.Condition.Label
}
