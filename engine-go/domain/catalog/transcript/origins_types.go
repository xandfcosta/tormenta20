package transcript

type Origin struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Benefits    []OriginBenefit   `json:"benefits"`
	UniquePower OriginUniquePower `json:"poderUnico"`
	UID         string            `json:"uid"`
}

type OriginBenefit struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Description string `json:"description,omitempty"`
	Expertise   string `json:"expertise,omitempty"`
	UID         string `json:"uid"`
	PowerUID    string `json:"powerUid,omitempty"`
	PowerPick   string `json:"powerPick,omitempty"`
}

type OriginUniquePower struct {
	ID          string     `json:"id"`
	Modeled     []string   `json:"modeled,omitempty"`
	Unmodeled   string     `json:"unmodeled,omitempty"`
	Name        string     `json:"name"`
	Kind        string     `json:"kind"`
	Description string     `json:"description"`
	Modifiers   []Modifier `json:"modifiers,omitempty"`
	// Choice é o que o poder deixa escolher — a perícia do animal do Amigo Especial (p85) —, gravado sob o id do
	// poder, como a escolha de um poder de classe.
	Choice *PowerChoice `json:"choice,omitempty"`
	// Partner é o parceiro que o poder dá (o animal de estimação do Amigo Especial, p85).
	Partner *PartnerGrant `json:"partner,omitempty"`
}
