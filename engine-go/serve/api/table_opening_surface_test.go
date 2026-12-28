package api

import (
	"net/http"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

// A SUPERFÍCIE QUE ABRE já chega marcada na barra. Quem marca depois é o Datastar, e sem a marca do servidor a barra
// passa o primeiro instante dizendo que nenhuma está aberta.
func TestTheSessionBarArrivesWithTheOpeningSurfaceMarked(t *testing.T) {
	f := newSceneFixture(t)
	f.scene(t)
	for _, side := range []struct {
		bar     string
		reader  int64
		opening string
	}{
		{"Superfícies da sessão", f.player, "Mesa"},
		{"Superfícies do mestre", f.gm, "Fila"},
	} {
		bar := findNode(parsedPage(t, f.requests(t, side.reader, http.MethodGet, f.tableUrl(), "")), "aria-label", side.bar)
		if bar == nil {
			t.Fatalf("a sessão não tem a barra %q", side.bar)
		}
		var marked []string
		for _, button := range elementsWhere(bar, func(n *html.Node) bool { return n.Data == "button" }) {
			if attr(button, "aria-current") == "page" {
				marked = append(marked, strings.TrimSpace(textOf(button)))
			}
		}
		if len(marked) != 1 || marked[0] != side.opening {
			t.Errorf("%s: marcadas = %q; quero só %q", side.bar, marked, side.opening)
		}
	}
}
