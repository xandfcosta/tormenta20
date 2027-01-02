package engine

import (
	"fmt"
	"math"
)

// A VIAGEM (Cap 6, p270): quanto o grupo anda por hora e por dia, e quanto tempo leva um caminho.
//
// O deslocamento é o do membro mais lento, e quem diz qual é ele é o mestre. É ele também quem diz se o terreno e o clima
// pesam: um teste de Sobrevivência pode anular as reduções.

const (
	// kmPerHourByMetre: a nota da Tabela 6-4 manda multiplicar o deslocamento, em metros, por 0,5 km.
	kmPerHourByMetre = 0.5
	// travelHoursPerDay são as horas de caminhada que fazem um dia de viagem, pela mesma nota.
	travelHoursPerDay = 8
	minutesPerHour    = 60
	// forcedMarchBaseDC é a CD de Fortitude da primeira hora de marcha forçada.
	forcedMarchBaseDC = 15
)

// TravelPace é uma linha da Tabela 6-4.
type TravelPace struct {
	KmPerHour float64
	KmPerDay  float64
}

// TravelPaceAt é quanto se anda com um deslocamento em METROS, que é como a tabela e a ficha o escrevem.
//
//	engine.TravelPaceAt(9) // 4,5 km por hora, 36 km por dia
func TravelPaceAt(speedMetres float64) TravelPace {
	perHour := speedMetres * kmPerHourByMetre
	return TravelPace{KmPerHour: perHour, KmPerDay: perHour * travelHoursPerDay}
}

// TravelConditions é o que tira a viagem do terreno aberto, do clima bom e do passo normal, que são os da tabela.
type TravelConditions struct {
	DifficultTerrain bool
	BadWeather       bool
	ForcedMarch      bool
}

// Under é a distância nessas condições: o terreno difícil e o clima ruim a cortam pela metade, cada um, e a marcha
// forçada a dobra.
//
//	engine.TravelPaceAt(9).Under(engine.TravelConditions{BadWeather: true}) // 2,25 km por hora, 18 km por dia
func (p TravelPace) Under(c TravelConditions) TravelPace {
	factor := 1.0
	if c.DifficultTerrain {
		factor /= 2
	}
	if c.BadWeather {
		factor /= 2
	}
	if c.ForcedMarch {
		factor *= 2
	}
	return TravelPace{KmPerHour: p.KmPerHour * factor, KmPerDay: p.KmPerDay * factor}
}

// ForcedMarchDC é a CD de Fortitude da hora `hour` de marcha, que sobe 1 por teste já feito.
//
//	engine.ForcedMarchDC(1) // 15
func ForcedMarchDC(hour int) int { return forcedMarchBaseDC + hour - 1 }

// ForcedMarchHours são as horas de marcha do PRIMEIRO dia, com um teste em cada uma; a que fica pela metade não conta.
// Se a CD recomeça no dia seguinte, o livro não diz.
func (t TravelTime) ForcedMarchHours() int {
	if t.Days > 0 {
		return travelHoursPerDay
	}
	return t.Hours
}

// TravelTime é a duração de um caminho em dias DE VIAGEM, de oito horas, e o resto do último dia.
type TravelTime struct {
	Days, Hours, Minutes int
}

// TimeToTravel é quanto leva o caminho, arredondado ao minuto.
//
//	engine.TimeToTravel(engine.TravelPaceAt(9), 60) // 1 dia, 5 horas e 20 minutos
func TimeToTravel(pace TravelPace, distanceKm float64) (TravelTime, error) {
	if pace.KmPerHour <= 0 || distanceKm <= 0 {
		return TravelTime{}, fmt.Errorf("a viagem precisa de velocidade e distância maiores que 0, vieram %gkm por hora e %gkm", pace.KmPerHour, distanceKm)
	}
	minutes := int(math.Round(distanceKm / pace.KmPerHour * minutesPerHour))
	const minutesPerDay = travelHoursPerDay * minutesPerHour
	return TravelTime{
		Days:    minutes / minutesPerDay,
		Hours:   minutes % minutesPerDay / minutesPerHour,
		Minutes: minutes % minutesPerHour,
	}, nil
}
