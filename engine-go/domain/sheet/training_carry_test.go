package sheet

import (
	"testing"

	"t20engine/domain/engine"
)

// A VARIANTE DO TREINAMENTO (p277), com o mestre tendo desligado a regra de que o treino acaba ao subir: cada benefício passa
// para o próximo nível, e quem junta quatro sobe na hora.

// keepsTraining é o personagem numa mesa onde o treino não acaba ao subir.
func keepsTraining(t *testing.T, classes ...string) *Decision {
	t.Helper()
	d := trainee(t, classes...)
	d.campaign.Ignored = engine.IgnoredRules{TrainingEnds: true}
	return d
}

func TestTheHitAndManaPointsTrainedFollowToTheNextLevel(t *testing.T) {
	d, plain := keepsTraining(t, warriorAt(5)...), trainee(t, warriorAt(6)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedManaPoints})
	after := levelUp(t, d, "Guerreiro", 1)
	if want := (engine.Training{ClassName: "Guerreiro", HitPoints: true, ManaPoints: true}); after.Training == nil || *after.Training != want {
		t.Fatalf("o treino para o nível 7 ficou %+v, e devia ser %+v", after.Training, want)
	}
	// Guerreiro: 5 PV + 3 de Constituição, e 3 PM, por nível (p65).
	six := sheetNow(t, plain).Pools()
	if got := after.Pools(); got.HpMax != six.HpMax+8 || got.MpMax != six.MpMax+3 {
		t.Errorf("os poços são %+v, e deviam ser os do nível 6 (%+v) com 8 PV e 3 PM do 7", got, six)
	}
}

// A habilidade do 7 é outra, e o 7 é ímpar e não dá o +1 em perícias: os dois treinos se escolhem de novo.
func TestTheAbilityAndTheExpertisesAreChosenAgain(t *testing.T) {
	d := keepsTraining(t, warriorAt(5)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "vitalidade"})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedExpertises})
	after := levelUp(t, d, "Guerreiro", 1)
	if want := (engine.Training{ClassName: "Guerreiro", ToChoose: 2}); after.Training == nil || *after.Training != want {
		t.Fatalf("o treino para o nível 7 ficou %+v, e devia ter dois a escolher", after.Training)
	}
	if !OwnsPower(after, "vitalidade") {
		t.Error("o poder treinado para o 6 saiu da ficha ao chegar ao 6")
	}
	refuses(t, d.ReceiveTraining(TrainingAsk{Class: "Guerreiro", Benefit: TrainedExpertises}), "ímpar")
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	if got := sheetNow(t, d).Training; got.ToChoose != 1 || !got.HitPoints {
		t.Errorf("escolher um dos dois deixou %+v", got)
	}
}

func TestTheFourthBenefitRaisesTheLevelAndEndsTheTraining(t *testing.T) {
	d := keepsTraining(t, warriorAt(5)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedManaPoints})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedExpertises})
	if !NextBenefitRaisesTheLevel(sheetNow(t, d)) {
		t.Error("com três benefícios, a ficha não avisa que o próximo sobe o nível")
	}
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "vitalidade"})
	after := sheetNow(t, d)
	if after.Level != 6 || after.Training != nil || !OwnsPower(after, "vitalidade") {
		t.Errorf("o quarto benefício deixou nível %d, treino %+v e poderes %s", after.Level, after.Training, after.ClassPowers)
	}
	if want := sheetNow(t, trainee(t, warriorAt(6)...)).Pools(); after.Pools().MpMax != want.MpMax {
		t.Errorf("os PM são %d, e os do nível 6 são %d", after.Pools().MpMax, want.MpMax)
	}
}

// O que veio de antes e ainda não se escolheu já conta: escolhê-lo não é um treino a mais.
func TestChoosingWhatCameFromBeforeIsNotTheFourthBenefit(t *testing.T) {
	d := keepsTraining(t, warriorAt(5)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedManaPoints})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedExpertises})
	if after := levelUp(t, d, "Guerreiro", 1); after.Training.ToChoose != 1 || NextBenefitRaisesTheLevel(after) {
		t.Fatalf("no nível 6, o treino é %+v", after.Training)
	}
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "vitalidade"})
	if after := sheetNow(t, d); after.Level != 6 {
		t.Errorf("escolher a habilidade que veio de antes levou ao nível %d", after.Level)
	}
	// O 8 é par: com os três, o +1 em perícias é o quarto.
	levelUp(t, d, "Guerreiro", 1)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "ataque-poderoso"})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedExpertises})
	if after := sheetNow(t, d); after.Level != 8 || after.Training != nil {
		t.Errorf("o quarto benefício no nível 7 deixou nível %d e treino %+v", after.Level, after.Training)
	}
}

func TestTheCarriedTrainingEndsWhereThereIsNoNextLevel(t *testing.T) {
	last := keepsTraining(t, warriorAt(19)...)
	trains(t, last, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	if after := levelUp(t, last, "Guerreiro", 1); after.Training != nil {
		t.Errorf("no 20º nível sobrou o treino %+v", after.Training)
	}
	other := keepsTraining(t, "Guerreiro", "Guerreiro", "Bardo")
	trains(t, other, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	if after := levelUp(t, other, "Bardo", 1); after.Training != nil {
		t.Errorf("subir em outra classe manteve o treino %+v", after.Training)
	}
}
