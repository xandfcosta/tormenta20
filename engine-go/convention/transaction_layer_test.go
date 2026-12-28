package convention

import (
	"go/ast"
	"testing"
)

// A APRESENTAÇÃO NÃO ABRE TRANSAÇÃO.
//
// Uma transação é o contorno de um gesto: ou as campanhas mudam de dono e a conta some juntas, ou nada acontece. Quem
// desenha esse contorno está decidindo o que o gesto É, e isso é caso de uso. Na borda, o segundo transporte teria de
// chamar a própria rota por dentro ou copiar a regra.
//
// ABRIR é o `BeginTx` do `database/sql` e é também o `journal.GestureTx.Do`: a cena que compõe três casos de uso dentro
// de um `Do` está desenhando o contorno do mesmo jeito. Quem decide é o TIPO de quem é chamado, e não o texto, para a
// transação guardada numa variável não escapar.
func TestNoPresentationLayerOpensATransaction(t *testing.T) {
	t.Parallel()
	calls := 0
	for _, pkg := range typedPackagesUnder(t, "serve") {
		for _, file := range pkg.Syntax {
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				called := calledFunc(pkg.TypesInfo, call)
				if called == nil {
					return true
				}
				if isMethodOf(called, "t20engine/infra/journal", "GestureTx") {
					calls++
				}
				switch called.FullName() {
				case "(t20engine/infra/journal.GestureTx).Do", "(*database/sql.DB).BeginTx", "(*database/sql.DB).Begin",
					"(*database/sql.Conn).BeginTx":
					t.Errorf("%s abre uma transação (`%s`) na camada de APRESENTAÇÃO.\n"+
						"O contorno de um gesto é o caso de uso: mova o corpo para um tipo do `app/`, que a cena recebe "+
						"por PARÂMETRO do `New`, e devolva recusa TIPADA (`app.ErrForbidden`), nunca um número de HTTP.",
						positionIn(pkg, call), called.Name())
				}
				return true
			})
		}
	}
	// O DENOMINADOR: as cenas leem pelo `GestureTx().Queries`, e não ver nenhuma dessas chamadas é não ver tipo nenhum.
	if calls < 10 {
		t.Fatalf("o guarda viu só %d chamadas ao GestureTx em serve/: o tipo mudou de lugar?", calls)
	}
}
