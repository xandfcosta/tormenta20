package sheetui

import (
	"testing"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// O PRÉ-REQUISITO DO PODER DA TORMENTA diz quantos outros faltam (p136-137), e não barra: quem decide se vale é o mestre. O
// próprio poder não conta como outro, e o bônus de perícia da Deformidade conta (p24).
func TestThePowerSaysHowManyTormentaPowersAreMissing(t *testing.T) {
	catalogs, err := engine.PrimeEngineCatalogs()
	if err != nil {
		t.Fatalf("montar o catálogo: %v", err)
	}
	const four = "4 outros poderes da Tormenta"
	for name, c := range map[string]struct {
		powers, race, wantRequires string
	}{
		"sem nenhum":                 {`[]`, "", four + " (faltam\u00a04)"},
		"com ele e dois outros":      {`["asas-insetoides","carapaca","antenas"]`, "", four + " (faltam\u00a02)"},
		"com ele e três outros":      {`["asas-insetoides","carapaca","antenas","visco-rubro"]`, "", four + " (falta\u00a01)"},
		"com quatro outros":          {`["asas-insetoides","carapaca","antenas","visco-rubro","sangue-acido"]`, "", four},
		"com a Deformidade do lefou": {`["asas-insetoides","carapaca","antenas"]`, "lefou", four},
	} {
		dto := sheet.CharacterDTO{Level: 6, ClassPowers: c.powers, PowerChoices: "{}", OriginChoices: "[]", RaceAttributeChoices: "{}", Ruleset: engine.BookRuleset(catalogs)}
		if c.race != "" {
			dto.Races = []sheet.RaceDTO{{Race: c.race}}
			dto.RaceAttributeChoices = `{"abilityPicks":{"lefou-deformidade":["Intimidação","Luta"]}}`
		}
		if got := requirementsFor(dto, "asas-insetoides"); got != c.wantRequires {
			t.Errorf("%s: a ficha diz %q, e devia dizer %q", name, got, c.wantRequires)
		}
	}
	if got := requirementsFor(sheet.CharacterDTO{}, "acuidade-com-arma"); got != "Des 1" {
		t.Errorf("o pré-requisito dos outros poderes mudou: %q", got)
	}
}
