// Package imaging abre, encolhe e escreve imagens. É a única porta para a biblioteca de WebP: a padrão do Go não lê nem
// escreve o formato.
package imaging

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	// Os formatos que o `Open` lê, além do WebP.
	_ "image/jpeg"
	_ "image/png"
	"math"

	"github.com/gen2brain/webp"
)

// webpQuality é a da ilha que reduz no navegador (`lib/picture-upload.ts`).
const webpQuality = 85

// Size é o tamanho da imagem, lido só do cabeçalho: abrir uma que diz ter um milhão de pontos de lado ocuparia a memória
// inteira.
func Size(content []byte) (width, height int, err error) {
	header, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return 0, 0, fmt.Errorf("ler o cabeçalho de uma imagem de %d bytes: %w", len(content), err)
	}
	return header.Width, header.Height, nil
}

// Open abre a imagem com a transparência dela. Confira o `Size` antes.
func Open(content []byte) (*image.RGBA, error) {
	opened, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("abrir uma imagem de %d bytes: %w", len(content), err)
	}
	drawn := image.NewRGBA(image.Rect(0, 0, opened.Bounds().Dx(), opened.Bounds().Dy()))
	draw.Draw(drawn, drawn.Bounds(), opened, opened.Bounds().Min, draw.Src)
	return drawn, nil
}

// WebP escreve a imagem.
func WebP(img image.Image) ([]byte, error) {
	var written bytes.Buffer
	if err := webp.Encode(&written, img, webp.Options{Quality: webpQuality, Method: webp.DefaultMethod}); err != nil {
		return nil, fmt.Errorf("escrever em WebP uma imagem de %v: %w", img.Bounds().Size(), err)
	}
	return written.Bytes(), nil
}

// Shrink é a imagem com `width` pontos de largura, na mesma proporção. Cada ponto novo é a média da área que ele cobre:
// pegar só o ponto do meio faria sumir as linhas finas de um mapa.
//
//	small := imaging.Shrink(img, 256)
func Shrink(img *image.RGBA, width int) *image.RGBA {
	size := img.Bounds().Size()
	height := max(1, int(math.Round(float64(size.Y)*float64(width)/float64(size.X))))
	shrunk := image.NewRGBA(image.Rect(0, 0, width, height))
	columns, rows := coveredBy(size.X, width), coveredBy(size.Y, height)
	for y, row := range rows {
		for x, column := range columns {
			at := shrunk.PixOffset(x, y)
			averageInto(shrunk.Pix[at:at+4], img, column, row)
		}
	}
	return shrunk
}

// span são os pontos do original que um ponto novo cobre num eixo, e o quanto de cada um: a soma dos pesos é 1.
type span struct {
	from    int
	weights []float32
}

func coveredBy(original, reduced int) []span {
	step := float64(original) / float64(reduced)
	spans := make([]span, reduced)
	for i := range spans {
		start, end := float64(i)*step, math.Min(float64(i+1)*step, float64(original))
		from := int(start)
		weights := make([]float32, 0, int(step)+2)
		for at := from; float64(at) < end; at++ {
			weights = append(weights, float32((math.Min(end, float64(at+1))-math.Max(start, float64(at)))/step))
		}
		spans[i] = span{from: from, weights: weights}
	}
	return spans
}

// averageInto soma com as cores já multiplicadas pela transparência, que é como o `image.RGBA` as guarda: o ponto
// transparente não escurece o vizinho.
func averageInto(pixel []uint8, img *image.RGBA, column, row span) {
	var sum [4]float32
	for down, rowWeight := range row.weights {
		at := img.PixOffset(column.from, row.from+down)
		for _, columnWeight := range column.weights {
			for channel := range sum {
				sum[channel] += float32(img.Pix[at+channel]) * rowWeight * columnWeight
			}
			at += 4
		}
	}
	for channel := range sum {
		pixel[channel] = uint8(min(255, sum[channel]+0.5))
	}
}
