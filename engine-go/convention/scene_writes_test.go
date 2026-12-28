package convention

import (
	"go/ast"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NENHUMA CENA ESCREVE SQL.
//
// Uma cena que grava direto no banco decide o que gravar, e aí a REGRA fica de um lado da fronteira e o `INSERT` do
// outro — a autorização numa função, a ordem das escritas noutra, e nenhuma das duas alcançável de fora do HTTP.
//
// # Ele descobre o que ESCREVE, em vez de enumerar
//
// A lista de queries de escrita sai do `query.sql`, lendo qual verbo cada uma
// usa. Enumerar à mão aqui teria o defeito de sempre: uma query nova nasceria
// fora da varredura, em silêncio. É a mesma forma do
// `TestNoQueryWritesTheVitalStateBesideItsFact`.
//
// # O que ele NÃO proíbe
//
// LER. A cena desenha o que o banco tem, e uma leitura não decide nada — o
// `Queries()` continua na porta de quem lê. O que ele proíbe é a cena ser a
// última a saber o que foi gravado.
func TestNoSceneWritesSql(t *testing.T) {
	t.Parallel()
	writers := writingQueries(t)
	if len(writers) < 30 {
		t.Fatalf("o guarda achou só %d queries de escrita no `query.sql` — "+
			"o formato do arquivo mudou e ele parou de ler", len(writers))
	}
	readingsSeen := 0
	for _, source := range productionGo(t, "serve/web") {
		ast.Inspect(source.file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			target, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if !writers[target.Sel.Name] {
				if strings.HasPrefix(target.Sel.Name, "List") || strings.HasPrefix(target.Sel.Name, "Get") {
					readingsSeen++
				}
				return true
			}
			t.Errorf("%s chama a query de ESCRITA %s.\n"+
				"Cena não grava: ela desenha. Quem decide o que vai para o banco é um caso\n"+
				"de uso em `app/`, e é lá que a autorização e a ORDEM das escritas moram.",
				source.at(call), target.Sel.Name)
			return true
		})
	}
	// O DENOMINADOR das leituras: sem ele, um guarda que parou de reconhecer query nenhuma passaria verde.
	if readingsSeen < 5 {
		t.Fatalf("o guarda não viu nenhuma LEITURA de query nas cenas (%d) — "+
			"a forma da chamada mudou e ele parou de reconhecer query nenhuma", readingsSeen)
	}
}

// writingQueries devolve, do `query.sql`, o nome de toda query que ESCREVE.
//
// Pelo VERBO e não por uma lista: `INSERT`, `UPDATE` e `DELETE` são o que existe
// de escrita em SQL, e uma query nova com qualquer um deles entra sozinha.
func writingQueries(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "infra", "db", "query.sql"))
	if err != nil {
		t.Fatalf("ler o query.sql: %v", err)
	}
	writers := map[string]bool{}
	for _, block := range strings.Split(string(raw), "-- name: ")[1:] {
		name, _, _ := strings.Cut(block, " ")
		body := strings.ToLower(block)
		if strings.Contains(body, "insert ") || strings.Contains(body, "update ") ||
			strings.Contains(body, "delete ") {
			writers[name] = true
		}
	}
	return writers
}
