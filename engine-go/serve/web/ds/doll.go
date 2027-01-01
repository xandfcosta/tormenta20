package ds

import (
	"fmt"
	"math"
)

// DollStage é o palco onde se acerta a altura do boneco (ver GLOSSARY), ao lado de uma pessoa comum.
type DollStage struct {
	// Shortest e Tallest são o mais baixo e o mais alto que a peça pode ser, em metros.
	Shortest, Tallest float64
	// TallestOnMap é quanto da altura da casa o mais alto ocupa no mapa.
	TallestOnMap float64
	// HeightSignal é o sinal da posição na faixa, de 0 a 1.
	HeightSignal string
}

// commonPerson é a altura da pessoa desenhada ao lado, em metros.
const commonPerson = 1.7

// measures são as alturas da faixa para a folha, em metros. O palco acomoda o mais alto do tamanho, e a pessoa quando ele é menor
// do que ela.
func (d DollStage) measures() string {
	return fmt.Sprintf("--shortest:%v;--tallest:%v;--person:%v;--stage:%.3f;--map:%.4f;",
		d.Shortest, d.Tallest, commonPerson, 1.16*math.Max(d.Tallest, commonPerson), d.TallestOnMap/d.Tallest)
}

// heightNow escreve na folha a altura de agora, em metros.
func (d DollStage) heightNow() string {
	return fmt.Sprintf("`--height:${%v + %.4f * $%s}`", d.Shortest, d.Tallest-d.Shortest, d.HeightSignal)
}

// heightWords diz a posição a quem não vê o palco.
func (d DollStage) heightWords() string {
	return fmt.Sprintf("$%[1]s < 0.25 ? 'Baixo' : $%[1]s > 0.75 ? 'Alto' : 'Comum'", d.HeightSignal)
}
