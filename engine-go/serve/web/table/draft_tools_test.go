package table

import (
	"slices"
	"t20engine/domain/board"
	"testing"

	"github.com/go-chi/chi/v5"
)

// TODA FERRAMENTA DESENHADA NO RASCUNHO TEM ROTA NELE.
//
// O rascunho reusa o `gmTools` inteiro, e com ele o TRILHO inteiro: as
// ferramentas que não são `GMOnly` aparecem lá numeradas e com atalho de
// teclado, sem ninguém as ter escolhido para aquela tela.
//
// **O modo de falha é o pior desta casa: o gesto oferecido que o servidor não
// atende.** Nada estoura, nada aparece no console do servidor além de um 404, e
// a tela simplesmente não muda — quem clica conclui que a ferramenta não faz
// nada, ou que travou.
//
// O guarda varre o TRILHO DE VERDADE (`MapTools`) contra o ROTEADOR DE VERDADE,
// e é essa dupla que o torna útil: uma lista escrita à mão dos dois lados
// concordaria consigo mesma para sempre. A ferramenta que nascer amanhã entra
// aqui sozinha, e quem esquecer a rota dela descobre pelo nome dela.
func TestEveryDraftToolHasARoute(t *testing.T) {
	router := chi.NewRouter()
	Scene{}.DraftRoutes(router)

	// O que cada ferramenta POSTA, com um caminho de exemplo. Não é a expressão
	// que o `.templ` monta — ela é JavaScript com concatenação, e reimplementá-la
	// aqui mediria a reimplementação. É o VERBO de cada uma, e ele muda junto com
	// a rota: uma rota renomeada derruba este caso.
	const base = "/campanhas/12/lugares/7/tabuleiro"
	placed := map[string]string{
		"":                   base + "/pecas/alguma/mover",
		ViewTool:             "", // a mão é do NAVEGADOR: ela arrasta a vista e não fala com o servidor
		FerramentaDaRegua:    base + "/regua",
		FerramentaDoGabarito: base + "/gabarito",
		MarkTool:             base + "/marcadores/novo",
		EraserTool:           base + "/terreno/limpar",
		NewPieceTool:         base + "/pecas/nova",
		HeldPieceTool:        base + "/pecas/nova",
	}

	measured := 0
	for _, f := range rail(true) {
		path, declared := placed[f.ID]
		if !declared {
			// O PINCEL de terreno: TODOS na mesma rota, porque a espécie viaja no corpo.
			if !slices.ContainsFunc(board.TerrainKinds, func(b board.TerrainBrush) bool { return string(b.ID) == f.ID }) {
				t.Errorf("a ferramenta %q (%s) é desenhada no rascunho e não é pincel nem está em `placed`: "+
					"diga aqui o que ela posta", f.Label, f.ID)
				continue
			}
			path = base + "/terreno"
		}
		if path == "" {
			continue
		}
		measured++
		if !rotaExiste(router, path) {
			t.Errorf("a ferramenta %q (%s) é desenhada no rascunho e posta em %s, que não existe lá",
				f.Label, f.ID, path)
		}
	}
	// A peça avulsa e a que a Biblioteca deixou à espera ficam FORA da fileira numerada (ver `gmTools`), então o
	// `rail` não as devolve — e elas são desenhadas no rascunho do mesmo jeito.
	for _, tool := range []string{NewPieceTool, HeldPieceTool} {
		measured++
		if !rotaExiste(router, placed[tool]) {
			t.Errorf("a ferramenta %q é desenhada no rascunho e posta em %s, que não existe lá", tool, placed[tool])
		}
	}

	// O DENOMINADOR. Uma lista de reprovados vazia e um trilho que não devolveu
	// ferramenta nenhuma se parecem no terminal.
	if measured < 8 {
		t.Fatalf("só %d ferramentas medidas — o guarda ficou cego", measured)
	}
}

// rotaExiste pergunta ao ROTEADOR, e não a uma lista de strings.
//
// Pelo `chi.RouteContext` e não por um `ServeHTTP`: servir exigiria uma `Scene`
// com porta de verdade, e o que se quer saber é se o caminho CASA — quem
// responde 403 ou 500 depois já é outra pergunta, presa noutro caso.
func rotaExiste(router chi.Router, path string) bool {
	ctx := chi.NewRouteContext()
	return router.Match(ctx, "POST", path)
}

// A TRAVA das duas rotas de medir NÃO mora aqui, e é deliberado.
//
// Este arquivo pergunta ao ROTEADOR se o caminho casa, e mais nada. Quem prova
// que um estranho não mede o rascunho é o `api`, com servidor de verdade —
// `TestAStrangerDoesNotMeasureThePlaceDraft`. Uma tentativa de provar isso aqui
// entrou em PÂNICO em vez de reprovar: uma `Scene{}` sem porta estoura assim que
// o handler chama a porta, e um teste que mede o pânico mede o dublê.
