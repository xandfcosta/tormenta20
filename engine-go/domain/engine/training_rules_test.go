package engine

import "testing"

func fifthLevelWarrior(training *Training) Character {
	return Character{
		Level: 5, Constitution: 3, Strength: 4, Classes: []CharacterClass{{ClassName: "Guerreiro", Level: 5}},
		ClassPowers: "[]", Training: training,
		Expertises: []CharacterExpertise{{Name: "Luta", Attribute: "strength", Trained: true}},
	}
}

// O PV e o PM do próximo nível entram no máximo, e a conta nível a nível continua fechando com ele (p277).
func TestTrainingAnticipatesTheVitalsOfTheNextLevel(t *testing.T) {
	world := BookRuleset(primeBook(t))
	before := world.VitalsForCharacter(fifthLevelWarrior(nil))
	trained := fifthLevelWarrior(&Training{ClassName: "Guerreiro", HitPoints: true, ManaPoints: true})
	after := world.VitalsForCharacter(trained)
	if after.PvMax-before.PvMax != 8 || after.PmMax-before.PmMax != 3 {
		t.Errorf("o treino deu %d PV e %d PM, e o nível 6 de guerreiro dá 8 e 3", after.PvMax-before.PvMax, after.PmMax-before.PmMax)
	}
	sum := 0
	for _, line := range world.VitalLevelsFor(world.VitalContextFor(trained), nil).PV {
		sum += line.Total
	}
	if sum != after.PvMax {
		t.Errorf("a conta do PV soma %d, e o máximo é %d", sum, after.PvMax)
	}
}

func TestTrainingAnticipatesTheHalfLevelOfEverySkill(t *testing.T) {
	world := BookRuleset(primeBook(t))
	luta := func(training *Training) int {
		return world.ComputeSheet(fifthLevelWarrior(training), nil).Expertises[0].Total
	}
	if gained := luta(&Training{ClassName: "Guerreiro", Expertises: true}) - luta(nil); gained != 1 {
		t.Errorf("o treino somou %d em Luta, e devia somar 1", gained)
	}
}

// Só a habilidade treinada vale como no próximo nível: as outras continuam no nível de hoje.
func TestOnlyTheTrainedAbilityCountsOneLevelAhead(t *testing.T) {
	world := BookRuleset(primeBook(t))
	const extraAttack = "class.guerreiro.ataque-extra"
	owned := func(training *Training) map[string]int {
		levels := map[string]int{}
		for _, power := range world.ownedPowersOfEveryClass(fifthLevelWarrior(training)) {
			levels[power.ID] = power.ClassLevel
		}
		return levels
	}
	if _, has := owned(nil)[extraAttack]; has {
		t.Fatal("o guerreiro 5 não tem o Ataque Extra, que é do 6º nível (p66)")
	}
	levels := owned(&Training{ClassName: "Guerreiro", Ability: extraAttack})
	if levels[extraAttack] != 6 {
		t.Errorf("o Ataque Extra treinado vale no nível %d, e devia valer no 6", levels[extraAttack])
	}
	for id, level := range levels {
		if id != extraAttack && level != 5 {
			t.Errorf("%s passou a valer no nível %d, e só o treinado muda", id, level)
		}
	}
}
