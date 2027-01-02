package engine

import "testing"

// A Tabela 6-4 (p270), escrita à mão: o que o livro imprime por hora e por dia em cada deslocamento.
func TestTheTravelPaceIsTheOneTheBookPrints(t *testing.T) {
	for speed, want := range map[float64]TravelPace{
		4.5: {KmPerHour: 2.25, KmPerDay: 18},
		6:   {KmPerHour: 3, KmPerDay: 24},
		7.5: {KmPerHour: 3.75, KmPerDay: 30},
		9:   {KmPerHour: 4.5, KmPerDay: 36},
		12:  {KmPerHour: 6, KmPerDay: 48},
	} {
		if got := TravelPaceAt(speed); got != want {
			t.Errorf("deslocamento %gm: %+v, e o livro imprime %+v", speed, got, want)
		}
	}
}

// Um dia de viagem são 8 horas andando (p270), e o que sobra dele sai em horas e minutos.
func TestTheTripIsCountedInDaysOfEightHours(t *testing.T) {
	for _, c := range []struct {
		speed, distance float64
		want            TravelTime
	}{
		{9, 36, TravelTime{Days: 1}},
		{9, 60, TravelTime{Days: 1, Hours: 5, Minutes: 20}},
		{6, 1, TravelTime{Minutes: 20}},
		{12, 47.9, TravelTime{Hours: 7, Minutes: 59}},
		// 35,999 km a 4,5 km por hora arredonda para as 8 horas inteiras, que são um dia e não "8 h".
		{9, 35.999, TravelTime{Days: 1}},
	} {
		got, err := TimeToTravel(TravelPaceAt(c.speed), c.distance)
		if err != nil {
			t.Fatalf("%gkm a %gm: %v", c.distance, c.speed, err)
		}
		if got != c.want {
			t.Errorf("%gkm a %gm: %+v, quero %+v", c.distance, c.speed, got, c.want)
		}
	}
}

func TestATripWithoutSpeedOrDistanceIsRefused(t *testing.T) {
	for _, c := range [][2]float64{{0, 10}, {-9, 10}, {9, 0}, {9, -1}} {
		if got, err := TimeToTravel(TravelPaceAt(c[0]), c[1]); err == nil {
			t.Errorf("deslocamento %g e distância %g deram %+v, e não há viagem", c[0], c[1], got)
		}
	}
}

// Terreno difícil e clima ruim cortam a distância pela metade cada um e se acumulam, e a marcha forçada dobra a distância
// por hora (p270). O dia continua com oito horas, e por isso muda junto.
func TestTheGroundTheWeatherAndTheMarchChangeTheDistance(t *testing.T) {
	for _, c := range []struct {
		conditions TravelConditions
		want       TravelPace
	}{
		{TravelConditions{}, TravelPace{4.5, 36}},
		{TravelConditions{DifficultTerrain: true}, TravelPace{2.25, 18}},
		{TravelConditions{BadWeather: true}, TravelPace{2.25, 18}},
		{TravelConditions{DifficultTerrain: true, BadWeather: true}, TravelPace{1.125, 9}},
		{TravelConditions{ForcedMarch: true}, TravelPace{9, 72}},
		{TravelConditions{DifficultTerrain: true, BadWeather: true, ForcedMarch: true}, TravelPace{2.25, 18}},
	} {
		if got := TravelPaceAt(9).Under(c.conditions); got != c.want {
			t.Errorf("9 m com %+v: %+v, quero %+v", c.conditions, got, c.want)
		}
	}
}

// A CD da marcha é 15, e sobe 1 por teste já feito (p270).
func TestTheForcedMarchGetsHarderEveryHour(t *testing.T) {
	for hour, want := range map[int]int{1: 15, 2: 16, 8: 22} {
		if got := ForcedMarchDC(hour); got != want {
			t.Errorf("hora %d: CD %d, quero %d", hour, got, want)
		}
	}
}
