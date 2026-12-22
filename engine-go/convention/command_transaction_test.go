package convention

import (
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

// A TRANSAÇÃO SÓ GRAVA: o comando confere quem pede, valida e decide ANTES de abri-la (ADR 0014).
//
// A transação imediata pega a trava de escrita do SQLite no `BEGIN`, e todo outro escritor espera por ela. O que se
// lê lá dentro — o dono, a campanha refeita, o convite — segura a trava pelo tempo da leitura, e a decisão do dono
// foi que ela só envolva a mutação: o fato, a projeção e o id novo.
//
// # O que conta como ler
//
// A trava (`session.Access`), o estado refeito (`journal.Recorder.Load`), toda consulta do sqlc que é um `SELECT` —
// e não pelo nome dela, mas pelo SQL que o sqlc gerou, para a consulta nova não escapar por se chamar diferente —
// e o SQL cru que lê (`QueryContext`, `QueryRowContext`).
// O guarda segue as chamadas dentro do mesmo pacote: o ajudante que confere o dono lá dentro é a mesma leitura.
//
// # O que ele NÃO varre
//
// O que mora em outro pacote: o `Record` do registro conta a posição da linha do tempo e o `NextID` lê o maior id,
// e os dois são parte da gravação. A ficha entra pelo guarda irmão logo abaixo, comando a comando; a mesa e o
// tabuleiro adotam a regra nas fatias deles, e entram aqui quando entrarem.
func TestNoCampaignOrAccountCommandReadsInsideItsTransaction(t *testing.T) {
	transactions := readsInsideTransactions(t, func(*ast.FuncDecl) bool { return true },
		"./app/campaign", "./app/accounts")
	// O DENOMINADOR: os dois pacotes abrem transação em dezenas de comandos, e um carregamento que não achasse
	// nenhum passaria sobre nada.
	if transactions < 20 {
		t.Fatalf("achei só %d transações em app/campaign e app/accounts: o critério do `GestureTx.Do` deixou de "+
			"casar", transactions)
	}
}

// O MESMO, para os comandos da ficha que já são o caso de uso inteiro (ADR 0017): os métodos de
// `character.Commands` e os ajudantes deles. Os gestos que ainda abrem a transação na rota moram no `Plays`, e
// entram aqui quando migram, porque migrar é passar a morar no `Commands`.
func TestNoSheetCommandReadsInsideItsTransaction(t *testing.T) {
	transactions := readsInsideTransactions(t, isMethodOfCommands, "./app/character")
	if transactions < 1 {
		t.Fatalf("achei %d transações nos comandos da ficha: o `decideOnSheet` abre uma, e o critério deixou de "+
			"casar", transactions)
	}
}

// isMethodOfCommands diz se a função é método do tipo `Commands`.
func isMethodOfCommands(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) != 1 {
		return false
	}
	receiver, ok := fn.Recv.List[0].Type.(*ast.Ident)
	return ok && receiver.Name == "Commands"
}

// readsInsideTransactions reprova cada leitura dentro de uma transação aberta nas funções de `patterns` que
// `measured` escolhe, e devolve quantas transações mediu.
func readsInsideTransactions(t *testing.T, measured func(*ast.FuncDecl) bool, patterns ...string) int {
	t.Helper()
	reads := selectQueries(t)
	// Da FONTE, e não dos dados de exportação: o `x/tools` deste módulo não lê os do Go da máquina.
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Dir: ".."}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		t.Fatalf("carregar os pacotes: %v", err)
	}
	transactions := 0
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			t.Fatalf("o pacote %s não compila: %v", pkg.PkgPath, pkg.Errors)
		}
		bodies := map[*types.Func]*ast.FuncDecl{}
		for _, file := range pkg.Syntax {
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
					if obj, ok := pkg.TypesInfo.Defs[fn.Name].(*types.Func); ok {
						bodies[obj] = fn
					}
				}
			}
		}
		for _, file := range pkg.Syntax {
			if strings.HasSuffix(pkg.Fset.Position(file.Pos()).Filename, "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || !measured(fn) {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					work, opens := transactionBody(pkg.TypesInfo, n)
					if !opens {
						return true
					}
					transactions++
					where := pkg.Fset.Position(n.Pos())
					for _, found := range readsWithin(pkg, bodies, work, reads, map[*types.Func]bool{}, nil) {
						t.Errorf("%s:%d %s lê dentro da transação: %s.\nA transação só grava; confira, valide e "+
							"decida antes de abri-la, e passe para dentro o que foi decidido (ADR 0014).",
							filepath.Base(where.Filename), where.Line, fn.Name.Name, found)
					}
					return true
				})
			}
		}
	}
	return transactions
}

