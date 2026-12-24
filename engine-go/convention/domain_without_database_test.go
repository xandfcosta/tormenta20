package convention

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// sheetRowsAsData são os imports que a ficha ainda tem do banco: as LINHAS como dado e a projeção dos fatos em
// linhas. Nenhum deles lê nem grava, e a lista só encolhe: ela some quando as linhas virarem tipos da ficha.
var sheetRowsAsData = map[string]bool{
	"database/sql":               true,
	"t20engine/infra/db":         true,
	"t20engine/infra/db/dbvalue": true,
	"t20engine/infra/db/sqlcgen": true,
	"t20engine/infra/journal":    true,
}

// O DOMÍNIO NÃO TEM BANCO (ADR 0017): a regra recebe o estado pronto e devolve o que decidiu, e quem lê e grava é o
// `app/`. Uma regra que lesse por conta própria leria dentro da transação do comando sem ninguém ver (ADR 0014).
//
// O `context` entra na recusa porque toda leitura e toda gravação pede um: a função do domínio que o recebe está a
// uma linha de tocar o banco, mesmo onde o import do banco ainda é tolerado como dado.
func TestNoDomainPackageReachesTheDatabase(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("achar a raiz: %v", err)
	}
	set := token.NewFileSet()
	measured, tolerated := 0, map[string]bool{}
	err = filepath.WalkDir(filepath.Join(root, "domain"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		file, err := parser.ParseFile(set, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		measured++
		rel, _ := filepath.Rel(root, path)
		for _, imp := range file.Imports {
			target := strings.Trim(imp.Path.Value, `"`)
			database := target == "context" || target == "database/sql" || strings.HasPrefix(target, "t20engine/infra/")
			if !database {
				continue
			}
			if strings.HasPrefix(rel, "domain/sheet/") && sheetRowsAsData[target] {
				tolerated[target] = true
				continue
			}
			t.Errorf("%s importa %q, e o domínio não tem banco nem infraestrutura (ADR 0017).\n"+
				"Quem lê e grava é o caso de uso, no `app/`: receba aqui o dado já lido, e devolva o que a regra decidiu.",
				rel, target)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("caminhar o domain/: %v", err)
	}
	if measured < 50 {
		t.Fatalf("o guarda leu só %d arquivos em `domain/` — ele está medindo o diretório errado", measured)
	}
	for target := range sheetRowsAsData {
		if !tolerated[target] {
			t.Errorf("a ficha não importa mais %q: tire-o do `sheetRowsAsData`, que só encolhe", target)
		}
	}
}
