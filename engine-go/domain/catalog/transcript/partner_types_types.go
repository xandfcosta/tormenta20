package transcript

// PartnerType é um tipo de parceiro da p260-261 — combatente, guardião, perseguidor… —, com o que ele dá ao
// personagem que ajuda em cada patamar. O `ID` é o da opção que o poder oferece na escolha de tipo
// (`Choice.Kind: "companion"`), ou o tipo fixo do poder (`PartnerGrant.Type`).
type PartnerType struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	BookPage int           `json:"bookPage"`
	Tiers    []PartnerTier `json:"tiers"`
	// Mount diz que o tipo é uma espécie de montaria (p262): o benefício dela só vale montado.
	Mount *PartnerMount `json:"mount,omitempty"`
	// Special é o PARCEIRO ESPECIAL: sem tipo da p260 nem patamar, e fora do limite — o escudeiro e o pajem (p54), o
	// animal de estimação (p85) e o familiar (p38). O benefício dele é o único patamar, o sem nome.
	Special bool `json:"special,omitempty"`
}

// PartnerMount é o que a espécie de montaria tem além do benefício: o tamanho, que decide quem a monta e entra
// na Furtividade de quem está montado (p261), e a espécie cujos números ela usa — o pônei e o lobo têm os do
// cavalo e do lobo-das-cavernas, com o tamanho Médio (p262).
type PartnerMount struct {
	// Sizes são os portes da espécie, do menor ao maior, na chave do tamanho ("medio", "grande"). O cão de caça
	// tem dois, "médio ou pequeno": monta-se o menor que seja maior que o personagem.
	Sizes  []string `json:"sizes"`
	SameAs string   `json:"sameAs,omitempty"`
}

// PartnerTier é o que o tipo dá num patamar (iniciante, veterano ou mestre). Os modificadores são o que o motor
// soma; o `Unmodeled` é o resto do benefício, em palavras, até a fatia que o soma.
type PartnerTier struct {
	Tier      string     `json:"tier"`
	Modifiers []Modifier `json:"modifiers,omitzero"`
	Unmodeled string     `json:"unmodeled,omitempty"`
	// WordedEffects são os efeitos em texto que ele dá: com o falcão, nunca se fica surpreendido (p38).
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
	// LandMetres e FlyMetres são o deslocamento que a montaria dá a quem a monta: "seu deslocamento muda para
	// 12m" (p262). Zero é o do personagem.
	LandMetres int `json:"landMetres,omitempty"`
	FlyMetres  int `json:"flyMetres,omitempty"`
	// Unrideable é o patamar em que a montaria ainda não se monta: o grifo iniciante é um filhote (p262).
	Unrideable bool `json:"unrideable,omitempty"`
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
	// Modifiers é o que o parceiro deste poder dá além do tipo: os +5 em Cavalgar do cavalo do cavaleiro (p55),
	// ou o +1d6 que a Montaria Corajosa dá à montaria (p54, `Gives: "benefit"`). Na montaria, só vale montado.
	Modifiers []Modifier `json:"modifiers,omitzero"`
	// PresentWhile é a ativação cujo efeito em vigor CHAMA o parceiro: sem ele, a ficha não o tem. É o parceiro que
	// vem e vai — o Antigo Mestre surge por uma cena (p94), o povo da Autoridade Feudal acompanha até o fim da
	// aventura (p54) —, e o gesto Usar grava o efeito com a duração do livro. Vazio no parceiro que está sempre lá.
	PresentWhile string `json:"presentWhile,omitempty"`
	// OutsideLimit é o parceiro que não ocupa vaga e sempre soma, sem ser especial: ele tem patamar (o Antigo
	// Mestre, p94).
	OutsideLimit bool `json:"outsideLimit,omitempty"`
	// Shape é a FORMA que uma ativação dá ao parceiro enquanto o efeito dela vive. Vazio no parceiro sem forma.
	Shape *PartnerShape `json:"shape,omitempty"`
	// Sacrifice é o que o dono SACRIFICA ao sofrer dano para sofrer só metade, escrito para o botão: "o cadáver"
	// do Zumbificar (p136). Vazio no parceiro que não se sacrifica.
	Sacrifice string `json:"sacrifice,omitempty"`
	// Animal diz que o parceiro é um animal, e passá-lo a outro personagem pede Adestramento (p260). A espécie de montaria
	// não precisa dizer.
	Animal bool `json:"animal,omitempty"`
}

// PartnerShape é o tipo a mais que o parceiro ganha enquanto o efeito de `While` vive, no mesmo patamar e na
// mesma vaga: na forma guardiã, o Homúnculo é também guardião iniciante até o fim da cena (p69).
type PartnerShape struct {
	Type  string `json:"type"`
	While string `json:"while"`
}

// PartnerTierAt é o nível a partir do qual o parceiro tem o patamar: na classe que concede o poder, ou o do
// personagem no poder geral.
type PartnerTierAt struct {
	Level int    `json:"level"`
	Tier  string `json:"tier"`
}
