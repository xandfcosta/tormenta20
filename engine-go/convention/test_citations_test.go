package convention

import (
	"regexp"
	"strings"
	"testing"
)

// testFamilies são os PREFIXOS que a prosa usa para falar de um conjunto de guardas
// (`TestEvery…`, `TestNo…`), e o `TestMain`, que existe em mais de um pacote.
var testFamilies = map[string]bool{"TestEvery": true, "TestNo": true, "TestMain": true, "TestServer": true}

var (
	citedTest    = regexp.MustCompile(`\bTest[A-Z]\w+`)
	declaredTest = regexp.MustCompile(`(?m)^func (Test\w+)`)
)

// NENHUMA CITAÇÃO NOMEIA UM TESTE QUE NÃO EXISTE.
//
// Um `.md` ou um comentário fica errado sem ninguém mexer nele: renomear um teste deixa a explicação dele falando de um
// nome que não existe mais. Não aparece no diff do código, não quebra compilação, e nenhum outro teste pega.
//
// NÃO HÁ LISTA DE EXCEÇÕES, de propósito: a que havia guardava dezenas de testes apagados que ninguém mais citava, e
// perdoaria qualquer citação nova a eles. O teste que saiu sai também da prosa; a história dele está no `git log`, e a
// lição, se houver, no `APRENDIZADOS.md`.
func TestNoCitationNamesAMissingTest(t *testing.T) {
	t.Parallel()
	sources := citingTexts(t)
	declared := map[string]bool{}
	for _, source := range sources {
		for _, found := range declaredTest.FindAllStringSubmatch(source.text, -1) {
			declared[found[1]] = true
		}
	}
	measured := 0
	for _, source := range sources {
		for number, row := range strings.Split(source.text, "\n") {
			for _, cited := range citedTest.FindAllString(row, -1) {
				measured++
				if !declared[cited] && !testFamilies[cited] {
					t.Errorf("%s:%d cita %s, que não existe.\n"+
						"Se o teste foi RENOMEADO, a citação acompanha; se foi APAGADO, a frase sai ou passa a dizer a "+
						"regra sem o nome dele.", source.path, number+1, cited)
				}
			}
		}
	}
	if measured < 150 {
		t.Fatalf("só %d citações lidas — o guarda ficou cego", measured)
	}
}

// citingTexts são os arquivos onde a prosa e os comentários do repositório moram.
func citingTexts(t *testing.T) []sourceText {
	t.Helper()
	return writtenTexts(t,
		":(glob)engine-go/**/*.go", ":(glob)engine-go/**/*.templ", ":(glob)engine-go/**/*.md", ":(glob)engine-go/**/*.ts",
		":(glob)*.md", ":(glob)adr/*.md", ":(glob)docs/**/*.md",
		":(glob)e2e/**/*.go", ":(glob)e2e/**/*.md", ":(glob)e2e/**/*.ts",
	)
}
