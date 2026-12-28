package sheet

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Cada classe abre as vagas dela (p33), e o poder de uma não fecha a da outra. A soma do que falta é a conta da ficha
// inteira, a mesma que recusa o poder a mais.
func TestEachClassCountsItsOwnPowerSlots(t *testing.T) {
	const strike, bash, stance = "class.guerreiro.ataque-reflexo", "class.guerreiro.golpe-de-raspao", "class.guerreiro.destruidor"
	const song = "class.bardo.arte-magica"
	const general = "esquiva"
	for name, tc := range map[string]struct {
		powers []string
		want   string
	}{
		"nenhum poder":                               {nil, "Guerreiro 0/3 Bardo 0/2"},
		"três do guerreiro deixam as do bardo":       {[]string{strike, bash, stance}, "Guerreiro 3/3 Bardo 0/2"},
		"o do bardo ocupa a do bardo":                {[]string{song}, "Guerreiro 0/3 Bardo 1/2"},
		"o geral vai para a primeira vaga livre":     {[]string{general}, "Guerreiro 1/3 Bardo 0/2"},
		"o geral cede a vaga ao poder da classe":     {[]string{general, strike, bash, stance}, "Guerreiro 3/3 Bardo 1/2"},
		"todas ocupadas, com um do bardo e um geral": {[]string{song, general, strike, bash, stance}, "Guerreiro 3/3 Bardo 2/2"},
	} {
		t.Run(name, func(t *testing.T) {
			blob, err := json.Marshal(tc.powers)
			if err != nil {
				t.Fatal(err)
			}
			dto := CharacterDTO{ClassPowers: string(blob), Classes: []ClassDTO{{ClassName: "Guerreiro", Level: 4}, {ClassName: "Bardo", Level: 3}}}
			if got := slotsWritten(dto); got != tc.want {
				t.Errorf("as vagas: %s; want %s", got, tc.want)
			}
			free := 0
			for _, class := range ClassPowerSlots(dto) {
				free += class.Slots - class.Used
			}
			if free != FreePowerSlots(dto) {
				t.Errorf("as classes somam %d vagas livres, e a ficha tem %d", free, FreePowerSlots(dto))
			}
		})
	}
}

// A ficha antiga pode ter mais poderes do que cabe, e a de duas classes pode ter mais de uma do que as vagas dela: o que
// sobra ocupa a outra, e o que não cabe em nenhuma aparece na primeira, em vez de sumir da conta.
func TestAPowerThatDoesNotFitItsClassStillCounts(t *testing.T) {
	dto := CharacterDTO{
		ClassPowers: `["class.bardo.arte-magica","class.bardo.aumentar-repertorio","class.bardo.esgrima-magica"]`,
		Classes:     []ClassDTO{{ClassName: "Guerreiro", Level: 2}, {ClassName: "Bardo", Level: 2}},
	}
	if got := slotsWritten(dto); got != "Guerreiro 2/1 Bardo 1/1" {
		t.Errorf("as vagas: %s; want Guerreiro 2/1 Bardo 1/1", got)
	}
}

func slotsWritten(dto CharacterDTO) string {
	written := ""
	for i, class := range ClassPowerSlots(dto) {
		if i > 0 {
			written += " "
		}
		written += fmt.Sprintf("%s %d/%d", class.ClassName, class.Used, class.Slots)
	}
	return written
}

// O concedido a mais ocupa uma vaga só (p124), e só a classe que a cedeu o conta.
func TestTheExtraGrantedPowerTakesTheSlotOfOneClass(t *testing.T) {
	god := "khalmyr"
	offered := GrantedPowerIDs(CharacterDTO{}, god)
	dto := CharacterDTO{
		God: &god, GodPowers: offered[:2], ClassPowers: `["class.guerreiro.ataque-reflexo"]`,
		Classes: []ClassDTO{{ClassName: "Guerreiro", Level: 2}, {ClassName: "Bardo", Level: 3}},
	}
	if got := slotsWritten(dto); got != "Guerreiro 1/1 Bardo 1/2" {
		t.Errorf("as vagas: %s; want Guerreiro 1/1 Bardo 1/2", got)
	}
	if classes := ClassPowerSlots(dto); classes[0].Granted != 0 || classes[1].Granted != 1 {
		t.Errorf("o concedido ficou em %+v; want só no Bardo", classes)
	}
}
