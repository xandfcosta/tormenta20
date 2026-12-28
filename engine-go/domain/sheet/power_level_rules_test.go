package sheet

import (
	"slices"
	"testing"

	"t20engine/domain/book"
)

// multiclassed é a ficha com 4 níveis de Guerreiro, o poder `power` e os níveis de `class` que ele pede, 3 no mínimo. Ela
// devolve também esses níveis.
func multiclassed(t *testing.T, class, power string) (*Decision, int) {
	t.Helper()
	levels := max(3, book.ClassPowers()[power].MinLevel)
	d := trainee(t, append(slices.Repeat([]string{class}, levels), warriorAt(4)...)...)
	if book.ClassPowers()[power].GrantedAtLevel != nil {
		return d, levels
	}
	d.sheet.LevelChoices = append(d.sheet.LevelChoices, LevelChoiceDTO{ID: 90, Level: 2, Kind: LevelKindPower, Ref: power})
	if !OwnsPower(sheetNow(t, d), power) {
		t.Fatalf("a ficha de teste não tem o poder %s", power)
	}
	return d, levels
}

// "Limitado pelo seu nível", num poder de classe, é o nível NAQUELA classe (p226): o guerreiro que a ficha também é não
// sobe o teto da Sangue dos Inimigos. A varredura é de todo poder que acumula na cena.
func TestEveryCumulativeStopsAtTheLevelOfItsClass(t *testing.T) {
	classes := map[string]string{
		"class.barbaro.sangue-dos-inimigos":       "Bárbaro",
		"class.bardo.golpe-magico":                "Bardo",
		"class.cavaleiro.postura-foco-de-batalha": "Cavaleiro",
		"class.lutador.confianca-dos-ringues":     "Lutador",
	}
	for _, spec := range book.Activations() {
		if spec.Cumulative == nil {
			continue
		}
		class, known := classes[spec.ID]
		if !known {
			t.Errorf("%s acumula na cena e não está neste teste: escreva a classe dele", spec.ID)
			continue
		}
		d, levels := multiclassed(t, class, spec.ID)
		for range 20 {
			if err := d.RaiseCumulatives([]string{spec.ID, spec.RequiresFlag}, spec.Cumulative.On); err != nil {
				t.Fatal(err)
			}
		}
		if amount, _ := d.cumulativeNow(spec.ID); amount != levels {
			t.Errorf("%s parou em %d, e devia parar em %d, o nível de %s: a ficha tem mais 4 de Guerreiro",
				spec.Name, amount, levels, class)
		}
	}
}

// "Seu nível" na quantidade de PV temporários também é o da classe do poder (decisão do dono): Bárbaro 3/Guerreiro 4 com
// Força 4 entra em fúria com 7, e não com 11.
func TestTheTempHitPointsOfAClassPowerCountTheLevelOfTheClass(t *testing.T) {
	barbarian, _ := multiclassed(t, "Bárbaro", "class.barbaro.alma-de-bronze")
	dto := sheetNow(t, barbarian)
	if err := applyStanceGrants(barbarian, dto, "class.barbaro.furia"); err != nil {
		t.Fatal(err)
	}
	if got := TempHpTotal(ModifierListsOf(sheetNow(t, barbarian).ActiveEffects)); got != 7 {
		t.Errorf("a Alma de Bronze deu %d PV temporários, want 7: 3 de bárbaro e 4 de Força", got)
	}

	knight, _ := multiclassed(t, "Cavaleiro", "class.cavaleiro.armadura-da-honra")
	if err := knight.BeginScene(); err != nil {
		t.Fatal(err)
	}
	if got := TempHpTotal(ModifierListsOf(sheetNow(t, knight).ActiveEffects)); got != 5 {
		t.Errorf("a Armadura da Honra deu %d PV temporários, want 5: 3 de cavaleiro e 2 de Carisma", got)
	}
}
