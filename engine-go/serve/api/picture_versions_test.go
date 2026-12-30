package api

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"net/http"
	"strings"
	"testing"

	"t20engine/infra/imaging"
)

// O PNG transparente vira WebP no servidor, e a transparência fica: é o que chega de um navegador que não escreve WebP.
func TestWhatIsNotWebPIsKeptAsWebP(t *testing.T) {
	f := newSceneFixture(t)
	var sent bytes.Buffer
	if err := png.Encode(&sent, tinted(300, color.RGBA{R: 100, A: 100})); err != nil {
		t.Fatal(err)
	}
	address := f.putsTheUploadedMap(t, f.mapSurfaces(t)["mesa"], "névoa.png", sent.String())
	served := f.requests(t, f.gm, http.MethodGet, address, "")
	if got := served.Header().Get("Content-Type"); got != "image/webp" {
		t.Fatalf("o PNG enviado se serve como %q", got)
	}
	opened, err := imaging.Open(served.Body.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if alpha := opened.RGBAAt(150, 70).A; alpha < 90 || alpha > 110 {
		t.Errorf("a transparência de 100 ficou %d", alpha)
	}
}

func TestThePictureOfTheAccountGainsSmallerVersions(t *testing.T) {
	f := newSceneFixture(t)
	address := f.putsTheUploadedMap(t, f.mapSurfaces(t)["mesa"], "estrada.webp", pictureOf(t, 1500, color.RGBA{G: 200, A: 255}))

	early := f.requests(t, f.gm, http.MethodGet, address+"?largura=256", "")
	if early.Code != http.StatusFound || early.Header().Get("Location") != address || early.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("antes de a versão existir, a resposta foi %d para %q, cache %q", early.Code, early.Header().Get("Location"), early.Header().Get("Cache-Control"))
	}
	if err := f.s.pictureVersions.MakeMissing(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{256, 1024} {
		served := f.requests(t, f.gm, http.MethodGet, fmt.Sprintf("%s?largura=%d", address, width), "")
		got, _, err := imaging.Size(served.Body.Bytes())
		if err != nil || got != width {
			t.Errorf("a versão de %d pontos veio com %d (%d, %v)", width, got, served.Code, err)
		}
		if cache := served.Header().Get("Cache-Control"); !strings.Contains(cache, "immutable") {
			t.Errorf("a versão de %d pontos se guarda com %q", width, cache)
		}
	}
	// A de 2048 seria maior que a original de 1500: quem a pede recebe a original.
	if larger := f.requests(t, f.gm, http.MethodGet, address+"?largura=2048", ""); larger.Code != http.StatusFound {
		t.Errorf("a versão maior que a original respondeu %d", larger.Code)
	}
}

// A imagem que não abre não segura a fila: a seguinte ganha as versões dela.
func TestABrokenPictureDoesNotStopTheOthers(t *testing.T) {
	f := newSceneFixture(t)
	surfaces := f.mapSurfaces(t)
	whole := pictureOf(t, 600, color.RGBA{B: 200, A: 255})
	f.putsTheUploadedMap(t, surfaces["mesa"], "cortada.webp", whole[:len(whole)-40])
	address := f.putsTheUploadedMap(t, surfaces["mesa"], "inteira.webp", whole)
	if err := f.s.pictureVersions.MakeMissing(t.Context()); err != nil {
		t.Fatal(err)
	}
	if served := f.requests(t, f.gm, http.MethodGet, address+"?largura=256", ""); served.Code != http.StatusOK {
		t.Errorf("a imagem depois da cortada ficou sem versão: %d", served.Code)
	}
}
