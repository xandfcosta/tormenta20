package engine

import "encoding/json"

// RaceChoice é o blob de escolhas de UMA raça, como a ficha o grava: o `raceAttributeChoices` da raça
// primária, e cada entrada do `secondaryRaceChoices`.
//
// Quem grava (a ficha) e quem lê (a coleta) usam este tipo, para a grafia das chaves morar num lugar só. Um
// campo novo do blob entra aqui, e não como chave solta em quem grava: o struct descarta na regravação a
// chave que não declara.
type RaceChoice struct {
	FloatingPicks []string `json:"floatingPicks,omitempty"`
	Ancestry      string   `json:"ascendencia,omitempty"`
	// AbilityPicks são as escolhas das habilidades da raça, pelo id da habilidade — a Deformidade, o
	// Vanguardista.
	AbilityPicks map[string][]string `json:"abilityPicks,omitempty"`
}

// SecondaryRaceChoice é uma entrada do `secondaryRaceChoices`: a raça secundária aplicada e as escolhas dela.
type SecondaryRaceChoice struct {
	Race string `json:"race"`
	RaceChoice
}

// ParseRaceChoice lê o blob da raça primária. Blob torto vale como nenhuma escolha, que é o que a ficha
// recém-criada tem.
//
//	choice := engine.ParseRaceChoice(dto.RaceAttributeChoices)
func ParseRaceChoice(blob string) RaceChoice {
	var choice RaceChoice
	if json.Unmarshal([]byte(blob), &choice) != nil {
		return RaceChoice{}
	}
	return choice
}

// ParseSecondaryRaceChoices lê as entradas das raças secundárias. Lista torta vale como nenhuma.
func ParseSecondaryRaceChoices(blob string) []SecondaryRaceChoice {
	var entries []SecondaryRaceChoice
	if json.Unmarshal([]byte(blob), &entries) != nil {
		return []SecondaryRaceChoice{}
	}
	return entries
}
