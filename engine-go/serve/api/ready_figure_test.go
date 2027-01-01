package api

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// drawnAs é o arquivo da imagem da peça e as marcas de desenho dela e da imagem, em ordem alfabética.
func drawnAs(t *testing.T, f sceneFixture, who int64, path, label string) (file string, marks []string) {
	t.Helper()
	for _, piece := range nodesWithClassToken(parsedPage(t, f.requests(t, who, http.MethodGet, path, "")), "board-token") {
		if !strings.HasPrefix(attr(piece, "aria-label"), label+" em ") {
			continue
		}
		for _, face := range nodesWithClassToken(piece, "board-face") {
			file, _, _ = strings.Cut(attr(face, "src"), "?")
			for _, mark := range []string{"data-glyph", "data-portrait"} {
				if hasAttr(face, mark) {
					marks = append(marks, mark)
				}
			}
		}
		for _, mark := range []string{"data-doll", "data-loose"} {
			if hasAttr(piece, mark) {
				marks = append(marks, mark)
			}
		}
		slices.Sort(marks)
		return file, marks
	}
	t.Fatalf("a peça %q não está em %s", label, path)
	return "", nil
}

// Cada figura aparece no mapa do jeito que o desenho dela permite: o corpo inteiro em pé, o retrato dentro da borda e o
// objeto solto na casa. A silhueta escolhida à mão continua silhueta.
func TestEachReadyPictureStandsOnTheMapInItsOwnWay(t *testing.T) {
	f := newSceneFixture(t)
	on := f.mapSurfaces(t)["mesa"]
	for _, c := range []struct {
		name, look, image, file string
		marks                   []string
	}{
		{"Goblin Salteador", "npc", "", "/static/library/allen/goblin.webp", []string{"data-doll"}},
		{"Necromante", "npc", "", "/static/library/wesnoth/necromante.webp", []string{"data-portrait"}},
		{"Baú", "object", "", "/static/library/wesnoth/bau.webp", []string{"data-doll", "data-loose"}},
		{"Vulto", "npc", "ready:goblin", "/static/library/goblin.svg", []string{"data-glyph"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f.posts(t, f.gm, on.page+"/tabuleiro/pecas/nova", newPiece(c.name, c.look, c.image))
			if file, marks := drawnAs(t, f, f.player, on.page, c.name); file != c.file || !slices.Equal(marks, c.marks) {
				t.Errorf("a peça mostra %q com %v, e era %q com %v", file, marks, c.file, c.marks)
			}
		})
	}
}
