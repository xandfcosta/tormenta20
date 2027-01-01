package table

import (
	"html"
	"regexp"
	"testing"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/serve/web/ui"
)

// postAddress casa o endereço de um `@post`, com o pedaço que a expressão soma no navegador (`'…/' + $sinal + '/editar'`).
var postAddress = regexp.MustCompile(`@post\('([^']*)'(?:\s*\+\s*\$\w+\s*\+\s*'([^']*)')?`)

// TODO GESTO QUE O RASCUNHO DESENHA TEM ROTA NELE. O `TestEveryDraftToolHasARoute` cobre o trilho; este lê a tela inteira, e
// pega o menu da peça, a área de transferência e o laço, que o rascunho herda do tabuleiro da Mesa.
//
// As peças são uma de cada espécie, porque o menu muda com elas: a cena que saiu de uma mesa guarda a linha da fila e o PV
// do objeto, e o rascunho não tem com que atacá-los.
func TestEveryGestureTheDraftDrawsHasARoute(t *testing.T) {
	router := chi.NewRouter()
	Scene{}.DraftRoutes(router)

	entry := "linha-da-fila"
	scene := &board.BoardState{
		ID: "cripta", Place: "Cripta", Terrain: "crypt",
		Tokens: []board.BoardToken{
			{ID: "muda", Label: "Estátua", Kind: "object", Footprint: 1},
			{ID: "da-fila", Label: "Zumbi", Kind: "npc", Footprint: 1, X: 2, EntryID: &entry, CameFrom: &engine.Square{X: 1}},
			{ID: "objeto", Label: "Barril", Kind: "object", Footprint: 1, X: 4, Size: "Médio", Material: "madeira", HpMax: 10, HpCurrent: 10},
		},
		Markers: []board.BoardMarker{{ID: "marca", Text: "A", Color: "ouro"}},
	}
	drawn, err := ui.RenderFragment(t.Context(), draftBoardRegion(draftView{Place: "Cripta", Board: draftBoardOf(scene, 12, 7, pieceFaces{asset: sameAddress})}))
	if err != nil {
		t.Fatalf("desenhar o rascunho: %v", err)
	}

	measured := map[string]bool{}
	for _, found := range postAddress.FindAllStringSubmatch(html.UnescapeString(drawn), -1) {
		path := found[1]
		if found[2] != "" {
			path += "alguma" + found[2]
		}
		if measured[path] {
			continue
		}
		measured[path] = true
		if !rotaExiste(router, path) {
			t.Errorf("o rascunho desenha um gesto que posta em %s, e essa rota não existe: dê a rota ao rascunho ou tire o gesto dele", path)
		}
	}
	if len(measured) < 15 {
		t.Fatalf("só %d gestos medidos: a leitura dos `@post` ficou cega", len(measured))
	}
}
