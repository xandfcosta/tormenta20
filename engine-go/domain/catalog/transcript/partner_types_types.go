package transcript

// PartnerType é um tipo de parceiro da p260-261 — combatente, guardião, perseguidor… —, com o que ele dá ao
// personagem que ajuda em cada patamar. O `ID` é o da opção que o poder oferece na escolha de tipo
// (`Choice.Kind: "companion"`).
type PartnerType struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	BookPage int           `json:"bookPage"`
	Tiers    []PartnerTier `json:"tiers"`
}

// PartnerTier é o que o tipo dá num patamar (iniciante, veterano ou mestre). Os modificadores são o que o motor
// soma; o `Unmodeled` é o resto do benefício, em palavras, até a fatia que o soma.
type PartnerTier struct {
	Tier      string     `json:"tier"`
	Modifiers []Modifier `json:"modifiers,omitzero"`
	Unmodeled string     `json:"unmodeled,omitempty"`
}

// PartnerGrant é o parceiro que um poder dá (p260): o tipo sai da escolha do poder, e o patamar, do nível na
// classe que o concede — ver `engine.PartnersOf`.
type PartnerGrant struct {
	Tiers []PartnerTierAt `json:"tiers"`
}

// PartnerTierAt é o nível na classe a partir do qual o parceiro tem o patamar.
type PartnerTierAt struct {
	ClassLevel int    `json:"classLevel"`
	Tier       string `json:"tier"`
}
