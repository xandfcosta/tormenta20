package transcript

// PartnerType é um tipo de parceiro da p260-261 — combatente, guardião, perseguidor… —, com o que ele dá ao
// personagem que ajuda em cada patamar. O `ID` é o da opção que o poder oferece na escolha de tipo
// (`Choice.Kind: "companion"`), ou o tipo fixo do poder (`PartnerGrant.Type`).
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

// PartnerGrant é o que um poder faz com parceiros (p260). O que DÁ um traz os níveis em que ele muda de patamar
// (na classe que concede o poder, ou do personagem no poder geral), e o tipo sai da escolha do poder ou do
// `Type`. O que APRIMORA o parceiro de outro poder traz esse poder e o que dá a
// ele: "second-type" (o Companheiro Animal Aprimorado e o Mágico) ou "doubled" (o Lendário, p62). Ver
// `engine.PartnersOf`.
type PartnerGrant struct {
	Tiers []PartnerTierAt `json:"tiers,omitempty"`
	// Type é o tipo quando ele não é escolha: o Homúnculo é sempre ajudante (p69).
	Type     string `json:"type,omitempty"`
	Upgrades string `json:"upgrades,omitempty"`
	Gives    string `json:"gives,omitempty"`
}

// PartnerTierAt é o nível a partir do qual o parceiro tem o patamar: na classe que concede o poder, ou o do
// personagem no poder geral.
type PartnerTierAt struct {
	ClassLevel int    `json:"classLevel"`
	Tier       string `json:"tier"`
}
