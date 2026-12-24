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
// A trava (`session.Access`), o estado refeito (`journal.Recorder.Load`), a sessão (`SessionSnapshots`) e a ficha pela
// porta dela, toda consulta do sqlc que é um `SELECT` —
// e não pelo nome dela, mas pelo SQL que o sqlc gerou, para a consulta nova não escapar por se chamar diferente —
// e o SQL cru que lê (`QueryContext`, `QueryRowContext`).
// O guarda segue as chamadas dentro do mesmo pacote: o ajudante que confere o dono lá dentro é a mesma leitura.
//
// # O que ele NÃO varre
//
// O que mora em outro pacote: o `Record` do registro conta a posição da linha do tempo e o `NextID` lê o maior id,
// e os dois são parte da gravação. A ficha, a sessão e o tabuleiro entram pelos guardas irmãos logo abaixo.
func TestNoCampaignOrAccountCommandReadsInsideItsTransaction(t *testing.T) {
	transactions := readsInsideTransactions(t, func(*ast.FuncDecl) bool { return true }, nil,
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
	transactions := readsInsideTransactions(t, isMethodOfCommands, nil, "./app/character")
	if transactions < 1 {
		t.Fatalf("achei %d transações nos comandos da ficha: o `decideOnSheet` abre uma, e o critério deixou de "+
			"casar", transactions)
	}
}

// gesturesThatStillReadInside são os gestos da sessão que ainda leem com a trava de escrita na mão: a rolagem que vai a
// várias sessões grava cada uma na transação que abriu para todas, e a cobrança da vez devolvida ao gesto da ficha
// procura a mesa e decide de novo lá dentro. A lista só encolhe: quem migra sai dela.
var gesturesThatStillReadInside = map[string]bool{
	"RecordRollAcross": true,
	"ChargeForTheTurn": true,
}

// O MESMO, para a sessão ao vivo e os gestos do grupo (`app/rest`, `app/initiative`): eles decidem no `DecideWith`,
// sobre a sessão refeita e as fichas abertas, e a transação só grava.
func TestNoSessionGestureReadsInsideItsTransaction(t *testing.T) {
	transactions := readsInsideTransactions(t, isNotOfTheBoot, gesturesThatStillReadInside,
		"./app/session", "./app/rest", "./app/initiative")
	if transactions < 3 {
		t.Fatalf("achei %d transações na sessão: o `DecideWith` abre uma pelo `lockedGesture`, e o critério deixou de "+
			"casar", transactions)
	}
}

// O MESMO, para o tabuleiro: o gesto decide sobre a aba refeita (`boards.Store.decide`), e a transação só grava.
//
// Quase todo gesto dele DEVOLVE a gravação em vez de abrir a transação, e é por ela que ele entra na conta
// (`returnedWrite`).
func TestNoBoardGestureReadsInsideItsTransaction(t *testing.T) {
	transactions := readsInsideTransactions(t, isNotOfTheBoot, nil, "./app/boards")
	if transactions < 4 {
		t.Fatalf("achei %d gravações no tabuleiro: o abrir faz a dele na transação, e o encerrar, o copiar e o "+
			"`beside` a devolvem; o critério deixou de casar", transactions)
	}
}

// isNotOfTheBoot deixa de fora o passo de subida (`session.Boot`, `boards.Boot`): ele corre antes de o servidor
// atender, quando não há outro escritor para a trava fazer esperar, e compara as duas verdades na mesma leitura.
func isNotOfTheBoot(fn *ast.FuncDecl) bool {
	if fn.Recv == nil {
		return true
	}
	receiver, ok := fn.Recv.List[0].Type.(*ast.Ident)
	return !ok || receiver.Name != "Boot"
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
// `measured` escolhe, e devolve quantas transações mediu. As funções em `known` são a dívida declarada: ler lá dentro
// não as reprova, e deixar de ler sim, para a lista encolher.
func readsInsideTransactions(
	t *testing.T, measured func(*ast.FuncDecl) bool, known map[string]bool, patterns ...string,
) int {
	t.Helper()
	stillReading := map[string]bool{}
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
						if known[fn.Name.Name] {
							stillReading[fn.Name.Name] = true
							continue
						}
						t.Errorf("%s:%d %s lê dentro da transação: %s.\nA transação só grava; confira, valide e "+
							"decida antes de abri-la, e passe para dentro o que foi decidido (ADR 0014).",
							filepath.Base(where.Filename), where.Line, fn.Name.Name, found)
					}
					return true
				})
			}
		}
	}
	for name := range known {
		if !stillReading[name] {
			t.Errorf("%s não lê mais dentro da transação: tire-a da lista, que só encolhe", name)
		}
	}
	return transactions
}

// transactionBody é o corpo passado a um `journal.GestureTx.Do`, ou ao `lockedGesture` da sessão, que o corre dentro do
// `Do` dele, quando `n` é uma dessas chamadas; ou o da gravação devolvida (`returnedWrite`).
func transactionBody(info *types.Info, n ast.Node) (*ast.BlockStmt, bool) {
	if ret, ok := n.(*ast.ReturnStmt); ok {
		return returnedWrite(info, ret)
	}
	call, ok := n.(*ast.CallExpr)
	if !ok || len(call.Args) != 3 {
		return nil, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	opens := sel.Sel.Name == "Do" && isMethodOf(info.Uses[sel.Sel], "t20engine/infra/journal", "GestureTx") ||
		sel.Sel.Name == "lockedGesture" && isMethodOf(info.Uses[sel.Sel], "t20engine/app/session", "Store")
	if !opens {
		return nil, false
	}
	work, ok := call.Args[2].(*ast.FuncLit)
	if !ok {
		return nil, false
	}
	return work.Body, true
}

// returnedWrite é o corpo da função `func(context.Context) error` que o `return` devolve: é a gravação já decidida, que
// outro caso de uso faz no commit dele (`session.Beside`, `campaign.Commands.ArchivePlace`). Sem ela, o gesto que
// devolve a gravação em vez de abrir a transação leria lá dentro sem ninguém acusar.
func returnedWrite(info *types.Info, ret *ast.ReturnStmt) (*ast.BlockStmt, bool) {
	for _, result := range ret.Results {
		if work, ok := result.(*ast.FuncLit); ok &&
			types.TypeString(info.TypeOf(work), nil) == "func(ctx context.Context) error" {
			return work.Body, true
		}
	}
	return nil, false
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
		case isMethodOf(callee, "t20engine/app/session", "SessionSnapshots") && callee.Name() != "Record":
			found = append(found, chain+" (a sessão)")
		case isMethodOf(callee, "t20engine/app/boards", "BoardSnapshots") &&
			slices.Contains([]string{"Read", "OpenIDs", "Load"}, callee.Name()):
			found = append(found, chain+" (o tabuleiro)")
		case isMethodOf(callee, "t20engine/domain/live", "SheetPort"):
			found = append(found, chain+" (a ficha, pela porta)")
		case isMethodOf(callee, "t20engine/domain/live", "GestureSheets") && callee.Name() != "Record":
			found = append(found, chain+" (a decisão sobre a ficha)")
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
