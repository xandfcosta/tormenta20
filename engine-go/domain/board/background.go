package board

import (
	"fmt"
	"math"
)

// O MAPA DE FUNDO: a imagem que o mestre põe debaixo da grade (ver GLOSSARY). Ele é desenho e não regra: não pinta
// terreno, não ocupa casa e não entra em conta nenhuma.

const (
	// newMapWidth é a largura em que o mapa nasce, em casas: cabe ao lado do cartão de encaixar, com o canto que o estica à
	// vista.
	newMapWidth = 16
	// newMapLines é a força das linhas da grade sobre um mapa recém-posto, em porcentagem.
	newMapLines = 60
	// MapWidthLimit é a maior largura de um mapa, em casas. Como o `boardCoordLimit`, é guarda contra lixo.
	MapWidthLimit = 500
)

// MapFit é o encaixe do mapa na grade: o canto superior esquerdo e a largura, em casas e com fração, porque a grade
// desenhada na imagem raramente começa na borda dela. A altura não está aqui: é a proporção da imagem que a dá.
type MapFit struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Width float64 `json:"width"`
	// Lines é a força das linhas da grade sobre o mapa, de 0 a 100. Zero é para o mapa que já traz a grade desenhada.
	Lines int `json:"lines"`
}

// MapBackground é o mapa posto: a imagem e o encaixe.
type MapBackground struct {
	PictureID string `json:"pictureId"`
	MapFit
}

// PutMapBackground põe o mapa com o canto superior esquerdo na casa (x, y), no lugar do que houver.
//
//	PutMapBackground(b, pictureID, 0, 0)
func PutMapBackground(b *BoardState, pictureID string, x, y int) {
	lines := newMapLines
	if b.Background != nil {
		lines = b.Background.Lines
	}
	b.Background = &MapBackground{
		PictureID: pictureID,
		MapFit:    MapFit{X: float64(x), Y: float64(y), Width: newMapWidth, Lines: lines},
	}
	b.Version++
}

// FitMapBackground encaixa o mapa na grade.
func FitMapBackground(b *BoardState, fit MapFit) error {
	if b.Background == nil {
		return fmt.Errorf("este tabuleiro não tem mapa de fundo")
	}
	if fit.Width < 1 || fit.Width > MapWidthLimit {
		return fmt.Errorf("o mapa teria %.1f casas de largura, e vai de 1 a %d", fit.Width, MapWidthLimit)
	}
	if math.Abs(fit.X) > boardCoordLimit || math.Abs(fit.Y) > boardCoordLimit {
		return fmt.Errorf("o mapa em (%.0f,%.0f) está além do limite de %d casas", fit.X, fit.Y, boardCoordLimit)
	}
	if fit.Lines < 0 || fit.Lines > 100 {
		return fmt.Errorf("a força das linhas é %d, e vai de 0 a 100", fit.Lines)
	}
	fit.X, fit.Y, fit.Width = roundedFit(fit.X), roundedFit(fit.Y), roundedFit(fit.Width)
	b.Background = &MapBackground{PictureID: b.Background.PictureID, MapFit: fit}
	b.Version++
	return nil
}

// roundedFit corta a poeira do arrasto: um centésimo de casa é menos que um pixel em qualquer zoom.
func roundedFit(squares float64) float64 { return math.Round(squares*100) / 100 }

// RemoveMapBackground tira o mapa, e o chão do lugar volta a aparecer.
func RemoveMapBackground(b *BoardState) {
	if b.Background == nil {
		return
	}
	b.Background = nil
	b.Version++
}
