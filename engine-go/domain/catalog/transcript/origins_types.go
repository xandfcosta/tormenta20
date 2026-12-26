package transcript

type Origin struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Benefits    []OriginBenefit   `json:"benefits"`
	UniquePower OriginUniquePower `json:"poderUnico"`
	// StartingItems são os itens da linha `Itens.` do livro, como ele os imprime.
	StartingItems []string `json:"itensIniciais"`
	BookPage      int      `json:"bookPage"`
	// GMDriven é a origem cujos benefícios o MESTRE escolhe (o Amnésico, p86): o livro não imprime lista para ela.
	GMDriven bool   `json:"gmDriven,omitempty"`
	UID      string `json:"uid"`
}

type OriginBenefit struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Description string `json:"description,omitempty"`
	Expertise   string `json:"expertise,omitempty"`
	// Specialty é a especialização que o livro imprime entre parênteses — o "alquimista" de "Ofício (alquimista)".
	// A perícia que o motor treina é a do `Expertise`; a especialização é dado do livro, que o auditor confere.
	Specialty string `json:"specialty,omitempty"`
	UID       string `json:"uid"`
	PowerUID  string `json:"powerUid,omitempty"`
	PowerPick string `json:"powerPick,omitempty"`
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
	// WordedEffects são os sentidos e as imunidades que o poder dá — ver `WordedEffect`.
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
}
