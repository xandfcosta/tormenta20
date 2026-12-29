package sheet

import (
	"slices"
	"strings"
	"testing"

	"t20engine/domain/book"
)

// trainee é a decisão sobre um personagem com estes níveis, na ordem em que foram pegos, já situado.
func trainee(t *testing.T, classes ...string) *Decision {
	t.Helper()
	state := &CharacterState{CharacterRecord: CharacterRecord{
		ID: 7, Name: "Kael", Level: int64(len(classes)), Attributes: AttributesSet{Strength: 4, Constitution: 3, Charisma: 2},
		OriginChoices: "[]", ClassChoices: "{}", Proficiencies: "[]", RaceAbilityChoices: "[]", RaceAttributeChoices: "{}",
		SecondaryRaceChoices: "[]", Size: "Médio",
	}, Expertises: []TrainedExpertise{{ID: 1, Name: "Atletismo", Attribute: "strength"}}}
	for i, class := range classes {
		state.LevelChoices = append(state.LevelChoices, LevelChoiceDTO{ID: int64(i + 1), Level: int64(i + 1), Kind: LevelKindClass, Ref: class})
	}
	d := DecideOn(state, CampaignContext{Ruleset: bookWorld(t)}, "2026-12-27T12:00:00.000Z")
	if err := d.PlaceLevelChoices(); err != nil {
		t.Fatal(err)
	}
	return d
}

func warriorAt(level int) []string {
	return slices.Repeat([]string{"Guerreiro"}, level)
}

func sheetNow(t *testing.T, d *Decision) CharacterDTO {
	t.Helper()
	dto, err := d.Sheet()
	if err != nil {
		t.Fatal(err)
	}
	return dto
}

func trains(t *testing.T, d *Decision, ask TrainingAsk) {
	t.Helper()
	if err := d.ReceiveTraining(ask); err != nil {
		t.Fatalf("treinar %+v: %v", ask, err)
	}
}

func refuses(t *testing.T, err error, phrase string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), phrase) {
		t.Errorf("a recusa devia dizer %q, e veio %v", phrase, err)
	}
}

func levelUp(t *testing.T, d *Decision, class string, step int) CharacterDTO {
	t.Helper()
	dto := sheetNow(t, d)
	if err := d.ChangeLevel(&dto, class, step); err != nil {
		t.Fatalf("mudar o nível de %s: %v", class, err)
	}
	return sheetNow(t, d)
}

func TestTheOfferIsWhatTheNextLevelGives(t *testing.T) {
	offer, err := TrainingOfferOf(sheetNow(t, trainee(t, warriorAt(5)...)), "Guerreiro")
	if err != nil {
		t.Fatal(err)
	}
	if offer.Level != 6 || offer.Difficulty != 12 || offer.HitPoints.Total != 8 || offer.ManaPoints.Total != 3 {
		t.Errorf("a oferta saiu %+v; o nível 6 tem CD 12 e dá 8 PV e 3 PM", offer)
	}
	if len(offer.Abilities) != 1 || offer.Abilities[0].Name != "Ataque Extra" || !offer.GivesPower || !offer.GivesExpertises {
		t.Errorf("o nível 6 dá o Ataque Extra, uma vaga de poder e o +1 em perícias, e saiu %+v", offer)
	}
}

func TestEachBenefitIsTrainedOnce(t *testing.T) {
	d := trainee(t, warriorAt(5)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	refuses(t, d.ReceiveTraining(TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints}), "já foi treinado")
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "class.guerreiro.ataque-extra"})
	refuses(t, d.ReceiveTraining(TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "vitalidade"}), "já foi treinado")
	if !OwnsPower(sheetNow(t, d), "class.guerreiro.ataque-extra") {
		t.Error("o Ataque Extra treinado não está entre os poderes da ficha")
	}
}

