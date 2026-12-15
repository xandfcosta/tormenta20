package convention

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// A APRESENTAÇÃO NÃO ABRE TRANSAÇÃO.
//
// Uma transação é o contorno de um gesto: ou as campanhas mudam de dono e a
// conta some juntas, ou nada acontece. Quem desenha esse contorno está
// decidindo o que o gesto É, e isso é caso de uso — não do lado que sabe o que
// é um `http.ResponseWriter`.
//
// ABRIR é o `BeginTx` do `database/sql` e é também o `GestureTx().Do`, que abre o
// gesto: a cena que compõe três casos de uso dentro de um `Do` está desenhando o
// contorno do mesmo jeito.
//
// O sintoma de que ela estava no lugar errado não é abstrato. A porta assinava
// a sessão num método que recebia um `ResponseWriter` para poder escrever um
// 500 lá dentro; a administração apagava conta a partir de um `*http.Request`
// que ela só usava pelo `Context()`. Nos dois casos, o segundo transporte teria
// de chamar a própria rota por dentro ou copiar a regra.
//
// O `serve/` chegou a ZERO na ALE-349, e é por isso que este guarda nasce agora:
// a linha de base é vazia, então ele não tem dívida a administrar — ele falha no
// PRIMEIRO que voltar, com o nome do arquivo.
//
// # O que ele NÃO varre
//
// Os `_test.go`. Um teste do `serve/api` arranja estado, e abrir uma transação
// para semear é encanamento de bancada, não desenho de gesto.
func TestNoPresentationLayerOpensATransaction(t *testing.T) {
	// `Begin` entra junto com `BeginTx` porque o `database/sql` tem os dois, e
	// varrer só o nomeado deixaria a porta aberta pelo irmão sem contexto.
	openings := map[string]bool{"BeginTx": true, "Begin": true}
	// AS DUAS BORDAS QUE ABREM O GESTO NA ROTA, de propósito: o comando da ficha e o da Mesa são um invólucro
	// POR PEDIDO, que junta num commit os casos de uso que um comando chama (escolher a opção de um poder grava
	// o poder e a escolha; trazer o grupo põe cada um na fila). Elas não desenham o que o gesto É — isso é de
	// cada caso de uso, que abre o próprio gesto e reusa o da borda. Qualquer outro `GestureTx().Do` no `serve/`
	// é a cena compondo um gesto, e ela não pode.
	borders := map[string]bool{
		"serve/web/sheetui/routes.go:sheetCommand":     true,
		"serve/web/table/commands.go:landsInOneCommit": true,
	}

	root, err := filepath.Abs("../serve")
	if err != nil {
		t.Fatalf("achar o `serve/`: %v", err)
	}
	set := token.NewFileSet()
	measured := 0
	bordersSeen := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") ||
			strings.HasSuffix(path, "_test.go") {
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
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				target, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				if openings[target.Sel.Name] {
					t.Errorf("%s:%d abre uma transação (`%s`) na camada de APRESENTAÇÃO.\n"+
						"O contorno de um gesto é o caso de uso: mova o corpo para um tipo do\n"+
						"`app/`, que a cena recebe por PARÂMETRO do `New` — e devolva recusa\n"+
						"TIPADA (`app.ErrForbidden`), nunca um número de HTTP.",
						rel, set.Position(call.Pos()).Line, target.Sel.Name)
					return true
				}
				if target.Sel.Name != "Do" || !opensTheGesture(target.X) {
					return true
				}
				site := rel + ":" + fn.Name.Name
				if borders[site] {
					bordersSeen[site] = true
					return true
				}
				t.Errorf("%s:%d abre o gesto (`GestureTx().Do`) na camada de APRESENTAÇÃO, em `%s`.\n"+
					"Compor o gesto é decidir o que ele É, e isso é do caso de uso: mova a sequência para um\n"+
					"método do `app/` que abre o próprio gesto, e a cena chama esse método. Só o comando da\n"+
					"ficha e o da Mesa abrem na rota, como invólucro por pedido.",
					rel, set.Position(call.Pos()).Line, fn.Name.Name)
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("caminhar o `serve/`: %v", err)
	}
	// O CONTROLE das bordas: uma que mudou de nome ou de arquivo deixaria a exceção apontando o vazio, e a
	// próxima borda com o nome velho passaria sem ninguém decidir.
	for site := range borders {
		if !bordersSeen[site] {
			t.Errorf("a borda %s não abre mais o gesto: tire-a da lista, ou corrija o nome", site)
		}
	}

	// O DENOMINADOR: uma lista de reprovados vazia e um diretório não lido se
	// parecem no terminal.
	if measured < 50 {
		t.Fatalf("o guarda leu só %d arquivos em `serve/` — ele está medindo o diretório errado", measured)
	}
}

// opensTheGesture diz se a expressão antes do `.Do` é a transação do gesto: o `GestureTx()` de uma porta ou o
// campo `gestureTx` de quem a guarda.
func opensTheGesture(x ast.Expr) bool {
	switch e := x.(type) {
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		return ok && sel.Sel.Name == "GestureTx"
	case *ast.SelectorExpr:
		return e.Sel.Name == "gestureTx"
	}
	return false
}
