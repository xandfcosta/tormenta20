package transcript

type GrantedPower struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Gods são os ids dos deuses que concedem o poder — a coluna "Devoto de" da tabela da p127. A lista de poderes
	// de um deus é derivada daqui.
	Gods          []string       `json:"gods"`
	Action        string         `json:"action"`
	PMCost        PMCost         `json:"pmCost"`
	Uses          *string        `json:"uses"`
	Description   string         `json:"description"`
	BookPage      int            `json:"bookPage"`
	UID           string         `json:"uid"`
	NaturalWeapon *NaturalWeapon `json:"naturalWeapon,omitempty"`
	Modifiers     []Modifier     `json:"modifiers,omitempty"`
	// Choice e Partner são o parceiro que o poder concedido dá, como nos de classe: o cadáver do Zumbificar é um
	// parceiro iniciante do tipo escolhido (p136). A escolha mora sob o `ID` do poder.
	Choice  *PowerChoice  `json:"choice,omitempty"`
	Partner *PartnerGrant `json:"partner,omitempty"`
	// WordedEffects são os sentidos e as imunidades que o poder dá — ver `WordedEffect`.
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
}
