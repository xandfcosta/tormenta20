package convention

import (
	"go/ast"
	"testing"
)

// O GESTO NÃO INVENTA O PRÓPRIO CONTEXTO: ele recebe o da requisição.
//
// Um `context.Background()` no meio de um gesto custa duas coisas, e a segunda
// é a que não se vê:
//
//   - CANCELAMENTO deixa de existir. O cliente fecha a aba e o servidor segue
//     lendo e gravando por ele.
//   - A REDE CONTRA TRANSAÇÃO ANINHADA fica desligada. O `journal.GestureTx.Do` é
//     reentrante quando o contexto CARREGA o gesto aberto, e um contexto
//     recém-inventado não carrega nada — então o `Do` de dentro
//     pede a segunda conexão do pool e trava contra a trava de escrita da
//     primeira, que espera este trabalho retornar: `database is locked (5)
//     (SQLITE_BUSY)` depois do `busy_timeout` inteiro.
//
// O TERRENO é `app/` e `serve/`, e não o repositório: em `cmd/` a raiz do
// contexto é legítima — é onde o processo nasce — e o `infra/` é chamado, nunca
// chamador.
func TestNoGestureInventsItsOwnContext(t *testing.T) {
	t.Parallel()
	for _, source := range productionGo(t, "app", "serve") {
		ast.Inspect(source.file, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && inventsContext(call) {
				t.Errorf("%s inventa um contexto no meio de um gesto.\n"+
					"Receba o da requisição por parâmetro — as cenas já têm `r.Context()`\n"+
					"e os comandos da Mesa, `c.R.Context()`. Sem ele o gesto não cancela,\n"+
					"e o `GestureTx.Do` de dentro abre a SEGUNDA transação em vez de reusar a\n"+
					"aberta: `SQLITE_BUSY` depois do `busy_timeout` inteiro.", source.at(call))
			}
			return true
		})
	}
}

// inventsContext diz se a chamada é um `context.Background()` ou um `context.TODO()`.
func inventsContext(call *ast.CallExpr) bool {
	target, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := target.X.(*ast.Ident)
	return ok && pkg.Name == "context" && (target.Sel.Name == "Background" || target.Sel.Name == "TODO")
}
