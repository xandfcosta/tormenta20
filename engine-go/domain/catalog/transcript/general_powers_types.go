package transcript

type GeneralPower struct {
	ID            string         `json:"id"`
	Kind          string         `json:"kind"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Prerequisites []Prerequisite `json:"prerequisites,omitempty"`
	BookPage      int            `json:"bookPage"`
	UID           string         `json:"uid"`
	Modifiers     []Modifier     `json:"modifiers,omitempty"`
	MinLevel      int            `json:"minLevel,omitempty"`
	Choice        *PowerChoice   `json:"choice,omitempty"`
	SpellAugment  *SpellAugment  `json:"spellAugment,omitempty"`
	// Partner é o parceiro que o poder dá (o Parceiro, p130). No poder geral, o patamar conta o nível do
	// personagem, porque não há classe que o conceda.
	Partner *PartnerGrant `json:"partner,omitempty"`
}
