package convention

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// filesOutsideGit são os arquivos que a prosa cita sabendo que o git não os tem. O arquivo APAGADO não entra: a frase
// passa a dizer a regra sem o endereço dele.
var filesOutsideGit = map[string]string{}

// citedFile é o que parece arquivo do repositório: um nome com extensão de fonte.
//
// SÓ `.go` E `.templ`: nas outras extensões a prosa cita arquivo de fora — o `.js` de uma biblioteca, o `.ts` de onde uma
// regra veio. O primeiro caractere não pode ser `_`, senão `_test.go` e `_templ.go` entram, e esses são padrões de nome.
var citedFile = regexp.MustCompile(`\b([A-Za-z0-9][A-Za-z0-9_./-]*\.(?:go|templ))\b`)

// NENHUMA CITAÇÃO NOMEIA UM ARQUIVO QUE NÃO EXISTE.
//
// Mover ou renomear um arquivo deixa para trás os comentários que apontavam para ele, e nada disso aparece no diff.
//
// Ele compara o NOME do arquivo, e não o caminho inteiro, e o preço é declarado: um caminho cujo DIRETÓRIO mudou passa,
// desde que o arquivo ainda exista em algum lugar. O que se caça aqui é o arquivo apagado ou renomeado.
func TestNoCitationNamesAMissingFile(t *testing.T) {
	t.Parallel()
	existing := map[string]bool{}
	for _, path := range trackedFiles(t) {
		existing[filepath.Base(path)] = true
	}
	measured := 0
	excused := map[string]bool{}
	for _, source := range citingTexts(t) {
		for number, row := range strings.Split(source.text, "\n") {
			for _, cited := range citedFile.FindAllString(row, -1) {
				measured++
				name := filepath.Base(cited)
				switch {
				case existing[name]:
				case source.path == "engine-go/convention/file_citations_test.go":
				case filesOutsideGit[name] != "":
					excused[name] = true
				default:
					t.Errorf("%s:%d cita %s, que não existe na árvore.\n"+
						"Se o arquivo foi MOVIDO ou RENOMEADO, a citação acompanha; se foi APAGADO, a frase sai ou passa "+
						"a dizer a regra sem o endereço dele.", source.path, number+1, cited)
				}
			}
		}
	}
	for name := range filesOutsideGit {
		if !excused[name] {
			t.Errorf("`filesOutsideGit` perdoa %s, que ninguém cita ou que já existe na árvore: tire-o da lista", name)
		}
	}
	if measured < 300 {
		t.Fatalf("só %d citações de arquivo lidas — o guarda ficou cego", measured)
	}
}
