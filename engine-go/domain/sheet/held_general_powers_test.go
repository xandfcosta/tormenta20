package sheet

import (
	"fmt"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O PODER QUE A ORIGEM DÁ PELO NOME É O PODER: a lista o traz com o id, o texto e a página dele. Listado pelo benefício, que é
// só um apontamento, o Sortudo do Artista saía sem texto e com a página da origem.
func TestEveryPowerNamedByAnOriginIsListedAsThePowerItself(t *testing.T) {
	world := bookWorld(t)
	byName := map[string]book.GeneralPower{}
	for _, power := range book.GeneralPowers() {
		byName[power.Name] = power
	}
	measured := 0
	for _, origin := range book.Origins() {
		for _, benefit := range origin.Benefits {
			power, names := byName[benefit.Name]
			if !names {
				continue
			}
			measured++
			dto := CharacterDTO{Level: 1, Origin: origin.ID, ClassPowers: "[]", PowerChoices: "{}",
				OriginChoices: `["` + benefit.ID + `"]`, Ruleset: world}
			unchosen := dto
			unchosen.OriginChoices = "[]"
			if rows := OwnedPowers(unchosen); len(rows) != 0 {
				t.Errorf("%s: sem benefício escolhido, a ficha já lista %+v", origin.Name, rows)
			}
			rows := OwnedPowers(dto)
			if len(rows) != 1 {
				t.Errorf("%s, %s: a ficha devia listar um poder, e lista %d", origin.Name, benefit.Name, len(rows))
				continue
			}
			got := rows[0]
			if got.ID != power.ID || got.Detail != power.Description || got.Page != power.BookPage {
				t.Errorf("%s, %s: saiu %q (p%d, texto %q), e devia ser o poder %q (p%d)",
					origin.Name, benefit.Name, got.ID, got.Page, got.Detail, power.ID, power.BookPage)
			}
			if got.Source != PowerFromOrigin || got.Owner != origin.Name {
				t.Errorf("%s, %s: a procedência devia ser a origem, e é %s de %q", origin.Name, benefit.Name, got.Source, got.Owner)
			}
		}
	}
	if measured == 0 {
		t.Fatal("nenhuma origem dá poder pelo nome: o teste não mediu nada")
	}
}

// O PODER QUE CHEGA POR DUAS VIAS É UMA LINHA, com as duas procedências: a regra o conta uma vez, e a lista também.
func TestAPowerHeldTwiceIsOneRowWithBothSources(t *testing.T) {
	dto := CharacterDTO{Level: 1, Origin: "artista", ClassPowers: `["sortudo"]`, PowerChoices: "{}",
		OriginChoices: `["poder-sortudo"]`, Ruleset: bookWorld(t)}
	rows := OwnedPowers(dto)
	if len(rows) != 1 {
		t.Fatalf("o Sortudo da classe e da origem devia ser uma linha, e são %d: %+v", len(rows), rows)
	}
	if rows[0].Source != PowerFromGeneral || len(rows[0].AlsoFrom) != 1 || rows[0].AlsoFrom[0] != PowerFromOrigin {
		t.Errorf("a linha devia dizer a vaga e também a origem, e diz %s e %v", rows[0].Source, rows[0].AlsoFrom)
	}
}

// A ESCOLHA DO PODER QUE NÃO VEIO DA VAGA É DE GRAÇA, uma por via: o Foco em Perícia do Membro de Guilda (p92) e o do Versátil
// do humano (p19). A da vaga não é.
func TestEachGrantOutsideTheClassGivesOneFreePick(t *testing.T) {
	const focus = "foco-em-pericia"
	power, _ := book.PowerWithChoice(focus)
	versatile := fmt.Sprintf(`{"abilityPicks":{"humano-versatil":["Luta",%q]}}`, focus)
	for _, c := range []struct {
		name, class, origin, originChoices, raceChoices string
		want                                            int
	}{
		{"só da vaga", `["` + focus + `"]`, "", "[]", "{}", 0},
		{"da origem", "[]", "membro-de-guilda", `["poder-foco-em-pericia"]`, "{}", 1},
		{"do Versátil", "[]", "", "[]", versatile, 1},
		{"da vaga e da origem", `["` + focus + `"]`, "membro-de-guilda", `["poder-foco-em-pericia"]`, "{}", 1},
		{"da origem e do Versátil", "[]", "membro-de-guilda", `["poder-foco-em-pericia"]`, versatile, 2},
	} {
		dto := CharacterDTO{Level: 1, Origin: c.origin, ClassPowers: c.class, PowerChoices: "{}", OriginChoices: c.originChoices,
			Races: []RaceDTO{{Race: "humano"}}, RaceAttributeChoices: c.raceChoices, Ruleset: bookWorld(t)}
		if got := FreePicks(dto, power); got != c.want {
			t.Errorf("%s: %d escolhas de graça, e deviam ser %d", c.name, got, c.want)
		}
	}
}

func bookWorld(t *testing.T) *engine.Ruleset {
	t.Helper()
	catalogs, err := engine.PrimeEngineCatalogs()
	if err != nil {
		t.Fatalf("montar o catálogo: %v", err)
	}
	return engine.BookRuleset(catalogs)
}
