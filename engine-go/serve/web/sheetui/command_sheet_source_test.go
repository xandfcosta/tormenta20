package sheetui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// SÓ A PÁGINA MONTA A FICHA PELAS TABELAS.
//
// O comando decide — posse, preço, a irmã de postura a derrubar, a magia que se conhece —, e decide sobre a ficha
// refeita da linha do tempo (`LoadRebuilt`), a mesma que os escritores do `domain/sheet` conferem. A página só
// desenha, e desenha das tabelas, onde o banco ordena.
//
// A varredura é pela CHAMADA, e não pelo comando: uma lista de comandos subcontaria o próximo que nascesse, e
// quem chama `LoadCharacter` fora da página é, por construção, alguém que não é a página.
func TestNoSheetCommandDecidesOnTheTables(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ler o pacote: %v", err)
	}
	set := token.NewFileSet()
	pageLoads := 0
	for _, entry := range files {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, name, nil, 0)
		if err != nil {
			t.Fatalf("ler %s: %v", name, err)
		}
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
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "LoadCharacter" {
					return true
				}
				if fn.Name.Name == "LoadFrom" {
					pageLoads++
					return true
				}
				t.Errorf("%s: %s monta a ficha pelas TABELAS (`LoadCharacter`). Fora da página, quem monta a ficha "+
					"decide, e decide sobre a ficha refeita: troque por `s.deps.LoadRebuilt`",
					set.Position(call.Pos()), fn.Name.Name)
				return true
			})
		}
	}
	if pageLoads == 0 {
		t.Fatal("o guarda não achou a montagem da página (`LoadFrom`) — ela mudou de nome, e ele ficou sem o " +
			"caso que permite")
	}
}
