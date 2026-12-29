package sheet

// O TREINO QUE NÃO ACABA AO SUBIR (p277, a variante "de acordo com o mestre"). Subir na classe do treino dá, no lugar de cada
// benefício que se tinha, um do nível seguinte, e quem junta quatro perde todos e sobe na hora.

// trainingsToLevelUp são os benefícios que, juntos, sobem o nível. O próximo nível ímpar só dá três, e ninguém chega lá.
const trainingsToLevelUp = 4

// trainingCarriedBy é o treino que passa para o próximo nível de quem sobe a partir de `dto`. É nulo quando a mesa o encerra,
// e no 20º nível, que não tem próximo.
func trainingCarriedBy(dto CharacterDTO) *TrainingCarried {
	if !TrainingCarriesOver(dto) {
		return nil
	}
	training := dto.Training
	carried := &TrainingCarried{
		Class: training.ClassName, HitPoints: training.HitPoints, ManaPoints: training.ManaPoints, ToChoose: training.ToChoose,
	}
	// A habilidade do nível seguinte é outra, e o +1 em perícias não existe nele, que é ímpar.
	if training.Ability != "" {
		carried.ToChoose++
	}
	if training.Expertises {
		carried.ToChoose++
	}
	return carried
}

// TrainingCarriesOver diz que subir na classe do treino leva os benefícios para o nível seguinte.
func TrainingCarriesOver(dto CharacterDTO) bool {
	return dto.IgnoredRules.TrainingEnds && dto.Training != nil && nextLevelOf(dto) < maxCharacterLevel
}

// NextBenefitRaisesTheLevel diz que a ficha tem três benefícios, e que o próximo a sobe de nível. O que ainda se escolhe veio
// de antes e já conta: escolhê-lo não é treinar mais um.
func NextBenefitRaisesTheLevel(dto CharacterDTO) bool {
	return dto.IgnoredRules.TrainingEnds && dto.Training != nil && dto.Training.ToChoose == 0 &&
		len(TrainedBenefitsOf(dto)) == trainingsToLevelUp-1
}
