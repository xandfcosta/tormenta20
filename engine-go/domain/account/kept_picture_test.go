package account

import (
	"strings"
	"testing"
)

func TestThePictureIsNamedAfterItsFile(t *testing.T) {
	for file, want := range map[string]string{
		"casa-do-moinho.png": "casa-do-moinho", "Torre v1.2.webp": "Torre v1.2", " ": "Imagem", ".png": ".png",
		strings.Repeat("ç", 80) + ".jpg": strings.Repeat("ç", longestPictureName),
	} {
		if got := PictureName(file); got != want {
			t.Errorf("PictureName(%q) = %q, e o esperado é %q", file, got, want)
		}
	}
}