func TestTrainingRefusesWhatTheNextLevelDoesNotGive(t *testing.T) {
	odd := trainee(t, warriorAt(4)...)
	refuses(t, odd.ReceiveTraining(TrainingAsk{Class: "Guerreiro", Benefit: TrainedExpertises}), "ímpar")
	refuses(t, odd.ReceiveTraining(TrainingAsk{Class: "Bardo", Benefit: TrainedHitPoints}), "não é uma classe")
	refuses(t, odd.ReceiveTraining(TrainingAsk{Class: "Guerreiro", Benefit: "sorte"}), "o treino não dá")
	refuses(t, odd.ReceiveTraining(TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "class.guerreiro.ataque-extra"}), "automático")
	refuses(t, trainee(t, warriorAt(20)...).ReceiveTraining(TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints}), "último")
}

// O treino segue a classe do primeiro (decisão do dono).
func TestTheFirstTrainingChoosesTheClass(t *testing.T) {
	d := trainee(t, "Guerreiro", "Guerreiro", "Bardo")
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	refuses(t, d.ReceiveTraining(TrainingAsk{Class: "Bardo", Benefit: TrainedManaPoints}), "é de Guerreiro")
}

// O poder treinado sobe junto: ao chegar o nível, ele já está na vaga dele, e o treino acaba.
func TestTheTrainedPowerIsAlreadyChosenWhenTheLevelComes(t *testing.T) {
	d := trainee(t, warriorAt(5)...)
	before := sheetNow(t, d)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "vitalidade"})
	trained := sheetNow(t, d)
	if free := FreePowerSlots(trained); free != FreePowerSlots(before) {
		t.Errorf("o poder treinado gastou uma vaga de hoje: eram %d livres, e ficaram %d", FreePowerSlots(before), free)
	}
	if !OwnsPower(trained, "vitalidade") {
		t.Error("o poder treinado não está entre os poderes da ficha")
	}
	after := levelUp(t, d, "Guerreiro", 1)
	if after.Training != nil {
		t.Errorf("o nível chegou, e o treino continua: %+v", after.Training)
	}
	entry := LevelHistory(after)[0]
	names := []string{}
	for _, line := range entry.Lines {
		names = append(names, line.Name)
	}
	slices.Sort(names)
	if entry.Level != 6 || entry.Pending || !slices.Equal(names, []string{"Ataque Extra", "Vitalidade"}) {
		t.Errorf("o nível 6 saiu %+v", entry)
	}
	plain := trainee(t, warriorAt(6)...)
	dto := sheetNow(t, plain)
	if err := plain.PickClassPower("vitalidade"); err != nil {
		t.Fatal(err)
	}
	if dto = sheetNow(t, plain); dto.HpMax != after.HpMax || dto.MpMax != after.MpMax {
		t.Errorf("quem treinou chegou ao nível 6 com %d/%d, e quem não treinou, com %d/%d", after.HpMax, after.MpMax, dto.HpMax, dto.MpMax)
	}
}

// A escolha do poder vale desde o treino, com o efeito dela, e sai inteira ao desfazer.
func TestUndoingTakesWhatTheTrainedPowerGave(t *testing.T) {
	d := trainee(t, warriorAt(5)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "treinamento-em-pericia", Option: "Atletismo"})
	if !sheetNow(t, d).Expertises[0].Trained {
		t.Fatal("o Treinamento em Perícia treinado não treinou o Atletismo")
	}
	if err := d.UndoTraining(TrainedAbility); err != nil {
		t.Fatal(err)
	}
	after := sheetNow(t, d)
	if after.Expertises[0].Trained || after.Training != nil || OwnsPower(after, "treinamento-em-pericia") {
		t.Errorf("desfazer deixou o Atletismo treinado %v, o treino %+v e os poderes %s", after.Expertises[0].Trained, after.Training, after.ClassPowers)
	}
	refuses(t, d.UndoTraining(TrainedAbility), "não tem o benefício")
}

