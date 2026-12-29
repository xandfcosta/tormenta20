package sheet

import (
	"fmt"

	"t20engine/domain/engine"
)

// OS FATOS DO TREINAMENTO (p277): o benefício recebido, o desfeito, e o treino perdido. Subir o nível na classe do treino
// não tem fato próprio: o `ClassLevelSet` o encerra, e a escolha treinada continua na ficha, já no nível dela. Na mesa em que
// ele não acaba ao subir, o `TrainingCarried` vem logo depois e abre o do nível seguinte.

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
	// O que veio do nível anterior se escolhe antes de treinar outro.
	training.ToChoose = max(training.ToChoose-1, 0)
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

// TrainingCarried é o treino que passou para o próximo nível, na mesa em que ele não acaba ao subir: o PV e o PM do nível
// novo já recebidos, e quantos benefícios se escolhem de novo.
type TrainingCarried struct {
	Class      string `json:"class"`
	HitPoints  bool   `json:"hitPoints,omitempty"`
	ManaPoints bool   `json:"manaPoints,omitempty"`
	ToChoose   int64  `json:"toChoose,omitempty"`
}

func (TrainingCarried) FactKind() string { return "training-carried" }

func (f TrainingCarried) applyTo(s *CharacterState) error {
	s.Training = &engine.Training{ClassName: f.Class, HitPoints: f.HitPoints, ManaPoints: f.ManaPoints, ToChoose: f.ToChoose}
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
