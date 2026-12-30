package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// halves tem a metade esquerda vermelha e a direita transparente.
func halves(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width / 2 {
			img.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	return img
}

func TestTheShrunkPictureKeepsTheShapeAndTheTransparency(t *testing.T) {
	for _, width := range []int{256, 100, 33} {
		written, err := WebP(Shrink(halves(1000, 500), width))
		if err != nil {
			t.Fatal(err)
		}
		shrunk, err := Open(written)
		if err != nil {
			t.Fatal(err)
		}
		if size := shrunk.Bounds().Size(); size.X != width || size.Y != (width+1)/2 {
			t.Errorf("encolhida para %d, a imagem ficou %v", width, size)
		}
		left, right := shrunk.RGBAAt(width/8, 5), shrunk.RGBAAt(width-width/8, 5)
		if left.R < 220 || left.A != 255 || right.A != 0 {
			t.Errorf("em %d pontos, a metade cheia ficou %v e a transparente %v", width, left, right)
		}
	}
}

// Uma linha de um ponto só continua à vista no mapa encolhido, mais fraca.
func TestAThinLineSurvivesTheShrink(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1000, 10))
	for y := range 10 {
		img.SetRGBA(503, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	}
	shrunk := Shrink(img, 100)
	if got := shrunk.RGBAAt(50, 0).A; got < 20 || got > 30 {
		t.Errorf("a linha ficou com %d de 255, e um décimo dela é 26", got)
	}
}

func TestWhatDoesNotOpenIsRefused(t *testing.T) {
	var written bytes.Buffer
	if err := png.Encode(&written, halves(30, 20)); err != nil {
		t.Fatal(err)
	}
	if width, height, err := Size(written.Bytes()); err != nil || width != 30 || height != 20 {
		t.Errorf("o PNG de 30 por 20 leu %d por %d, %v", width, height, err)
	}
	if _, _, err := Size([]byte("\xff\xd8\xff\xe0resto")); err == nil {
		t.Error("bytes que só começam como JPEG passaram por imagem")
	}
}
