package sheet

import (
	"fmt"

	"t20engine/domain/engine"
)

// OS FATOS DO TREINAMENTO (p277): o benefício recebido, o desfeito, e o treino perdido. Subir o nível na classe do treino
// não tem fato próprio: o `ClassLevelSet` o encerra, e a escolha treinada continua na ficha, já no nível dela.

// Os benefícios que um treino dá, um de cada vez.
const (
	TrainedHitPoints  = "hit-points"
	TrainedManaPoints = "mana-points"
	TrainedAbility    = "ability"
	TrainedExpertises = "expertises"
)

// TrainingReceived é o benefício do próximo nível que o personagem recebeu antes. Added são as escolhas do poder
// treinado, já no nível seguinte ao da ficha.
type TrainingReceived struct {
	Class   string           `json:"class"`
	Benefit string           `json:"benefit"`
	Ability string           `json:"ability,omitempty"`
	Added   []LevelChoiceRow `json:"added,omitempty"`
}

func (TrainingReceived) FactKind() string { return "training-received" }

func (f TrainingReceived) applyTo(s *CharacterState) error {
	training := engine.Training{ClassName: f.Class}
	if s.Training != nil {
		training = *s.Training
	}
	if err := markTrained(&training, f.Benefit, true, f.Ability); err != nil {
		return err
	}
	s.Training = &training
	s.changeLevelChoices(nil, f.Added)
	return nil
}

// TrainingUndone é o benefício treinado que se desfez, com as escolhas dele.
type TrainingUndone struct {
	Benefit    string  `json:"benefit"`
	RemovedIDs []int64 `json:"removedIds,omitempty"`
}

func (TrainingUndone) FactKind() string { return "training-undone" }

func (f TrainingUndone) applyTo(s *CharacterState) error {
	if s.Training == nil {
		return fmt.Errorf("a ficha refeita %d não tem treino para desfazer", s.ID)
	}
	training := *s.Training
	if err := markTrained(&training, f.Benefit, false, ""); err != nil {
		return err
	}
	s.Training = &training
	if training == (engine.Training{ClassName: training.ClassName}) {
		s.Training = nil
	}
	s.changeLevelChoices(f.RemovedIDs, nil)
	return nil
}

// TrainingLost é o treino inteiro perdido, com as escolhas dele: o nível mudou por outro caminho que não o dele.
type TrainingLost struct {
	RemovedIDs []int64 `json:"removedIds,omitempty"`
}

func (TrainingLost) FactKind() string { return "training-lost" }

func (f TrainingLost) applyTo(s *CharacterState) error {
	s.Training = nil
	s.changeLevelChoices(f.RemovedIDs, nil)
	return nil
}

func markTrained(training *engine.Training, benefit string, received bool, ability string) error {
	switch benefit {
	case TrainedHitPoints:
		training.HitPoints = received
	case TrainedManaPoints:
		training.ManaPoints = received
	case TrainedExpertises:
		training.Expertises = received
	case TrainedAbility:
		training.Ability = ability
	default:
		return fmt.Errorf("o treino não dá %q: ele dá %s, %s, %s ou %s", benefit,
			TrainedHitPoints, TrainedManaPoints, TrainedAbility, TrainedExpertises)
	}
	return nil
}

func (f TrainingReceived) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.Added = mintedLevelRows(f.Added, mint)
	return f
}

func (f TrainingUndone) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.RemovedIDs = mintedLevelIDs(f.RemovedIDs, mint)
	return f
}

func (f TrainingLost) withIDs(mint func(MintedKind, int64) int64) characterFact {
	f.RemovedIDs = mintedLevelIDs(f.RemovedIDs, mint)
	return f
}
