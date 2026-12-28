package convention

import (
	"regexp"
	"strings"
	"testing"
)

// shownWhenHome é o arquivo da função que escreve o `data-show`.
const shownWhenHome = "engine-go/serve/web/ui/shown_when.go"

// O QUE COMEÇA ESCONDIDO NASCE ESCONDIDO.
//
// O `data-show` só é avaliado depois que o Datastar carrega. Até lá o nó está no documento e PINTA: meio segundo de
// diálogo, de aviso vazio ou de superfície empilhada. O `ui.ShownWhen` escreve a condição e o começo juntos, e não deixa
// escolher um sem o outro.
//
// O guarda cobra três coisas no texto: que ninguém escreva `data-show` por fora; que a tag não leve um segundo `style`,
// que o navegador descarta; e que a expressão que o texto prova começar falsa — o sinal puro e o comparado com
// vazio — não se declare mostrada. O começo das outras depende da página, e quem o mede é o navegador, em
// toda cena registrada, no `appearance.spec.ts`.
func TestEveryDataShowSaysHowTheNodeStarts(t *testing.T) {
	t.Parallel()
	byHand := regexp.MustCompile(`data-show=|"data-show"`)
	call := regexp.MustCompile(`\bShownWhen\(`)
	secondStyle := regexp.MustCompile(`(?:^|\s)style=`)
	startsFalse := regexp.MustCompile(`ShownWhen\("\$[a-z0-9_.]+(?: !==? '')?", ui\.StartsShown\)`)

	calls := 0
	for _, source := range productionTexts(t, "*.templ", "*.go") {
		if source.path == shownWhenHome {
			continue
		}
		text := strings.Join(withoutComments(source.text), "\n")
		line := func(at int) int { return strings.Count(text[:at], "\n") + 1 }
		for _, m := range byHand.FindAllStringIndex(text, -1) {
			t.Errorf("%s:%d — `data-show` escrito à mão: o nó pinta até o Datastar chegar.\n"+
				"Escreva `{ ui.ShownWhen(condição, ui.StartsHidden)... }`, ou `ui.StartsShown` se ele começa à vista.",
				source.path, line(m[0]))
		}
		for _, m := range startsFalse.FindAllStringIndex(text, -1) {
			t.Errorf("%s:%d — a condição começa FALSA e o nó se declara mostrado: ele pinta e some.\n"+
				"Troque por `ui.StartsHidden`.", source.path, line(m[0]))
		}
		for _, m := range call.FindAllStringIndex(text, -1) {
			calls++
			if tag, ok := openTagAround(text, m[0]); ok && secondStyle.MatchString(tag) {
				t.Errorf("%s:%d — a tag tem `ShownWhen` e outro `style`: o navegador fica com um só, sem erro.\n"+
					"Passe o estilo do nó como terceiro argumento do `ShownWhen`.", source.path, line(m[0]))
			}
		}
	}

	// O DENOMINADOR: um regex que parou de casar e um repositório sem piscada dizem a mesma coisa.
	if calls < 15 {
		t.Fatalf("o guarda achou só %d usos do `ShownWhen`: o padrão parou de casar", calls)
	}
}

// openTagAround é o texto da tag que contém a posição `at`, e false fora de uma tag, como num `.go`. As aspas e as
// chaves são atravessadas inteiras, porque as expressões carregam `>` e `&&`.
//
//	openTagAround(`<p { f("a > b")... } class="x">`, 5) // `<p { f("a > b")... } class="x"`, true
func openTagAround(text string, at int) (string, bool) {
	start := strings.LastIndex(text[:at], "<")
	if start < 0 || start+1 >= len(text) || text[start+1] < 'a' || text[start+1] > 'z' {
		return "", false
	}
	depth, quote := 0, byte(0)
	for i := start; i < len(text); i++ {
		c := text[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '`':
			quote = c
		case c == '{':
			depth++
		case c == '}':
			depth--
		case c == '>' && depth == 0:
			return text[start:i], i > at
		}
	}
	return "", false
}
