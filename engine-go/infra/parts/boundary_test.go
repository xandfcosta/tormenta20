package parts

import (
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// A MÁQUINA DE PARTES É FOLHA. Ela está na lista de permitidos do `live` e do `board` porque não conhece regra
// nenhuma: compara e escreve campos pelo JSON. Com um import do projeto aqui, os dois contextos passariam a
// alcançá-lo de graça, e os guardas de lá não veriam.
func TestThePartsMachineImportsNothing(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ler o pacote: %v", err)
	}
	set := token.NewFileSet()
	visited := 0
	for _, entry := range files {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		visited++
		file, err := parser.ParseFile(set, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("ler %s: %v", name, err)
		}
		for _, imp := range file.Imports {
			if path := strings.Trim(imp.Path.Value, `"`); strings.HasPrefix(path, "t20engine/") {
				t.Errorf("%s importa %q — a máquina de partes é FOLHA, e os contextos que a usam passariam a "+
					"alcançar %q sem os guardas deles verem", name, path, path)
			}
		}
	}
	// Sem isto, apagar o pacote deixaria o guarda VERDE.
	if visited == 0 {
		t.Fatal("nenhum arquivo .go visitado — o guarda ficou cego")
	}
}
