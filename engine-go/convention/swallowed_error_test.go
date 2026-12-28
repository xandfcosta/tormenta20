package convention

import (
	"go/ast"
	"go/types"
	"testing"
)

// O CASO DE USO NÃO ENGOLE ERRO.
//
// O `app/` é onde um gesto decide o que acontece, e ali um erro descartado é o gesto acontecendo pela metade sem ninguém
// saber: um `_ =` escondeu um `SQLITE_BUSY`, o efeito continuou ligado na ficha e a tela disse que ele tinha acabado. A
// escrita que falha RECUSA o clique (decisão do dono).
//
// São três formas, e a segunda não aparece num `grep`: o `_ = f()`, o `f()` sozinho na linha, e o `valor, _ := f()`.
// Quem diz se a chamada devolve erro é o TIPO, inclusive a consulta do sqlc, que mora fora do `app/`.
//
// # O terreno é o `app/`, e só ele
//
// No `serve/` o `_ = sse.PatchElements(…)` é outra conversa: ali o erro é o cliente ter ido embora no meio da resposta,
// e não há gesto a desfazer nem a quem contar.
func TestNoUseCaseSwallowsAnError(t *testing.T) {
	t.Parallel()
	// O que não tem como falhar com o que o `app/` lhe entrega.
	cannotFail := map[string]string{
		"encoding/json.Marshal": "de struct e mapa do próprio app, sem canal, função nem ciclo",
	}
	judged := 0
	for _, pkg := range typedPackagesUnder(t, "app") {
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(n ast.Node) bool {
				call, discards := discardedError(pkg.TypesInfo, n)
				if call == nil {
					return true
				}
				judged++
				called := calledFunc(pkg.TypesInfo, call)
				if !discards || called != nil && cannotFail[called.FullName()] != "" {
					return true
				}
				t.Errorf("%s chama `%s`, que devolve erro, e o joga fora.\n"+
					"No `app/` um erro descartado é o gesto acontecendo pela metade: trate-o, ou deixe-o SUBIR para quem "+
					"clicou.", positionIn(pkg, call), types.ExprString(call.Fun))
				return true
			})
		}
	}
	if judged < 300 {
		t.Fatalf("o guarda julgou só %d chamadas que devolvem erro em app/: ele está medindo o terreno errado", judged)
	}
}

// discardedError é a chamada que devolve erro numa instrução solta ou numa atribuição, e se o erro dela se perde ali.
func discardedError(info *types.Info, n ast.Node) (call *ast.CallExpr, discards bool) {
	switch statement := n.(type) {
	case *ast.ExprStmt:
		if loose, ok := statement.X.(*ast.CallExpr); ok && len(errorResults(info, loose)) > 0 {
			return loose, true
		}
	case *ast.AssignStmt:
		if len(statement.Rhs) != 1 {
			return nil, false
		}
		assigned, ok := statement.Rhs[0].(*ast.CallExpr)
		if !ok {
			return nil, false
		}
		for _, position := range errorResults(info, assigned) {
			call = assigned
			target, named := statement.Lhs[position].(*ast.Ident)
			discards = discards || named && target.Name == "_"
		}
	}
	return call, discards
}

// errorResults são as posições dos resultados do tipo `error` da chamada.
func errorResults(info *types.Info, call *ast.CallExpr) []int {
	errorType := types.Universe.Lookup("error").Type()
	results, ok := info.TypeOf(call).(*types.Tuple)
	if !ok {
		if result := info.TypeOf(call); result != nil && types.Identical(result, errorType) {
			return []int{0}
		}
		return nil
	}
	var positions []int
	for i := range results.Len() {
		if types.Identical(results.At(i).Type(), errorType) {
			positions = append(positions, i)
		}
	}
	return positions
}
