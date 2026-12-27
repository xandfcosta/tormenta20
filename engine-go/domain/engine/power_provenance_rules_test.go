package engine

import (
	"path/filepath"
	"testing"
)

// O MESMO PODER GERAL VALE IGUAL venha da vaga da classe, da habilidade de raça (o Versátil do humano, p19), da origem que
// deixa escolher (p91) ou da origem que dá o poder pelo nome. Cada caso mede o que a REGRA faz com o poder, e não só que a
// ficha o tem: quem lê só a lista da classe acerta na primeira coluna e erra nas outras sem erro em lugar nenhum.
func TestEveryProvenanceOfAGeneralPowerGivesTheSameSheet(t *testing.T) {
	world := BookRuleset(primeBook(t))
	twoWeapons := map[string]bool{FlagGroupID(TwoWeaponStylePowerID): true}
	rapidShot := map[string]bool{FlagGroupID(RapidShotPowerID): true}
	powers, measured := 0, map[string]int{}
	for _, c := range []struct {
		power, what string
		measure     func(Character) any
		want        any
	}{
		{"acuidade-com-arma", "o atributo da espada curta", func(ch Character) any {
			return world.ComputeWeaponCards(wielding(ch, "espada-curta"), nil)[0].Attribute
		}, "dexterity"},
		{"estilo-desarmado", "trocar o tipo do dano desarmado", func(ch Character) any {
			for _, card := range world.ComputeWeaponCards(ch, nil) {
				if card.Unarmed {
					return card.SwitchesDamageFreely
				}
			}
			return "sem a carta do desarmado"
		}, true},
		{TwoWeaponStylePowerID, "o segundo ataque", func(ch Character) any {
			return world.ComputeWeaponCards(wielding(ch, "adaga", "espada-curta"), twoWeapons)[0].Style != nil
		}, true},
		{RapidShotPowerID, "o Disparo Rápido no arco", func(ch Character) any {
			return world.ComputeWeaponCards(wielding(ch, "arco-curto"), rapidShot)[0].Style != nil
		}, true},
		{"vitalidade", "o PV máximo", func(ch Character) any { return world.VitalsForCharacter(ch).PvMax }, 51},
		{"vontade-de-ferro", "o PM máximo", func(ch Character) any { return world.VitalsForCharacter(ch).PmMax }, 37},
		{GinetePowerID, "atacar montado sem penalidade", func(ch Character) any {
			ch.Items = []CharacterItem{boughtAnimal(7, "cavalo", 1)}
			ch.Mount = onlyPartner(t, world, ch).Key()
			riding, mounted := world.RidingOf(ch)
			return mounted && riding.Ginete
		}, true},
	} {
		powers++
		for provenance, ch := range everyProvenanceOf(t, world, c.power) {
			measured[provenance]++
			if got := c.measure(ch); got != c.want {
				t.Errorf("%s vindo de %s: %s é %v, e devia ser %v", c.power, provenance, c.what, got, c.want)
			}
			if !world.OwnsPower(ch, c.power) {
				t.Errorf("%s vindo de %s: o motor diz que a ficha não tem o poder", c.power, provenance)
			}
		}
	}
	// A coluna da origem some calada quando nenhuma origem casa. A que dá pelo nome só existe em parte dos poderes.
	for _, provenance := range []string{"classe", "raça", "origem que deixa escolher"} {
		if measured[provenance] != powers {
			t.Errorf("a procedência %q foi medida em %d dos %d poderes", provenance, measured[provenance], powers)
		}
	}
	if measured["origem que dá pelo nome"] == 0 {
		t.Error("nenhum dos poderes foi medido vindo da origem que o dá pelo nome")
	}
}

// O PODER REPETIDO CONTA UMA VEZ: a ficha que o escolhe na classe e já o tem por outra via não soma de novo, nem no PV nem na
// perícia que ele dá. A escolha continua permitida, e quem cala a repetição é a conta.
func TestAPowerHeldTwiceCountsOnce(t *testing.T) {
	world := BookRuleset(primeBook(t))
	fortitude := func(ch Character) int {
		return StatFor(world.EffectsOf(ch, nil), ModifierTarget{K: "expertise", Name: "Fortitude"}).Total
	}
	provenances := everyProvenanceOf(t, world, "vitalidade")
	if _, named := provenances["origem que dá pelo nome"]; !named {
		t.Fatal("nenhuma origem dá a Vitalidade pelo nome: o caso que somava duas vezes não foi medido")
	}
	for provenance, ch := range provenances {
		twice := ch
		twice.ClassPowers = `["vitalidade"]`
		if got, want := world.VitalsForCharacter(twice).PvMax, world.VitalsForCharacter(ch).PvMax; got != want {
			t.Errorf("Vitalidade de %s e da classe: %d PV, e devia ser %d", provenance, got, want)
		}
		if got, want := fortitude(twice), fortitude(ch); got != want {
			t.Errorf("Vitalidade de %s e da classe: %+d em Fortitude, e devia ser %+d", provenance, got, want)
		}
	}
}

// everyProvenanceOf é a mesma ficha com o poder por cada caminho que o livro abre a ele.
func everyProvenanceOf(t *testing.T, world *Ruleset, power string) map[string]Character {
	t.Helper()
	var oracle struct {
		Char Character `json:"char"`
	}
	readJSON(t, filepath.Join(mustWd(t), "..", "..", "parity", "bardo-versatil-nv7.json"), &oracle)
	base := oracle.Char
	base.Races = []CharacterRace{{Race: "humano"}}
	base.ClassPowers, base.PowerChoices, base.OriginChoices, base.RaceAttributeChoices = "[]", "{}", "[]", "{}"
	base.Origin, base.Items = "", nil

	fromClass, fromRace := base, base
	fromClass.ClassPowers = `["` + power + `"]`
	fromRace.RaceAttributeChoices = `{"abilityPicks":{"humano-versatil":["` + power + `"]}}`
	out := map[string]Character{"classe": fromClass, "raça": fromRace}
	for _, origin := range world.book.origins {
		for _, benefit := range origin.Benefits {
			taken := base
			taken.Origin, taken.OriginChoices = origin.ID, `["`+benefit.ID+`"]`
			if benefit.PowerPick == "combate" {
				taken.PowerChoices = `{"` + benefit.ID + `":["` + power + `"]}`
				out["origem que deixa escolher"] = taken
			}
			if named := world.generalPowerByUid(benefit.PowerUid); named != nil && named.ID == power {
				out["origem que dá pelo nome"] = taken
			}
		}
	}
	return out
}
