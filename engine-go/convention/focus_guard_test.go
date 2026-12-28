package convention

import (
	"regexp"
	"strings"
	"testing"
)

// TestNoFocusAsksTheServerWithoutAKeyboardGuard: pedido disparado por FOCO é
// afordância de TECLADO, e por isso ele pede `:focus-visible`.
//
// A razão está no `engine-go/docs/datastar.md`, em "Dois pedidos de UM gesto: quem
// CHEGA por último manda": o clique do mouse também FOCA, então um nó que pede
// ao servidor nos dois manda dois pedidos por gesto, e a ordem de CHEGADA não é
// a de saída. No bestiário isso fechava a ficha que o clique tinha acabado de
// abrir — sem erro, sem log, e só na máquina carregada, então o CI pegou duas
// vezes o que a bancada nunca reproduziu.
//
// # Por que ele mora AQUI e não no pacote da cena
//
// Ele nasceu em `api/master_dialog_test.go` e varria `*.templ` do
// PRÓPRIO diretório — o que estava certo enquanto todas as cenas eram um pacote
// só. Na ALE-278 o bestiário virou `web/master`, e mudar o guarda de casa junto
// teria deixado ele varrendo QUATRO arquivos e ignorando os outros três, com o
// terminal dizendo verde. Medido no dia da mudança: dos quatro `.templ` com
// `data-on:focus`, um é do `web/master` e três são do `api` (campanhas, o
// tabuleiro da mesa e personagens).
//
// É a forma que o `docs/testing.md` descreve em "Um guarda só mede o que ele
// VISITA", e o conserto é o mesmo que o guarda de tinta levou: **caminhada, não
// lista** — nem lista de cenas, nem, como aqui, o diretório em que o arquivo por
// acaso mora. O `convention/` existe exatamente para a regra que é de todos os
// pacotes e de nenhum.
func TestNoFocusAsksTheServerWithoutAKeyboardGuard(t *testing.T) {
	t.Parallel()
	// Um `data-on:focus…` inteiro, com os modificadores e o valor: o Datastar
	// escreve `data-on:focus__throttle.100ms.leading={ … }`, e é o VALOR que diz
	// se há pedido e se há guarda.
	theFocus := regexp.MustCompile(`data-on:focus[a-zA-Z0-9_.]*=`)

	findings := 0
	for _, source := range writtenTexts(t, "*.templ") {
		text := strings.Join(withoutComments(source.text), "\n")
		for _, found := range theFocus.FindAllStringIndex(text, -1) {
			gesture := attributeValue(text, found[1])
			if !strings.Contains(gesture, "@get(") && !strings.Contains(gesture, "@post(") {
				continue // só mexe em sinal local: não pede nada, não corre com ninguém
			}
			findings++
			if !strings.Contains(gesture, ":focus-visible") {
				t.Errorf("%s: um foco pede ao servidor sem guarda de teclado — o clique do mouse "+
					"foca também, e o pedido dele chega DEPOIS do pedido do clique numa máquina "+
					"carregada, desfazendo o que o clique fez. Embrulhe em "+
					"`el.matches(':focus-visible') && (…)`: %s", source.path, gesture)
			}
		}
	}

	// O DENOMINADOR: "nada reprovou" e "não mediu" são a mesma cor no terminal.
	if findings == 0 {
		t.Fatal("nenhum `data-on:focus…` com `@get`/`@post` foi encontrado na fonte: " +
			"o guarda não mediu nada, e o casamento do padrão é o primeiro suspeito")
	}
}
