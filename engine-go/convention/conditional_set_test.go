package convention

import (
	"go/ast"
	"go/types"
	"testing"

	"golang.org/x/tools/go/packages"
)

// NINGUÉM INVENTA UM CONJUNTO DE CONDICIONAIS VAZIO.
//
// Os condicionais são o OPT-IN do jogador: a Fúria em pé, o item esotérico vestido que ele declara estar usando. Quem
// computa a ficha recebe esse conjunto por parâmetro, e passar `map[string]bool{}` ou `nil` no lugar dele não quebra
// nada: computa um personagem PLAUSÍVEL, que não é o que está na tela. Com esse defeito, na mesma ficha, o crachá do
// topo dizia Defesa 12 e a aba Combate, 17.
//
// Quem recebe condicionais é todo método do `Ruleset` com um parâmetro `map[string]bool`, e a lista sai do TIPO deles: o
// método novo entra sem ninguém lembrar.
//
// O `domain/engine` fica de fora: "a ficha base, sem condicional nenhum" é um resultado legítimo de quem é DONO da conta.
// Fora dali, quem computa está desenhando a ficha de ALGUÉM, e essa pessoa tem condicionais.
func TestNoCallerInventsAnEmptyConditionalSet(t *testing.T) {
	t.Parallel()
	const engine = "t20engine/domain/engine"
	conditionals := types.NewMap(types.Typ[types.String], types.Typ[types.Bool])
	callsSeen := 0
	judge := func(pkg *packages.Package, call *ast.CallExpr) {
		called := calledFunc(pkg.TypesInfo, call)
		if called == nil || !isMethodOf(called, engine, "Ruleset") {
			return
		}
		parameters := called.Signature().Params()
		for i := range min(parameters.Len(), len(call.Args)) {
			if !types.Identical(parameters.At(i).Type(), conditionals) {
				continue
			}
			callsSeen++
			if isEmptySet(pkg.TypesInfo, call.Args[i]) {
				t.Errorf("%s passa um conjunto de condicionais VAZIO para %s.\n"+
					"Os condicionais são o opt-in do jogador, e o agregado os carrega em `dto.Conditionals`: passe "+
					"`sheet.ToStringSet(dto.Conditionals)`. Inventar o vazio computa um personagem plausível que não é o "+
					"que está na tela, e não deixa erro nenhum para trás.", positionIn(pkg, call), called.Name())
			}
		}
	}
	for _, folder := range []string{"app", "domain", "serve"} {
		for _, pkg := range typedPackagesUnder(t, folder) {
			if pkg.PkgPath == engine {
				continue
			}
			for _, file := range pkg.Syntax {
				ast.Inspect(file, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok {
						judge(pkg, call)
					}
					return true
				})
			}
		}
	}
	// O DENOMINADOR: uma varredura que não acha chamada nenhuma daria verde sobre nada.
	if callsSeen < 5 {
		t.Fatalf("o guarda viu só %d chamadas que recebem condicionais fora do %s: o tipo do parâmetro mudou?", callsSeen, engine)
	}
}

// isEmptySet reconhece o `map[string]bool{}` e o `nil` escritos no argumento.
func isEmptySet(info *types.Info, argument ast.Expr) bool {
	if literal, ok := argument.(*ast.CompositeLit); ok {
		return len(literal.Elts) == 0
	}
	return info.Types[argument].IsNil()
}
