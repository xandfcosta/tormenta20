package api

import (
	"html"
	"net/http"
	"strings"
	"testing"

	"t20engine/serve/web/table"
)

// O zoom é comportamento de NAVEGADOR — `--quadrado` muda e a cena inteira
// deriva —, então o que um teste de servidor segura é pouco: com que quadrado a
// página nasce, e em que limites os botões se desligam. O resto é do e2e.
func TestTheZoomIsBornAtTheDefaultAndRespectsTheLimits(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	screen := f.requests(t, f.gm, http.MethodGet, f.tableUrl(), "").Body.String()

	// O CONTROLE: a faixa está na página. Sem isto, as buscas abaixo falhariam
	// por motivo errado e "não achei o limite" leria como "o limite sumiu"
	// quando a verdade seria "a cena não desenhou o zoom".
	if !strings.Contains(screen, "Enquadrar e montar o mapa") {
		t.Fatal("a cena não desenhou os controles de enquadramento")
	}

	// O padrão e os limites vão ESCRITOS À MÃO: pedidos às funções que a página
	// chama, um limite errado passaria verde.
	if !strings.Contains(screen, "square: 44") {
		t.Error("a página não nasce com o quadrado de 44px")
	}
	// A busca é pela EXPRESSÃO inteira e não pelo número: procurar "20" numa
	// página HTML acha vinte coisas — uma classe, um tamanho, um id — e a
	// asserção passaria verde com o limite trocado.
	//
	// E ela vai ESCAPADA: `<=` sai como `&lt;=` porque o valor do atributo é
	// DINÂMICO, e só valor constante sai literal (está no guia do pacote). No
	// navegador não muda nada — o parser desfaz o escape —, mas um teste que lê
	// HTML cru compara com a forma do fio.
	for _, expression := range []string{"$square <= 20", "$square >= 96"} {
		if !strings.Contains(screen, html.EscapeString(expression)) {
			t.Errorf("a expressão de limite %q não está na cena", expression)
		}
	}
	// O enquadramento é de TODO MUNDO: o jogador enquadra a própria janela, e
	// depender do mestre para aproximar no telefone não é enquadramento, é
	// pedido. Vale para o centralizar pela mesma razão — achar o grupo num plano
	// sem bordas é problema de quem está olhando, não de quem montou a cena.
	forPlayer := f.requests(t, f.player, http.MethodGet, f.tableUrl(), "").Body.String()
	if !strings.Contains(forPlayer, "Enquadrar o mapa") {
		t.Error("o jogador não recebeu os controles de enquadramento")
	}
	if !strings.Contains(forPlayer, table.CenterTarget(table.BoardView{})) {
		t.Error("o jogador não recebeu o centralizar")
	}
}
