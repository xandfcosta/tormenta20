package transcript

type RaceDefinition struct {
	ID                   string          `json:"id"`
	Name                 string          `json:"name"`
	Type                 string          `json:"tipo"`
	AttributeBonuses     OrderedMap[int] `json:"attributeBonuses"`
	Abilities            []RaceAbility   `json:"abilities"`
	UID                  string          `json:"uid"`
	GrantsTormentaPowers bool            `json:"grantsTormentaPowers,omitempty"`
}

type RaceAbility struct {
	ID          string   `json:"id"`
	Modeled     []string `json:"modeled,omitempty"`
	RaceID      string   `json:"raceId"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	// BookPage é a página onde o livro imprime a habilidade, que nem sempre é a que abre a raça.
	BookPage      int                  `json:"bookPage"`
	UID           string               `json:"uid"`
	Unmodeled     string               `json:"unmodeled,omitempty"`
	WordedEffects []WordedEffect       `json:"wordedEffects,omitempty"`
	Modifiers     []Modifier           `json:"modifiers,omitempty"`
	Variants      []RaceAbilityVariant `json:"variants,omitempty"`
	Choice        *PowerChoice         `json:"choice,omitempty"`
	// Ancestry diz que a habilidade é de UMA ascendência — a Luz Sagrada do
	// aggelus, as Sombras Profanas do sulfure (p31, ALE-505).
	Ancestry      string         `json:"ancestry,omitempty"`
	NaturalWeapon *NaturalWeapon `json:"naturalWeapon,omitempty"`
	// GrantsProficiency são as proficiências que a habilidade dá (o
	// Vanguardista, armas de fogo).
	GrantsProficiency []string `json:"grantsProficiency,omitempty"`
	// ProficientWith é a proficiência que a habilidade dá e que o motor calcula — ver `engine.ProficiencyOf`.
	ProficientWith []ProficiencyReach `json:"proficientWith,omitempty"`
}

type RaceAbilityVariant struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Modifiers   []Modifier `json:"modifiers,omitempty"`
}
