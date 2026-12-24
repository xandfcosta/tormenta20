package convention

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// O DOMÍNIO NÃO TEM BANCO (ADR 0017): a regra recebe o estado pronto e devolve o que decidiu, e quem lê e grava é o
// `app/`. Uma regra que lesse por conta própria leria dentro da transação do comando sem ninguém ver (ADR 0014).
//
// O `context` entra na recusa porque toda leitura e toda gravação pede um: a função do domínio que o recebe está a
// uma linha de tocar o banco. A linha do banco como DADO também não entra: a ficha tem os tipos dela
// (`sheet.CharacterState`), e quem os leva às tabelas é o `app/character`.
func TestNoDomainPackageReachesTheDatabase(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("achar a raiz: %v", err)
	}
	set := token.NewFileSet()
	measured := 0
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
}
