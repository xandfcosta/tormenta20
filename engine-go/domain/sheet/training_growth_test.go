package sheet

import (
	"slices"
	"testing"

	"t20engine/domain/book"
)

// Todo degrau que o livro abre num nível se treina no nível anterior, e já vale: o verbete próprio ("Ataque Especial +8")
// e a habilidade que cresce sem ganhar nome (a Fúria no 6º, p41) contam para o mesmo poder, que é quem vende o degrau.
func TestEveryGrowthOfAnAbilityIsTrainedOneLevelBefore(t *testing.T) {
	seen := map[string]bool{}
	for id, power := range book.ClassPowers() {
		if power.GrantedAtLevel == nil {
			continue
		}
		for _, level := range book.GrowthLevels(id) {
			seen[id] = true
			d := trainee(t, slices.Repeat([]string{power.ClassName}, level-1)...)
			offer, err := TrainingOfferOf(sheetNow(t, d), power.ClassName)
			if err != nil {
				t.Fatal(err)
			}
			at := slices.IndexFunc(offer.Abilities, func(a OwnedPower) bool { return a.ID == id || book.GrownAbility(a.ID) == id })
			if at < 0 {
				t.Errorf("%s cresce no nível %d de %s, e o treino não oferece", power.Name, level, power.ClassName)
				continue
			}
			trains(t, d, TrainingAsk{Class: power.ClassName, Benefit: TrainedAbility, Power: offer.Abilities[at].ID})
			if got := ClassPowerLevel(sheetNow(t, d), id); got != level {
				t.Errorf("%s treinado no nível %d vale como no %d, e devia valer como no %d", power.Name, level-1, got, level)
			}
		}
	}
	for _, id := range []string{"class.barbaro.furia", "class.bardo.inspiracao", "class.cavaleiro.baluarte", "class.cavaleiro.duelo",
		"class.cacador.explorador", "class.guerreiro.ataque-especial-4", "class.paladino.golpe-divino-1d8"} {
		if !seen[id] {
			t.Errorf("%s cresce com o nível, e a varredura não o viu", id)
		}
	}
}

// O crescimento treinado não tira a habilidade do nível em que ela chegou, nem o que já se escolheu nela.
func TestTrainingAGrowthKeepsWhatTheAbilityAlreadyHad(t *testing.T) {
	const explorer = "class.cacador.explorador"
	d := trainee(t, slices.Repeat([]string{"Caçador"}, 6)...)
	if err := d.PickPowerOption(explorer, "floresta"); err != nil {
		t.Fatal(err)
	}
	refuses(t, d.PickPowerOption(explorer, "colina"), "escolhas")
	trains(t, d, TrainingAsk{Class: "Caçador", Benefit: TrainedAbility, Power: explorer})
	if err := d.PickPowerOption(explorer, "colina"); err != nil {
		t.Fatal(err)
	}
	levels := map[string]int64{}
	for _, row := range sheetNow(t, d).LevelChoices {
		if row.Ref == explorer {
			levels[row.Kind+" "+row.Pick] = row.Level
		}
	}
	if levels["automatic "] != 3 || levels["pick floresta"] != 3 || levels["pick colina"] != 7 {
		t.Errorf("o Explorador ficou nos níveis %v", levels)
	}
	if err := d.UndoTraining(TrainedAbility); err != nil {
		t.Fatal(err)
	}
	if picks := PowerPicks(sheetNow(t, d).PowerChoices)[explorer]; !slices.Equal(picks, []string{"floresta"}) {
		t.Errorf("desfazer o treino deixou os terrenos %v", picks)
	}
}

// Descer do nível que abre o caminho leva o caminho junto: sem ele, a ficha recusava toda escolha seguinte.
func TestLoweringBelowThePathLevelTakesThePath(t *testing.T) {
	for class, path := range map[string]string{"Cavaleiro": "bastiao", "Paladino": "egide-sagrada"} {
		d := trainee(t, slices.Repeat([]string{class}, 5)...)
		if err := d.PickClassPath(class, path); err != nil {
			t.Fatal(err)
		}
		loss, _ := LastLevelOf(sheetNow(t, d))
		if !slices.ContainsFunc(loss.Lines, func(line string) bool { return len(line) > 9 && line[:8] == "Caminho:" }) {
			t.Errorf("%s: o aviso de descer não diz que o caminho some: %v", class, loss.Lines)
		}
		lowered := levelUp(t, d, class, -1)
		if left := ClassChoiceSelections(lowered)[class].Path; left != "" {
			t.Errorf("%s no 4º nível ficou com o caminho %q, que é do 5º", class, left)
		}
		if err := d.PickClassPower("esquiva"); err != nil {
			t.Errorf("%s: depois de descer, a escolha de poder foi recusada: %v", class, err)
		}
	}
}
