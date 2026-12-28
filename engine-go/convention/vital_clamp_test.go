package convention

import (
	"go/ast"
	"strings"
	"testing"
)

// UMA GRAFIA SÓ PARA "PRENDA ESTE VITAL NA FAIXA DELE" — o PM entre zero e o
// teto, o PV entre o limiar da morte e o teto.
//
// # O que ele procura, e por que a FORMA basta
//
// O aninhamento `min(max(…))` ou `max(min(…))`. Quem for escrever este clamp de
// novo vai escrevê-lo assim — é a forma mais curta em Go, e foi a forma das três
// grafias à mão que já existiram. Não é uma prova de equivalência semântica: é a
// forma que a próxima cópia terá, que é o que um guarda de varredura precisa.
//
// # O que fica de FORA, e a semelhança é só de forma
//
//   - o `live.ClampVital` prende a entrada do RASTREADOR, cujo máximo é opcional
//     porque um NPC pode não ter nenhum — e ele não usa o aninhamento;
//   - o `BalanceAfterMoneyGesture` do dinheiro NÃO prende, RECUSA, com a frase
//     que diz quanto a pessoa tem. Um clamp ali gastaria até o fundo em silêncio;
//   - o `domain/engine` inteiro, e essa isenção é ESTRUTURAL e não concessão.
//     Ele computa teto de BÔNUS DO LIVRO — a Insolência do Bucaneiro é "+Carisma
//     na Defesa, até o nível de Bucaneiro" (p47), `max(0, min(car, nível))` —, e
//     não poço de ficha. E ele NÃO PODE chamar o `sheet.WithinPool`: a direção
//     de import é `sheet → engine`, então exigir isso dali seria exigir um ciclo.
func TestNoSecondSpellingOfTheVitalClamp(t *testing.T) {
	t.Parallel()
	const ownerFile = "domain/sheet/pools.go"
	onOwner := 0
	for _, source := range goSources(t) {
		if strings.HasPrefix(source.path, "domain/engine/") {
			continue
		}
		ast.Inspect(source.file, func(n ast.Node) bool {
			if !isNestedMinMax(n) {
				return true
			}
			if source.path == ownerFile {
				onOwner++
				return true
			}
			t.Errorf("%s escreve um `min(max(…))` — é a segunda grafia de "+
				"\"prenda este vital na faixa dele\".\n"+
				"Use o `sheet.WithinPool` (PM) ou o `sheet.WithinHitPoints` (PV).", source.at(n))
			return true
		})
	}
	// O CONTROLE: o dono da regra tem de estar escrito na forma que o guarda procura.
	if onOwner != 2 {
		t.Fatalf("o `%s` tem %d aninhamentos e devia ter exatamente 2 (o `WithinPool` e o `WithinHitPoints`) — "+
			"ou ele mudou de forma, e aí este guarda procura o que não existe mais", ownerFile, onOwner)
	}
}

// isNestedMinMax reconhece `min(max(…), …)` e `max(min(…), …)` — o clamp de duas
// pontas escrito em uma linha.
func isNestedMinMax(n ast.Node) bool {
	outside, ok := n.(*ast.CallExpr)
	if !ok {
		return false
	}
	outsideName, ok := outside.Fun.(*ast.Ident)
	if !ok || (outsideName.Name != "min" && outsideName.Name != "max") {
		return false
	}
	theOther := "max"
	if outsideName.Name == "max" {
		theOther = "min"
	}
	for _, arg := range outside.Args {
		inside, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}
		if insideName, ok := inside.Fun.(*ast.Ident); ok && insideName.Name == theOther {
			return true
		}
	}
	return false
}
