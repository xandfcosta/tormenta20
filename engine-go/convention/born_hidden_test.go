package convention

import (
	"regexp"
	"strings"
	"testing"
)

// O QUE COMEÇA ESCONDIDO NASCE ESCONDIDO.
//
// O `data-show` só é avaliado depois que o Datastar carrega. Até lá o nó está no documento e PINTA: meio segundo de
// diálogo, de aviso vazio ou de superfície empilhada. O `style="display:none"` ao lado do `data-show` faz o nó nascer
// escondido, e o Datastar o tira quando a expressão fica verdadeira.
//
// Aqui se julga a expressão que o texto prova começar falsa: o sinal puro (`$x`) e o que compara com vazio (`$x != ”`),
// porque os sinais assim nascem `false` ou vazios. As outras dependem do estado da página, e quem as mede é o navegador,
// em toda cena registrada, no `appearance.spec.ts`.
func TestNoDataShowNodeIsBornVisible(t *testing.T) {
	t.Parallel()
	// O nó ABERTO inteiro, que é onde os atributos moram. `[^<>"]|"[^"]*"` atravessa o valor de um atributo que
	// contenha `>`: todo `data-on:` deste repositório carrega expressão com `>` e `&&`.
	openTag := regexp.MustCompile(`<(\w+)((?:[^<>"]|"[^"]*")*?)>`)
	startsFalse := regexp.MustCompile(`data-show="\$[a-z0-9_.]+(?: !==? '')?"`)
	bornHidden := regexp.MustCompile(`style="display: ?none"`)

	candidates := 0
	for _, source := range writtenTexts(t, "*.templ") {
		text := strings.Join(withoutComments(source.text), "\n")
		for _, m := range openTag.FindAllStringSubmatchIndex(text, -1) {
			attributes := text[m[4]:m[5]]
			if !startsFalse.MatchString(attributes) {
				continue
			}
			candidates++
			if !bornHidden.MatchString(attributes) {
				t.Errorf("%s:%d — <%s> se esconde SÓ pelo `data-show`: ele nasce visível e pinta até o "+
					"Datastar chegar.\nPonha `style=\"display:none\"` ao lado.",
					source.path, strings.Count(text[:m[0]], "\n")+1, text[m[2]:m[3]])
			}
		}
	}

	// O DENOMINADOR: um regex que parou de casar e um repositório sem piscada dizem a mesma coisa.
	if candidates < 15 {
		t.Fatalf("o guarda achou só %d nós que ele sabe julgar: o padrão parou de casar", candidates)
	}
}