func TestAnotherWayOfChangingTheLevelLosesTheTraining(t *testing.T) {
	ways := map[string]func(*Decision){
		"subir em outra classe": func(d *Decision) { levelUp(t, d, "Bardo", 1) },
		"descer":                func(d *Decision) { levelUp(t, d, "Bardo", -1) },
		"entrar em outra classe": func(d *Decision) {
			dto := sheetNow(t, d)
			if err := d.EnterClass(&dto, "Ladino"); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, change := range ways {
		d := trainee(t, "Guerreiro", "Guerreiro", "Bardo")
		trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedHitPoints})
		trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "vitalidade"})
		change(d)
		after := sheetNow(t, d)
		if after.Training != nil || OwnsPower(after, "vitalidade") {
			t.Errorf("%s deixou o treino %+v e os poderes %s", name, after.Training, after.ClassPowers)
		}
	}
}

// A vaga de hoje continua livre depois do treino, e a escolha feita nela não vai para o próximo nível, nem o contrário.
func TestChoosingTodayDoesNotMoveTheTrainedPower(t *testing.T) {
	d := trainee(t, warriorAt(2)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: "vitalidade"})
	if err := d.PickClassPower("esquiva"); err != nil {
		t.Fatal(err)
	}
	refuses(t, d.PickClassPower("saque-rapido"), "vaga")
	levels := map[string]int64{}
	for _, row := range sheetNow(t, d).LevelChoices {
		if row.Kind == LevelKindPower {
			levels[row.Ref] = row.Level
		}
	}
	if levels["esquiva"] != 2 || levels["vitalidade"] != 3 {
		t.Errorf("as escolhas ficaram nos níveis %v", levels)
	}
}

// O aumento treinado no 4º nível já é do patamar seguinte (p35, p38).
func TestTheTrainedIncreaseBelongsToTheNextTier(t *testing.T) {
	const increase = "class.guerreiro.aumento-de-atributo"
	d := trainee(t, warriorAt(4)...)
	if err := d.PickPowerOption(increase, "strength"); err != nil {
		t.Fatal(err)
	}
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: increase, Option: "strength"})
	if err := d.PickClassPower("esquiva"); err != nil {
		t.Errorf("com o aumento treinado, a escolha de hoje foi recusada: %v", err)
	}
	if err := d.UndoTraining(TrainedAbility); err != nil {
		t.Fatal(err)
	}
	if picks := PowerPicks(sheetNow(t, d).PowerChoices)[increase]; len(picks) != 1 || !OwnsPower(sheetNow(t, d), increase) {
		t.Errorf("desfazer o treino levou o aumento de hoje: ficaram %v", picks)
	}
}

// O poder que se repete tem uma linha só: desfazer o treino que a criou não leva a escolha feita hoje.
func TestUndoingKeepsTheRepeatedPowerChosenToday(t *testing.T) {
	const increase = "class.guerreiro.aumento-de-atributo"
	d := trainee(t, warriorAt(4)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: increase, Option: "strength"})
	if err := d.PickPowerOption(increase, "wisdom"); err != nil {
		t.Fatal(err)
	}
	if err := d.UndoTraining(TrainedAbility); err != nil {
		t.Fatal(err)
	}
	after := sheetNow(t, d)
	if picks := PowerPicks(after.PowerChoices)[increase]; !slices.Equal(picks, []string{"wisdom"}) || !OwnsPower(after, increase) {
		t.Errorf("ficaram as escolhas %v e os poderes %s", picks, after.ClassPowers)
	}
	for _, row := range after.LevelChoices {
		if row.Level > 4 {
			t.Errorf("o treino saiu, e %+v ficou acima do nível 4 do personagem", row)
		}
	}
}

// Quem treinou as magias do próximo nível já alcança o círculo delas.
func TestTrainingTheNextCircleReachesIt(t *testing.T) {
	d := trainee(t, slices.Repeat([]string{"Clérigo"}, 4)...)
	trains(t, d, TrainingAsk{Class: "Clérigo", Benefit: TrainedAbility, Power: "class.clerigo.magias-2-circulo"})
	if reach := CasterOf(sheetNow(t, d)).classes[0].reach; reach != 2 {
		t.Errorf("o clérigo 4 que treinou o 2º círculo alcança o %dº", reach)
	}
}