// transactionBody é o corpo passado a um `journal.GestureTx.Do`, quando `n` é essa chamada.
func transactionBody(info *types.Info, n ast.Node) (*ast.BlockStmt, bool) {
	call, ok := n.(*ast.CallExpr)
	if !ok || len(call.Args) != 3 {
		return nil, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Do" || !isMethodOf(info.Uses[sel.Sel], "t20engine/infra/journal", "GestureTx") {
		return nil, false
	}
	work, ok := call.Args[2].(*ast.FuncLit)
	if !ok {
		return nil, false
	}
	return work.Body, true
}

// readsWithin são as leituras que o corpo faz, direto ou pelos ajudantes do mesmo pacote, cada uma com o caminho
// de chamadas até ela.
func readsWithin(
	pkg *packages.Package, bodies map[*types.Func]*ast.FuncDecl, body ast.Node, selects map[string]bool,
	visited map[*types.Func]bool, path []string,
) []string {
	var found []string
	ast.Inspect(body, func(n ast.Node) bool {
		if inner, nested := transactionBody(pkg.TypesInfo, n); nested && inner != body {
			// A transação de dentro é medida por conta própria.
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		var ident *ast.Ident
		switch f := call.Fun.(type) {
		case *ast.SelectorExpr:
			ident = f.Sel
		case *ast.Ident:
			ident = f
		default:
			return true
		}
		callee, ok := pkg.TypesInfo.Uses[ident].(*types.Func)
		if !ok {
			return true
		}
		chain := strings.Join(append(slices.Clone(path), callee.Name()), " → ")
		switch {
		case isMethodOf(callee, "t20engine/app/session", "Access"):
			found = append(found, chain+" (a trava)")
		case isMethodOf(callee, "t20engine/infra/journal", "Recorder") && callee.Name() == "Load":
			found = append(found, chain+" (o estado refeito)")
		case isMethodOf(callee, "t20engine/infra/db/sqlcgen", "Queries") && selects[callee.Name()]:
			found = append(found, chain+" (um SELECT)")
		case rawRead(callee):
			found = append(found, chain+" (SQL cru que lê)")
		case callee.Pkg() == pkg.Types && !visited[callee]:
			visited[callee] = true
			if decl, has := bodies[callee.Origin()]; has {
				found = append(found, readsWithin(pkg, bodies, decl.Body, selects, visited,
					append(slices.Clone(path), callee.Name()))...)
			}
		}
		return true
	})
	return found
}

// rawRead é a leitura em SQL cru, pela conexão ou pelo `DBTX` do sqlc: a consulta escrita no código não passa pelo
// `query.sql`, e o critério do SELECT não a veria.
func rawRead(fn *types.Func) bool {
	if fn.Name() != "QueryContext" && fn.Name() != "QueryRowContext" || fn.Pkg() == nil {
		return false
	}
	return fn.Pkg().Path() == "database/sql" || fn.Pkg().Path() == "t20engine/infra/db/sqlcgen"
}

// isMethodOf diz se `obj` é um método do tipo `typeName` do pacote `pkgPath`.
func isMethodOf(obj types.Object, pkgPath, typeName string) bool {
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	recv := fn.Signature().Recv()
	if recv == nil {
		return false
	}
	t := recv.Type()
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == pkgPath && named.Obj().Name() == typeName
}

// selectQueries são as consultas do sqlc cujo SQL é um `SELECT`, lidas do código que o sqlc gerou.
func selectQueries(t *testing.T) map[string]bool {
	t.Helper()
	generated, err := os.ReadFile("../infra/db/sqlcgen/query.sql.go")
	if err != nil {
		t.Fatalf("ler as consultas do sqlc: %v", err)
	}
	query := regexp.MustCompile("(?m)^const \\w+ = `-- name: (\\w+) :\\w+\\n\\s*(\\w+)")
	selects := map[string]bool{}
	all := query.FindAllStringSubmatch(string(generated), -1)
	for _, m := range all {
		if strings.EqualFold(m[2], "SELECT") {
			selects[m[1]] = true
		}
	}
	if len(selects) < 50 || len(selects) == len(all) {
		t.Fatalf("de %d consultas, %d são SELECT: o formato do código do sqlc mudou e o guarda deixou de separar "+
			"leitura de escrita", len(all), len(selects))
	}
	return selects
}
