package convention

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// GRAVAR FORA DE COMANDO É ERRO, e o que ainda grava é dívida com nome (ADR 0002).
//
// Fora da transação do comando, o caderno e a conexão que o `journal.GestureTx` entrega são os do pool de
// leitura, e o SQLite recusa a gravação. Quem ainda grava fora de comando pede o `QueriesOutsideCommand` ou o
// `ConnOutsideCommand`, que gravam em autocommit como antes — e cada um desses chamadores está na linha de base
// abaixo, que SÓ ENCOLHE.
//
// O guarda não pega a gravação fora de comando; quem pega é o SQLite, na hora. O que ele faz é impedir que a
// saída de emergência vire o caminho normal: um chamador novo do escape reprova com o nome do método, e um
// chamador que virou comando reprova até sair da lista, para a lista não guardar dívida paga.
//
// # Por que a chave é o MÉTODO, e não a linha
//
// A linha muda a cada edição do arquivo e faria a lista reprovar sem dívida nova. O método é a unidade que vira
// comando: quando ele passa a abrir o `Do` e a ler dentro dele, sai da lista inteiro.
//
// # O que ele NÃO varre
//
// Os `_test.go`: montar o cenário não é comando, e a bancada grava pelo pool de escrita.
func TestNoWriteOutsideACommandOutgrowsItsBaseline(t *testing.T) {
	escapes := map[string]bool{"QueriesOutsideCommand": true, "ConnOutsideCommand": true}
	baseline := map[string]bool{
		// O ciclo da sessão: a trava de acesso é lida antes da gravação, e as duas não dividem transação.
		"app/session/lifecycle.go:Lifecycle.SetStatus": true,
		"app/session/lifecycle.go:Lifecycle.Rename":    true,
		"app/session/lifecycle.go:Lifecycle.SaveNotes": true,
		"app/session/lifecycle.go:Lifecycle.Delete":    true,
		// Os lugares da campanha, no store dos tabuleiros.
		"app/boards/place_draft.go:Store.NewPlace":       true,
		"app/boards/places.go:Store.Archive":             true,
		"app/boards/places.go:Store.SavePlaceScene":      true,
		"app/boards/places.go:Store.RemovePlace":         true,
		"app/campaign/lifecycle.go:Lifecycle.Open":       true,
		"app/campaign/lifecycle.go:Lifecycle.Rename":     true,
		"app/campaign/lifecycle.go:Lifecycle.Delete":     true,
		"app/campaign/lifecycle.go:Lifecycle.NewSession": true,
		// A cunhagem do convite, que o `Open` e o `RotateInvite` chamam.
		"app/campaign/lifecycle.go:Lifecycle.mintInvite": true,
		"app/accounts/reset.go:Resets.Mint":              true,
		"app/accounts/gate.go:Gate.RevokeInvite":         true,
		// A rota JSON de criar sessão, que o e2e usa como montagem, grava sem caso de uso.
		"serve/api/campaign_sessions.go:Server.handleCreateSession": true,
		// O gerador da semente grava a magia aprendida direto, sem a regra de quem aprende.
		"serve/api/seeder.go:Seeder.LearnSpell": true,
	}

	set := token.NewFileSet()
	measured := 0
	seen := map[string]bool{}
	for _, dir := range []string{"app", "serve", "domain", "cmd"} {
		root, err := filepath.Abs(filepath.Join("..", dir))
		if err != nil {
			t.Fatalf("achar o `%s/`: %v", dir, err)
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(set, path, nil, 0)
			if err != nil {
				return err
			}
			measured++
			rel, _ := filepath.Rel(filepath.Join(root, ".."), path)
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				site := rel + ":" + methodName(fn)
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					target, ok := call.Fun.(*ast.SelectorExpr)
					if !ok || !escapes[target.Sel.Name] {
						return true
					}
					seen[site] = true
					if !baseline[site] {
						t.Errorf("%s:%d grava fora de comando (`%s`), e `%s` não está na linha de base.\n"+
							"Gravar é COMANDO: abra o `gestureTx.Do` no caso de uso, leia dentro dele o que decide,\n"+
							"e grave pelo `Queries(ctx)`, que dentro do comando é o da transação (ADR 0002).",
							rel, set.Position(call.Pos()).Line, target.Sel.Name, site)
					}
					return true
				})
			}
			return nil
		})
		if err != nil {
			t.Fatalf("caminhar o `%s/`: %v", dir, err)
		}
	}
	// A CATRACA: o método que virou comando sai da lista, ou a próxima dívida com o mesmo nome entraria calada.
	var paid []string
	for site := range baseline {
		if !seen[site] {
			paid = append(paid, site)
		}
	}
	sort.Strings(paid)
	for _, site := range paid {
		t.Errorf("%s não grava mais fora de comando: tire-o da linha de base, que só encolhe", site)
	}
	// O DENOMINADOR: uma lista de reprovados vazia e um diretório não lido se parecem no terminal.
	if measured < 300 {
		t.Fatalf("o guarda leu só %d arquivos em `app/`, `serve/`, `domain/` e `cmd/` — ele está medindo o lugar errado",
			measured)
	}
}

// methodName é `Tipo.Metodo` para o método, e o nome sozinho para a função: dois tipos de um arquivo podem ter
// um método de mesmo nome (o `Rename` da campanha e o da sessão moram em arquivos diferentes, mas nada impede).
func methodName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	receiver := fn.Recv.List[0].Type
	if star, ok := receiver.(*ast.StarExpr); ok {
		receiver = star.X
	}
	if ident, ok := receiver.(*ast.Ident); ok {
		return ident.Name + "." + fn.Name.Name
	}
	return fn.Name.Name
}
