package convention

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"t20engine/domain/board"
	"t20engine/domain/library"
)

// O catálogo das imagens prontas e a lista dos chãos montam o endereço pelo id, e o nome sem arquivo só apareceria como peça vazia no mapa. A
// volta também se confere: o arquivo que ninguém lista é peso dentro do binário.
func TestEveryReadyPictureHasItsFile(t *testing.T) {
	t.Parallel()
	static := filepath.Join("..", "serve", "web", "assets", "static")
	listed := map[string]bool{}
	for _, collection := range library.Collections {
		for _, entry := range collection.Entries {
			listed[entry.File()], listed[entry.Thumbnail()] = true, true
		}
	}
	for _, ground := range board.PlaceGrounds {
		if ground.Textured {
			listed[ground.Texture()] = true
		}
	}
	for file := range listed {
		if _, err := os.Stat(filepath.Join(static, file)); err != nil {
			t.Errorf("%s está na lista e não tem arquivo", file)
		}
	}
	// O texto da GPL acompanha as imagens dela.
	listed["library/wesnoth/COPYING.txt"] = true
	for _, folder := range []string{"library", "grounds"} {
		err := fs.WalkDir(os.DirFS(static), folder, func(name string, file fs.DirEntry, err error) error {
			if err == nil && !file.IsDir() && !listed[name] {
				t.Errorf("%s está na pasta e nenhuma lista o oferece", name)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
