package sheet

import (
	"slices"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

func sensedLines(t *testing.T, dto CharacterDTO) []string {
	t.Helper()
	catalogs, err := book.EngineCatalogs()
	if err != nil {
		t.Fatalf("carregar os catálogos do motor: %v", err)
	}
	dto.Ruleset = engine.BookRuleset(catalogs)
	var out []string
	for _, trait := range SensesAndImmunities(dto) {
		givers := make([]string, 0, len(trait.Givers))
		for _, giver := range trait.Givers {
			givers = append(givers, strings.TrimSuffix(giver.Name+" "+giver.Scope, " "))
		}
		out = append(out, trait.Text+" ← "+strings.Join(givers, " e "))
	}
	return out
}

// OS SENTIDOS E AS IMUNIDADES vêm de seis lugares, e a ficha os junta numa lista só, sentidos primeiro, cada um com
// quem o dá.
func TestTheSheetGathersSensesAndImmunitiesFromEveryOwner(t *testing.T) {
	for _, tt := range []struct {
		name string
		dto  CharacterDTO
		want []string
	}{
		{"ninguém dá nada", CharacterDTO{Races: []RaceDTO{{Race: "humano"}}}, nil},
		{"a raça", CharacterDTO{Races: []RaceDTO{{Race: "osteon"}}},
			[]string{"Visão no escuro ← Osteon", "Imune a cansaço, metabólicos, trevas e veneno ← Osteon"}},
		{"o trog enxerga no escuro (p31)", CharacterDTO{Races: []RaceDTO{{Race: "trog"}}}, []string{"Visão no escuro ← Trog"}},
		{"o poder concedido", CharacterDTO{GodPowers: []string{"coragem-total"}},
			[]string{"Imune a medo ← Coragem Total"}},
		{"o mesmo sentido por dois caminhos sai uma vez, com os dois", CharacterDTO{
			Races: []RaceDTO{{Race: "anao"}}, ClassPowers: `["olhos-vermelhos"]`,
		}, []string{"Visão no escuro ← Anão e Olhos Vermelhos"}},
		{"a virtude do paladino", CharacterDTO{
			Classes: []ClassDTO{{ClassName: "Paladino", Level: 5}}, ClassPowers: `["class.paladino.virtude-paladinesca-castidade"]`,
		}, []string{"Imune a encantamento ← Virtude Paladinesca: Castidade"}},
		{"o poder único da origem", CharacterDTO{Origin: "selvagem", OriginChoices: `["origin-selvagem-unique"]`},
			[]string{"Imune a efeitos prejudiciais de itens ingeríveis ← Vida Rústica"}},
		{"a magia em vigor, com até quando ela dura", CharacterDTO{
			ActiveEffects: []EffectDTO{{Source: "spell", CatalogID: "heroismo", Scope: "scene"}},
		}, []string{"Imune a medo ← Heroísmo scene"}},
		{"o efeito da magia que não é sentido nem imunidade fica fora", CharacterDTO{
			ActiveEffects: []EffectDTO{{Source: "spell", CatalogID: "velocidade", Scope: "scene"}},
		}, nil},
	} {
		if got := sensedLines(t, tt.dto); !slices.Equal(got, tt.want) {
			t.Errorf("%s: a ficha diz %q, want %q", tt.name, got, tt.want)
		}
	}
}

// A IMUNIDADE A DANO da Fonte Elemental (p27) é modificador, porque o golpe a aplica sozinho, e entra na mesma lista.
func TestTheElementalImmunityOfTheGolemIsOnTheList(t *testing.T) {
	golem := CharacterDTO{Races: []RaceDTO{{Race: "golem"}}, RaceAbilityChoices: `["golem-fonte-fogo"]`}
	if got := sensedLines(t, golem); !slices.ContainsFunc(got, func(line string) bool { return line == "Imune a dano de fogo ← Fonte Elemental" }) {
		t.Errorf("o golem de fogo não lê a imunidade a dano de fogo: %q", got)
	}
}
