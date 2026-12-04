package transcript

type GrantedPower struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Gods são os ids dos deuses que concedem o poder — a coluna "Devoto de" da tabela da p127. A lista de poderes
	// de um deus é derivada daqui.
	Gods        []string `json:"gods"`
	Action      string   `json:"action"`
	PMCost      PMCost   `json:"pmCost"`
	Uses        *string  `json:"uses"`
	Description string   `json:"description"`
	// Kind é a família do poder (ataque, defesa, sentido…), dada só aos que o motor alcançava antes de os
	// concedidos virarem uma lista só.
	Kind          string         `json:"kind,omitempty"`
	BookPage      int            `json:"bookPage"`
	UID           string         `json:"uid"`
	NaturalWeapon *NaturalWeapon `json:"naturalWeapon,omitempty"`
	Modifiers     []Modifier     `json:"modifiers,omitempty"`
}
