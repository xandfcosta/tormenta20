package sheet

import (
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// A ORIGEM QUE DÁ O PODER PELO NOME conta como posse dele: a lista da aba guarda o id do benefício, e quem pergunta pelo
// Ginete precisa ouvir sim. O benefício não escolhido não conta.
func TestTheOriginThatNamesAPowerOwnsIt(t *testing.T) {
	catalogs, err := engine.PrimeEngineCatalogs()
	if err != nil {
		t.Fatalf("montar o catálogo: %v", err)
	}
	measured := 0
	for _, origin := range book.Origins() {
		for _, benefit := range origin.Benefits {
			if benefit.Name != "Ginete" {
				continue
			}
			measured++
			dto := CharacterDTO{Level: 1, Origin: origin.ID, ClassPowers: "[]", PowerChoices: "{}", OriginChoices: "[]", Ruleset: engine.BookRuleset(catalogs)}
			if OwnsPower(dto, engine.GinetePowerID) {
				t.Errorf("%s: o benefício não escolhido já dá o Ginete", origin.Name)
			}
			dto.OriginChoices = `["` + benefit.ID + `"]`
			if !OwnsPower(dto, engine.GinetePowerID) {
				t.Errorf("%s: o benefício %s dá o Ginete, e a ficha diz que não o tem", origin.Name, benefit.ID)
			}
		}
	}
	if measured == 0 {
		t.Fatal("nenhuma origem dá o Ginete: o teste não mediu nada")
	}
}
