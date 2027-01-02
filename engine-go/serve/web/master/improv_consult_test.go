package master

import (
	"context"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// A Tabela 6-7 (p279) diz o que cada número de sucessos rende: nenhum sucesso é um castigo, um não é nada, dois são uma
// recompensa e três são duas. O par recompensa e castigo está na mesma linha do d6, e mostrar os dois deixaria o mestre
// escolher qual ler.
func TestTheSuccessesDecideWhatTheSearchGives(t *testing.T) {
	tables, _ := book.ImprovTables()
	var rewards, punishments []string
	for _, l := range tables.RewardLabels {
		rewards = append(rewards, l.Value)
	}
	for _, l := range tables.PunishmentLabels {
		punishments = append(punishments, l.Value)
	}
	for successes, want := range map[int]struct {
		rolls int
		from  []string
	}{0: {1, punishments}, 1: {0, nil}, 2: {1, rewards}, 3: {2, rewards}} {
		// Vinte vezes: o d6 é sorteado, e a coluna errada coincidiria numa rolagem só.
		for range 20 {
			got, err := rollSearchConsequence(successes)
			if err != nil {
				t.Fatalf("%d sucessos: %v", successes, err)
			}
			if len(got) != want.rolls {
				t.Fatalf("%d sucessos renderam %d rolagens, quero %d", successes, len(got), want.rolls)
			}
			for _, r := range got {
				if !slices.Contains(want.from, r.Text) {
					t.Fatalf("%d sucessos renderam %q, que é da outra coluna", successes, r.Text)
				}
			}
		}
	}
	for _, outside := range []int{-1, 4} {
		if _, err := rollSearchConsequence(outside); err == nil {
			t.Errorf("%d sucessos foram aceitos, e a busca são três testes", outside)
		}
	}
}

// A duração se lê como se fala, e o que é zero não aparece.
func TestTheTripIsWrittenTheWayItIsSpoken(t *testing.T) {
	for _, c := range []struct {
		speed, distance float64
		want            string
	}{
		{9, 60, "1 dia e 5 h 20 min"},
		{9, 72, "2 dias"},
		{6, 9, "3 h"},
		{6, 1, "20 min"},
		{12, 0.01, "Menos de 1 min"},
	} {
		v := loadImprov(improvView{TravelSpeed: c.speed, TravelDistance: c.distance})
		if v.Trip != c.want {
			t.Errorf("%gkm a %gm: %q, quero %q", c.distance, c.speed, v.Trip, c.want)
		}
	}
	for _, v := range []improvView{{TravelSpeed: 9}, {TravelDistance: 10}, {TravelSpeed: -3, TravelDistance: 10}, {TravelSpeed: 9, TravelDistance: 1e300}} {
		if trip := loadImprov(v).Trip; trip != "" {
			t.Errorf("deslocamento %g e distância %g viraram %q", v.TravelSpeed, v.TravelDistance, trip)
		}
	}
}

// A marcha mostra a CD da primeira hora e a da última do primeiro dia. Se ela recomeça no dia seguinte, o livro não diz, e
// quem decide é o mestre.
func TestTheForcedMarchSaysTheFirstDaysTests(t *testing.T) {
	for _, c := range []struct {
		distance float64
		want     string
	}{
		{5, "Fortitude a cada hora: CD 15 na 1ª. Quem falha perde 1d6 PV."},
		{27, "Fortitude a cada hora: CD 15 na 1ª, e +1 por teste até CD 17 na 3ª. Quem falha perde 1d6 PV."},
		{200, "Fortitude a cada hora: CD 15 na 1ª, e +1 por teste até CD 22 na 8ª. Quem falha perde 1d6 PV."},
	} {
		v := loadImprov(improvView{TravelSpeed: 9, TravelDistance: c.distance, TravelUnder: engine.TravelConditions{ForcedMarch: true}})
		if v.March != c.want {
			t.Errorf("%g km em marcha: %q, quero %q", c.distance, v.March, c.want)
		}
	}
	if calm := loadImprov(improvView{TravelSpeed: 9, TravelDistance: 27}).March; calm != "" {
		t.Errorf("sem marcha forçada o cartão pede teste: %q", calm)
	}
}

// No módulo da Mesa um grupo aparece por vez, e no Improviso todos. O servidor escreve o começo, porque a resposta de uma
// rolagem traz a cena inteira: nascendo todos à vista, cada rolagem piscaria os grupos escondidos.
func TestTheModuleShowsOneGroupAndTheSceneShowsAll(t *testing.T) {
	hidden := func(v improvView) int {
		var page strings.Builder
		if err := improvScene(loadImprov(v)).Render(context.Background(), &page); err != nil {
			t.Fatal(err)
		}
		return strings.Count(page.String(), "display:none")
	}
	if n := hidden(improvView{}); n != 0 {
		t.Errorf("o Improviso escondeu %d grupos", n)
	}
	if n := hidden(improvView{Group: "search"}); n != len(improvGroups)-1 {
		t.Errorf("com um grupo aberto, %d ficaram escondidos; quero %d", n, len(improvGroups)-1)
	}
}
