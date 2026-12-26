package transcript

type Activation struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Kind         string  `json:"kind"`
	Action       string  `json:"action"`
	PMCost       PMCost  `json:"pmCost"`
	Uses         *string `json:"uses"`
	RequiresFlag string  `json:"requiresFlag,omitempty"`
	// BookPage só quando o dono não tem página — ver o
	// `book.TestNoActivationRepeatsItsOwnersPage` (ALE-495).
	BookPage    int              `json:"bookPage,omitempty"`
	Grant       *ActivationGrant `json:"grant,omitempty"`
	Cumulative  *CumulativeGrant `json:"cumulative,omitempty"`
	Recovers    *Recovery        `json:"recovers,omitempty"`
	Flag        string           `json:"flag,omitempty"`
	StanceGroup string           `json:"stanceGroup,omitempty"`
	Scaling     *PMScaling       `json:"scaling,omitempty"`
	SkillSpend  *SkillSpend      `json:"skillSpend,omitempty"`
	Rider       *ActivationRider `json:"rider,omitempty"`
	// AllyTarget diz que a habilidade pode ter um aliado como alvo (a Cura pelas Mãos, a Coragem e a Libertação,
	// p82-83): é nela que a Caridade corta 1 PM quando o alvo do uso é um aliado (p83).
	AllyTarget bool `json:"allyTarget,omitempty"`
	// GivesMovement diz que usar a habilidade dá uma ação de movimento a mais no turno (a ajuda do escudeiro, p54).
	GivesMovement bool `json:"givesMovement,omitempty"`
	// HPCost é o PV que o Usar tira de quem usa: a forma guardiã do Homúnculo custa 1d6 PV (p69).
	HPCost *HPCost `json:"hpCost,omitempty"`
	// IncomePerLevel é a renda que o gesto Receber soma ao dinheiro, por nível na classe: o Título dá 20 TO (p55, p80).
	IncomePerLevel int `json:"incomePerLevel,omitempty"`
}

// HPCost é o custo em PV, em dados, e o que ele compra, escrito como a faixa da mesa o lê ("forma guardiã").
type HPCost struct {
	Dice string `json:"dice"`
	Buys string `json:"buys"`
}

// Recovery é o PM que um evento da mesa DEVOLVE ao pool, até o máximo: o Panache (p48)
// recupera 1 PM no acerto crítico ou ao derrubar um inimigo.
type Recovery struct {
	On     string `json:"on"`
	Amount int    `json:"amount"`
}

type ActivationRider struct {
	On        string     `json:"on"`
	Modifiers []Modifier `json:"modifiers,omitempty"`
	PerStep   int        `json:"perStep,omitempty"`
	Doubles   bool       `json:"doubles,omitempty"`
	StepLabel string     `json:"stepLabel,omitempty"`
	Note      string     `json:"note,omitempty"`
}

type SkillSpend struct {
	Kind string `json:"kind"`
	// Attribute é o atributo somado (`add-attribute`) ou o que limita os PM
	// (`per-pm`).
	Attribute string `json:"attribute,omitempty"`
	// Amount é o +10 do `flat` e o +2 por PM do `per-pm`.
	Amount int `json:"amount,omitempty"`
	// SkillsOf limita às perícias da LISTA dessa classe (p74).
	SkillsOf string `json:"skillsOf,omitempty"`
	// Group junta o mesmo poder recebido de duas fontes: "caso receba esta
	// habilidade novamente, seu custo é reduzido em –1 PM" (kliren, p28).
	Group string `json:"group,omitempty"`
	// Skills e Attributes dizem ONDE a troca e os dois d20 valem: nestas
	// perícias, ou nas perícias deste atributo do LIVRO (Palpite Fundamentado:
	// "originalmente baseada em Inteligência ou Sabedoria", p90).
	Skills     []string `json:"skills,omitempty"`
	Attributes []string `json:"attributes,omitempty"`
	// SwapTo é a perícia que o teste passa a usar (`swap`).
	SwapTo string `json:"swapTo,omitempty"`
	// RequiresFlag é a flag que um GESTO levantou e pagou — o Detetive (p91)
	// paga 1 PM uma vez e troca de graça até o fim da cena.
	RequiresFlag string `json:"requiresFlag,omitempty"`
	// Context é o quando do livro que o mestre julga ("para interrogar").
	Context string `json:"context,omitempty"`
	// AnySkill diz que a troca ou os dois d20 valem em QUALQUER perícia — a
	// Fé Guerreira troca qualquer teste por Guerra, em combate.
	AnySkill bool `json:"anySkill,omitempty"`
	// WhenPicked é a opção da escolha do poder sem a qual o gasto não existe: os dois dados do Familiar são do
	// corvo (p38), e o gato não os tem.
	WhenPicked string `json:"whenPicked,omitempty"`
	// NaturalFrom é o "qualquer resultado N ou mais na segunda rolagem será
	// considerado um 20 natural" do rolar de novo (Sorte de Nimb, p48).
	NaturalFrom int `json:"naturalFrom,omitempty"`
	// ChosenWeapon diz que o rolar de novo é do TESTE DE ATAQUE com a arma
	// que o poder escolheu (Mestre em Arma, p66.
	ChosenWeapon bool `json:"chosenWeapon,omitempty"`
	// ChosenSkill diz que o gasto vale nas perícias que o PODER escolheu — o
	// Foco em Perícia (p130.
	ChosenSkill bool `json:"chosenSkill,omitempty"`
}

type ActivationGrant struct {
	Kind      string `json:"kind"`
	Scope     string `json:"scope"`
	Attribute string `json:"attribute,omitempty"`
	// AttributeOnly é a reserva que é SÓ o atributo, mínimo 1 (o Estandarte, p54);
	// sem ele, a reserva é nível + atributo (a Armadura da Honra, p53).
	AttributeOnly bool       `json:"attributeOnly,omitempty"`
	Modifiers     []Modifier `json:"modifiers,omitempty"`
	// WordedEffects são os efeitos em texto do efeito ativo, enquanto ele está em vigor: a imunidade da Liberdade Divina (p134).
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
}

type CumulativeGrant struct {
	On      string           `json:"on"`
	Amount  int              `json:"amount"`
	CapPer  string           `json:"capPer"`
	Targets []ModifierTarget `json:"targets"`
}
