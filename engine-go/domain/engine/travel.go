package engine

import (
	"fmt"
	"math"
)

// A VIAGEM (Cap 6, p270): quanto o grupo anda por hora e por dia, e quanto tempo leva um caminho.
//
// O deslocamento é o do membro mais lento, e quem diz qual é ele é o mestre. Terreno, clima e marcha forçada mudam a
// conta e ficam de fora: aqui é a tabela do livro, e não a viagem inteira.

const (
	// kmPerHourByMetre: a nota da Tabela 6-4 manda multiplicar o deslocamento, em metros, por 0,5 km.
	kmPerHourByMetre = 0.5
	// travelHoursPerDay são as horas de caminhada que fazem um dia de viagem, pela mesma nota.
	travelHoursPerDay = 8
	minutesPerHour    = 60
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

// TravelTime é a duração de um caminho em dias DE VIAGEM, de oito horas, e o resto do último dia.
type TravelTime struct {
	Days, Hours, Minutes int
}

// TimeToTravel é quanto leva o caminho, arredondado ao minuto.
//
//	engine.TimeToTravel(9, 60) // 1 dia, 5 horas e 20 minutos
func TimeToTravel(speedMetres, distanceKm float64) (TravelTime, error) {
	if speedMetres <= 0 || distanceKm <= 0 {
		return TravelTime{}, fmt.Errorf("a viagem precisa de deslocamento e distância maiores que 0, vieram %gm e %gkm", speedMetres, distanceKm)
	}
	minutes := int(math.Round(distanceKm / TravelPaceAt(speedMetres).KmPerHour * minutesPerHour))
	const minutesPerDay = travelHoursPerDay * minutesPerHour
	return TravelTime{
		Days:    minutes / minutesPerDay,
		Hours:   minutes % minutesPerDay / minutesPerHour,
		Minutes: minutes % minutesPerHour,
	}, nil
}
