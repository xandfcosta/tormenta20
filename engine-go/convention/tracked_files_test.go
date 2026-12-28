package convention

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// trackedFiles são os arquivos do ÍNDICE do git que casam os padrões, com o caminho
// a partir desta pasta (`../../e2e/...`), que é o que `os.ReadFile` e as mensagens
// de falha usam. Sem padrão, são todos.
//
// O ÍNDICE, e não o disco: o disco da máquina tem o que a CI não tem — o
// `e2e/test-results` que o Playwright deixa depois de uma falha, um rascunho fora do
// git —, e um guarda que lê o disco reprova na máquina o que passa na CI. É a regra
// do `CLAUDE.md`: `git add` antes do `go test`.
//
//	trackedFiles(t, "*.go", "*.md") // [../../engine-go/main.go ../../README.md …]
func trackedFiles(t *testing.T, patterns ...string) []string {
	t.Helper()
	root := filepath.Join("..", "..")
	args := append([]string{"-C", root, "ls-files", "-z", "--cached", "--"}, patterns...)
	output, err := exec.Command("git", args...).Output()
	if err != nil {
		t.Fatalf("git ls-files em %s: %v", root, err)
	}
	var files []string
	for _, relative := range strings.Split(strings.TrimRight(string(output), "\x00"), "\x00") {
		if relative != "" {
			files = append(files, filepath.Join(root, relative))
		}
	}
	if len(files) == 0 {
		t.Fatalf("nenhum arquivo do git casa %q: o guarda está medindo o lugar errado", patterns)
	}
	return files
}

// sourceText é um arquivo do índice com o texto lido, e o caminho a partir da raiz do repositório.
type sourceText struct{ path, text string }

// writtenTexts são os textos escritos à mão que casam os padrões. O `_templ.go` fica de fora: ele repete o `.templ`, e
// acusaria o mesmo sítio duas vezes.
//
//	writtenTexts(t, "*.templ", "*.go") // [{engine-go/serve/web/hub/scene.templ "package hub…"} …]
func writtenTexts(t *testing.T, patterns ...string) []sourceText {
	t.Helper()
	var sources []sourceText
	for _, path := range trackedFiles(t, patterns...) {
		if strings.HasSuffix(path, "_templ.go") {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ler %s: %v", path, err)
		}
		relative, _ := filepath.Rel(filepath.Join("..", ".."), path)
		sources = append(sources, sourceText{path: filepath.ToSlash(relative), text: string(raw)})
	}
	return sources
}

// productionTexts são os `writtenTexts` sem os testes de Go e sem o e2e: o nome que só um teste escreve não prova que o
// app o tem.
func productionTexts(t *testing.T, patterns ...string) []sourceText {
	t.Helper()
	var production []sourceText
	for _, source := range writtenTexts(t, patterns...) {
		if !strings.HasSuffix(source.path, "_test.go") && !strings.HasPrefix(source.path, "e2e/") {
			production = append(production, source)
		}
	}
	return production
}
