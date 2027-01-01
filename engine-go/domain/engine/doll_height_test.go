package engine

import (
	"math"
	"testing"
)

// As faixas são decisão da mesa: o livro dá o espaço de cada tamanho (p107), e não a altura.
func TestTheDollHeightStaysInTheRangeOfItsSize(t *testing.T) {
	for _, c := range []struct {
		size             string
		position, metres float64
	}{
		{"Minúsculo", 0, 0.45}, {"Pequeno", 1, 1.3}, {"Médio", 0.5, 1.7}, {"medio", 0.5, 1.7},
		{"Grande", 0, 2.1}, {"Enorme", 1, 6}, {"Colossal", 0.5, 9}, {"", 0.5, 1.7},
	} {
		if got := HeightRangeForSize(c.size).At(c.position); math.Abs(got-c.metres) > 1e-9 {
			t.Errorf("%q na posição %v tem %v m, e o esperado são %v m", c.size, c.position, got, c.metres)
		}
	}
}

// No mapa 2D todos encolhem na mesma proporção, e o mais alto de todos cabe no espaço dele.
func TestTheTallestDollFillsItsSpaceAndNobodyOverflows(t *testing.T) {
	tallest := 0.0
	for _, size := range SizesOfTheBook() {
		tallest = math.Max(tallest, DollScale(size, 1))
		if DollScale(size, 0) >= DollScale(size, 1) {
			t.Errorf("o %s mais alto não é maior que o mais baixo", size)
		}
	}
	if math.Abs(tallest-1) > 1e-9 {
		t.Errorf("o boneco mais alto ocupa %v do espaço dele, e tem de ocupar 1", tallest)
	}
	if ratio := DollScale("Médio", 0.5) / DollScale("Pequeno", 0.5); math.Abs(ratio-1.7/1.025) > 1e-9 {
		t.Errorf("o Médio comum é %v vezes o Pequeno, e a proporção das alturas se perdeu", ratio)
	}
}
