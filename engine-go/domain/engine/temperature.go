package engine

const temperatureBaseDC = 15

// TemperatureDC é a CD de Fortitude do calor e do frio (p267), que sobe 1 por teste já feito.
//
//	engine.TemperatureDC(3) // 18
func TemperatureDC(previousTests int) int { return temperatureBaseDC + previousTests }
