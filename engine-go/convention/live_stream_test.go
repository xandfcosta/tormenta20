package convention

import (
	"strconv"
	"strings"
	"testing"
)

// O FLUXO LONGO ABRE PELO `ui.LiveStream`, OU DESISTE NO MEIO DA SESSÃO (ALE-636).
//
// O Datastar 1.0.5 conta as novas tentativas de um `@get` pela vida inteira da página: a espera dobra a
// cada queda até 30 s, e depois da décima o fluxo não volta mais. Medido com treze reinícios do
// servidor, como num deploy: 0,6 s, 1,6 s, 3,6 s… 29,6 s, e depois nada. Na 1.0.4, todo retorno levava
// ~0,6 s. O `ui.LiveStream` passa ao `@get` as opções que tiram o teto e o recuo.
//
// O guarda lê o `Init` da página, que é por onde os fluxos longos abrem (a Mesa, as páginas à parte
// dela, a ficha ao vivo e a tela de exibição), e não o handler: o defeito mora no TEXTO do `@get`, e nenhum teste de Go vê o
// runtime reconectar. Quem prova o comportamento é o `live-stream-reconnects.spec.ts`, no e2e.
func TestEveryLiveStreamOpensThroughLiveStream(t *testing.T) {
	t.Parallel()
	initsRead := 0
	var offenders []string
	for _, source := range productionTexts(t, "engine-go/serve/*.go", "engine-go/serve/*.templ") {
		for n, line := range strings.Split(source.text, "\n") {
			trimmed := strings.TrimSpace(line)
			opensThePage := strings.HasPrefix(trimmed, "Init:") || strings.Contains(trimmed, ".Init = ") || strings.Contains(trimmed, "data-init=")
			if strings.HasPrefix(trimmed, "//") || !opensThePage {
				continue
			}
			initsRead++
			if strings.Contains(trimmed, "@get(") {
				offenders = append(offenders, source.path+":"+strconv.Itoa(n+1)+" — "+trimmed)
			}
		}
	}

	// O DENOMINADOR: são três fluxos longos hoje, e um guarda que não leu nenhum `Init:` não provou nada.
	if initsRead < 3 {
		t.Fatalf("o guarda leu %d `Init:` de página e esperava ao menos os três fluxos longos — a varredura "+
			"encolheu (arquivo movido, campo renomeado?)", initsRead)
	}
	for _, offender := range offenders {
		t.Errorf("%s\n    abre o fluxo com `@get` cru: use `ui.LiveStream(endereço)`, senão o Datastar 1.0.5 "+
			"desiste dele depois de dez quedas", offender)
	}
}
