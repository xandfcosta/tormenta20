package convention

import (
	"os"
	"path/filepath"
	"testing"

	"t20engine/domain/board"
	"t20engine/domain/library"
)

// A lista das silhuetas e a dos chãos montam o endereço pelo id, e o nome sem arquivo só apareceria como peça vazia no mapa. A
// volta também se confere: o arquivo que ninguém lista é peso dentro do binário.
func TestEveryReadyPictureHasItsFile(t *testing.T) {
	t.Parallel()
	static := filepath.Join("..", "serve", "web", "assets", "static")
	listed := map[string]bool{}
	for _, entry := range library.Entries {
		listed[entry.File()] = true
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
	for _, folder := range []string{"library", "grounds"} {
		files, err := os.ReadDir(filepath.Join(static, folder))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if name := folder + "/" + file.Name(); !listed[name] {
				t.Errorf("%s está na pasta e nenhuma lista o oferece", name)
			}
		}
	}
}
