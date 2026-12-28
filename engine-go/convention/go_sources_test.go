package convention

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// goSource é um arquivo de Go analisado, com o caminho a partir do `engine-go/`.
type goSource struct {
	path string
	file *ast.File
}

var goSourcePositions = token.NewFileSet()

// parseEngineGo analisa o `engine-go/` UMA vez por processo, menos o `_templ.go`, que é gerado.
var parseEngineGo = sync.OnceValues(func() ([]goSource, error) {
	var sources []goSource
	err := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "node_modules" {
			return fs.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_templ.go") {
			return nil
		}
		file, err := parser.ParseFile(goSourcePositions, path, nil, 0)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel("..", path)
		sources = append(sources, goSource{path: filepath.ToSlash(relative), file: file})
		return err
	})
	return sources, err
})

// goSources são os arquivos de Go das pastas pedidas, testes inclusive; sem pasta, os do `engine-go/` inteiro. Pasta que
// não rende arquivo nenhum reprova: um guarda verde sobre nada diz a mesma coisa que um guarda satisfeito.
//
//	goSources(t, "app", "serve/web") // [{app/app.go …} …]
func goSources(t *testing.T, folders ...string) []goSource {
	t.Helper()
	all, err := parseEngineGo()
	if err != nil {
		t.Fatalf("analisar o engine-go: %v", err)
	}
	if len(folders) == 0 {
		return all
	}
	var chosen []goSource
	for _, folder := range folders {
		before := len(chosen)
		for _, source := range all {
			if strings.HasPrefix(source.path, folder+"/") {
				chosen = append(chosen, source)
			}
		}
		if len(chosen) == before {
			t.Fatalf("nenhum arquivo de Go em engine-go/%s: se a pasta mudou de lugar, o guarda acompanha", folder)
		}
	}
	return chosen
}

// productionGo são os `goSources` sem os testes.
func productionGo(t *testing.T, folders ...string) []goSource {
	t.Helper()
	var production []goSource
	for _, source := range goSources(t, folders...) {
		if !strings.HasSuffix(source.path, "_test.go") {
			production = append(production, source)
		}
	}
	return production
}

// at é o endereço de um nó para a mensagem de falha: `app/app.go:12`.
func (s goSource) at(node ast.Node) string {
	return fmt.Sprintf("%s:%d", s.path, goSourcePositions.Position(node.Pos()).Line)
}
