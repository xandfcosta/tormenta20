package convention

import (
	"slices"
	"strings"
)

func hasTokenPrefix(tokens []string, prefix string) bool {
	return slices.ContainsFunc(tokens, func(token string) bool { return strings.HasPrefix(token, prefix) })
}

// withoutComments corta o que vier depois de `//` em cada linha. Grosseiro de
// propósito: `//` dentro de string literal viraria corte indevido, mas em
// template isso é raro e o custo do erro é um falso NEGATIVO — o guarda deixa
// passar —, não um falso positivo que faz alguém desligá-lo.
func withoutComments(text string) []string {
	rows := strings.Split(text, "\n")
	for i, row := range rows {
		rows[i], _, _ = strings.Cut(row, "//")
	}
	return rows
}

// attributeValue é o valor de um atributo a partir da posição logo depois do `=`: o texto entre aspas, ou a expressão
// entre chaves com as chaves de dentro dela.
//
//	attributeValue(`{ f("a{}") } class="b"`, 0) // `{ f("a{}") }`
func attributeValue(text string, start int) string {
	if strings.HasPrefix(text[start:], `"`) {
		quoted, _, _ := strings.Cut(text[start+1:], `"`)
		return quoted
	}
	expression, _ := balancedObject(text, start)
	return expression
}