// O Orar (p83) abre o 1º círculo do paladino no 2º nível dele: o paladino 1 que o treinou já lança a magia que aprendeu.
func TestTrainingThePrayerReachesTheFirstCircle(t *testing.T) {
	d := trainee(t, "Paladino")
	trains(t, d, TrainingAsk{Class: "Paladino", Benefit: TrainedAbility, Power: "class.paladino.orar"})
	if reach := CasterOf(sheetNow(t, d)).classes[0].reach; reach != 1 {
		t.Errorf("o paladino 1 que treinou o Orar alcança o %dº círculo, e devia alcançar o 1º", reach)
	}
}

// O caminho que a habilidade treinada abre sai com ela.
func TestTheTrainedPathOpensAndClosesWithTheAbility(t *testing.T) {
	d := trainee(t, slices.Repeat([]string{"Cavaleiro"}, 4)...)
	refuses(t, d.PickClassPath("Cavaleiro", "bastiao"), "caminho")
	trains(t, d, TrainingAsk{Class: "Cavaleiro", Benefit: TrainedAbility, Power: "class.cavaleiro.caminho-do-cavaleiro"})
	if err := d.PickClassPath("Cavaleiro", "bastiao"); err != nil {
		t.Fatal(err)
	}
	if err := d.UndoTraining(TrainedAbility); err != nil {
		t.Fatal(err)
	}
	if path := ClassChoiceSelections(sheetNow(t, d))["Cavaleiro"].Path; path != "" {
		t.Errorf("o caminho %q ficou sem a habilidade que o abre", path)
	}
}

// Os quatro benefícios de cada nível de cada classe se treinam, e chegam ao nível como quem não treinou.
func TestEveryLevelOfEveryClassTrainsAndArrives(t *testing.T) {
	_, classes, _ := book.CharacterCatalogs()
	for _, entry := range classes {
		class := entry.Name
		for level := 1; level < 20; level++ {
			d := trainee(t, slices.Repeat([]string{class}, level)...)
			offer, err := TrainingOfferOf(sheetNow(t, d), class)
			if err != nil {
				t.Fatalf("%s %d: %v", class, level, err)
			}
			trains(t, d, TrainingAsk{Class: class, Benefit: TrainedHitPoints})
			trains(t, d, TrainingAsk{Class: class, Benefit: TrainedManaPoints})
			if offer.GivesExpertises {
				trains(t, d, TrainingAsk{Class: class, Benefit: TrainedExpertises})
			}
			if len(offer.Abilities) > 0 {
				trains(t, d, TrainingAsk{Class: class, Benefit: TrainedAbility, Power: offer.Abilities[0].ID})
			}
			trained := sheetNow(t, d)
			after := levelUp(t, d, class, 1)
			plain := sheetNow(t, trainee(t, slices.Repeat([]string{class}, level+1)...))
			if after.HpMax != plain.HpMax || after.MpMax != plain.MpMax || after.Training != nil {
				t.Errorf("%s %d: chegou com %d/%d, e sem treino seria %d/%d", class, level+1, after.HpMax, after.MpMax, plain.HpMax, plain.MpMax)
			}
			if trained.HpMax > plain.HpMax {
				t.Errorf("%s %d: o treino deu %d PV, mais que o nível %d, que tem %d", class, level, trained.HpMax, level+1, plain.HpMax)
			}
		}
	}
}

// O treinado ainda não é de nível nenhum: o histórico não o põe entre as habilidades automáticas de um nível já vivido.
func TestTheTrainedAbilityIsNotInAPastLevel(t *testing.T) {
	const extraAttack = "class.guerreiro.ataque-extra"
	d := trainee(t, warriorAt(5)...)
	trains(t, d, TrainingAsk{Class: "Guerreiro", Benefit: TrainedAbility, Power: extraAttack})
	if err := d.PlaceLevelChoices(); err != nil {
		t.Fatal(err)
	}
	for _, row := range sheetNow(t, d).LevelChoices {
		if row.Ref == extraAttack {
			t.Errorf("o Ataque Extra treinado aparece no nível %d", row.Level)
		}
	}
}
