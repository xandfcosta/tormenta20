package engine

// HeightRange é do mais baixo ao mais alto de um tamanho, em metros. Nenhuma regra a lê: ela só dá escala ao desenho do boneco.
type HeightRange struct{ Shortest, Tallest float64 }

// HeightRangeForSize é a faixa de altura de um tamanho. São decisão da mesa: a Tab. 1-21 (p107) dá o espaço de cada um, e não a
// altura. Sem tamanho, vale o Médio.
//
//	HeightRangeForSize("Grande") // → {2.1, 3.9}
func HeightRangeForSize(size string) HeightRange {
	switch normalizeSizeKey(size) {
	case "minusculo":
		return HeightRange{0.45, 0.75}
	case "pequeno":
		return HeightRange{0.75, 1.3}
	case "grande":
		return HeightRange{2.1, 3.9}
	case "enorme":
		return HeightRange{3.9, 6}
	case "colossal":
		return HeightRange{6, 12}
	default:
		return HeightRange{1.3, 2.1}
	}
}

// At é a altura em metros de quem está na posição `position` da faixa, de 0 a 1.
func (r HeightRange) At(position float64) float64 {
	return r.Shortest + (r.Tallest-r.Shortest)*position
}

// metresPerSquare é o lado de um quadrado do mapa.
const metresPerSquare = 1.5

// tallestPerSpace é quantas vezes o próprio espaço tem de altura o boneco mais alto de todos, o Médio de 2,1 m.
const tallestPerSpace = 2.1 / metresPerSquare

// DollScale é quanto da altura do espaço dele o boneco ocupa no mapa 2D. Todos encolhem na mesma proporção, para o mais alto de
// todos caber no que é seu.
//
//	DollScale("Médio", 1) // → 1
func DollScale(size string, position float64) float64 {
	space := float64(FootprintForSize(size)) * metresPerSquare
	return HeightRangeForSize(size).At(position) / space / tallestPerSpace
}
