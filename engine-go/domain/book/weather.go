package book

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// Weather é um clima da p267.
type Weather = transcript.Weather

// WeatherAt é o clima `id` inteiro, com os efeitos do clima que ele traz junto já somados: os do outro vêm antes, e os
// dele por último.
//
//	storm, ok := book.WeatherAt("tempestade") // Percepção −10, e os −5 à distância do vendaval
func WeatherAt(id string) (Weather, bool) {
	for _, w := range transcript.GMTables.Weathers {
		if w.ID != id {
			continue
		}
		carried, ok := WeatherAt(w.Like)
		if !ok {
			return w, true
		}
		w.Perception += carried.Perception
		w.RangedAttack += carried.RangedAttack
		w.NoRangedAttack = w.NoRangedAttack || carried.NoRangedAttack
		w.Effects = slices.Concat(carried.Effects, w.Effects)
		return w, true
	}
	return Weather{}, false
}
