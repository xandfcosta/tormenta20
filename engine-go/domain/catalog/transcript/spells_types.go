package transcript

type Spell struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Circle       int            `json:"circle"`
	School       string         `json:"school"`
	Execution    string         `json:"execution"`
	Range        string         `json:"range"`
	Targeting    string         `json:"targeting"`
	Duration     string         `json:"duration"`
	SaveType     string         `json:"saveType"`
	Resistance   *string        `json:"resistance"`
	Components   []string       `json:"components"`
	Classes      []string       `json:"classes"`
	BaseEffect   string         `json:"baseEffect"`
	Augments     []SpellAugment `json:"augments"`
	BookPage     int            `json:"bookPage"`
	UID          string         `json:"uid"`
	Buff         *SpellBuff     `json:"buff,omitempty"`
	DurationNote string         `json:"durationNote,omitempty"`
	// As notas são o texto do livro onde o campo não tem como dizer: o `Execution` é o custo de
	// ação que o motor cobra, e "1 hora" não é um deles.
	// DurationText é o texto do livro onde a `DurationNote`, que o motor lê, diverge dele.
	DurationText   string `json:"durationText,omitempty"`
	ExecutionNote  string `json:"executionNote,omitempty"`
	RangeNote      string `json:"rangeNote,omitempty"`
	ResistanceNote string `json:"resistanceNote,omitempty"`
	// Rolls é o dado que a magia rola ao ser conjurada — ver `book.Spell.Rolls`.
	Rolls []SpellRoll `json:"rolls,omitempty"`
	// TurnRoll é o dado da vez — ver `book.Spell.TurnRoll`.
	TurnRoll *SpellTurnRoll `json:"turnRoll,omitempty"`
	// Actions são as ações da magia em vigor — ver `book.Spell.Actions`.
	Actions *SpellActions `json:"actions,omitempty"`
	// Lingering é o que a magia deixa no alvo — ver `book.Spell.Lingering`.
	Lingering *SpellLingering `json:"lingering,omitempty"`
	// Partner é o parceiro que a magia traz enquanto dura — ver `book.Spell.Partner`.
	Partner *SpellPartner `json:"partner,omitempty"`
}

// SpellPartner é o parceiro que a magia traz — ver `book.SpellPartner`.
type SpellPartner struct {
	// Types são os tipos que ela oferece a quem conjura, pelo id do `PartnerType`; o "montaria" do livro é aberto nas
	// espécies. Vazio na que os oferece por variedade.
	Types []string `json:"types,omitempty"`
	Tier  string   `json:"tier,omitempty"`
	// Varieties são as variedades do parceiro (ver GLOSSARY, **variedade do parceiro**), cada uma com os tipos dela.
	// VarietyLabel é o nome do que quem conjura escolhe para ter uma ("elemento"), vazio na magia em que quem a diz é o
	// aprimoramento (`SpellPartnerChange.Variety`), e a primeira é a de quem não usa nenhum.
	Varieties    []PartnerVariety `json:"varieties,omitempty"`
	VarietyLabel string           `json:"varietyLabel,omitempty"`
	// Groups são os grupos da magia que se escolhe pela QUANTIDADE (o tamanho do Animar Objetos, p179): quem conjura diz
	// o grupo, no lugar da variedade, e quantos parceiros de cada tipo das variedades dele.
	Groups []PartnerGroup `json:"groups,omitempty"`
	// Commanded diz que quem conjurou pode mandar o parceiro ajudar outra criatura, e chamá-lo de volta.
	Commanded bool `json:"commanded,omitempty"`
	// Always é o tipo que vem com o escolhido (o destruidor do elemental), e AlwaysGives o que ele dá nesta magia no
	// lugar do que o tipo dá, com "{dano}" no lugar do dano da variedade.
	Always      string `json:"always,omitempty"`
	AlwaysGives string `json:"alwaysGives,omitempty"`
	// OutsideLimit é o parceiro que não conta no limite, e Size o porte dele quando é montaria, no lugar do da espécie.
	OutsideLimit bool   `json:"outsideLimit,omitempty"`
	Size         string `json:"size,omitempty"`
	// Raises diz que a magia também se usa num parceiro que o personagem já tem, e sobe um tipo dele em um patamar
	// (o Despertar Consciência, p190).
	Raises bool `json:"raises,omitempty"`
	// Lasts é quanto o parceiro fica, na magia cuja duração não o diz: a instantânea acaba, e o servo fica.
	Lasts string `json:"lasts,omitempty"`
	// MayOnlyObey diz que o parceiro pode não acompanhar quem conjurou, e Sacrificed que ele pode ser destruído para
	// evitar todo o dano, uma vez por rodada.
	MayOnlyObey bool `json:"mayOnlyObey,omitempty"`
	Sacrificed  bool `json:"sacrificed,omitempty"`
	// RidingSkill é a perícia que vale no lugar de Cavalgar nesta montaria, vazia quando é a própria Cavalgar.
	RidingSkill string `json:"ridingSkill,omitempty"`
	// Animal diz que o parceiro é um animal (`PartnerGrant.Animal`).
	Animal bool `json:"animal,omitempty"`
	// Note é o que a magia dá ao parceiro além do tipo e o motor não soma.
	Note string `json:"note,omitempty"`
}

// PartnerPicking é como quem conjura diz o parceiro da magia.
type PartnerPicking int

const (
	// PickedByType é a magia que pergunta só o tipo, ou o parceiro a melhorar (`SpellPartner.Raises`).
	PickedByType PartnerPicking = iota
	// PickedByVariety é a que pergunta a variedade e o tipo dentro dela (o elemental, p185), e PickedByAugment a em que
	// quem diz a variedade é o aprimoramento (o servo, p206).
	PickedByVariety
	PickedByAugment
	// PickedByCount é a que pergunta o grupo e quantos de cada tipo (os objetos animados, p179).
	PickedByCount
)

// PickedBy é como a magia pergunta pelo parceiro. A folha monta os campos por ele e a regra confere a escolha por ele, em
// vez de cada uma deduzir de que campos do verbete estão preenchidos.
//
//	book.SpellByID("animar-objetos").Partner.PickedBy() // PickedByCount
func (p SpellPartner) PickedBy() PartnerPicking {
	switch {
	case len(p.Groups) > 0:
		return PickedByCount
	case p.VarietyLabel != "":
		return PickedByVariety
	case len(p.Varieties) > 0:
		return PickedByAugment
	}
	return PickedByType
}

// PartnerVariety é uma variedade do parceiro da magia: um elemental (p185) ou um morto-vivo (p206). Nature é o que ele é
// ("carniçal") e Named o mesmo com o artigo ("o carniçal").
type PartnerVariety struct {
	ID string `json:"id"`
	// Name é o da opção de quem a escolhe ("Fogo"), vazio na que o aprimoramento diz.
	Name   string `json:"name,omitempty"`
	Nature string `json:"nature"`
	Named  string `json:"named"`
	// Tier é o patamar dela, vazio na magia que o diz para todas, e Damage o dano que ela causa.
	Tier   string   `json:"tier,omitempty"`
	Damage string   `json:"damage,omitempty"`
	Types  []string `json:"types"`
	// Size é o porte da montaria dela, no lugar do da espécie, e Stats os números que a mesa usa e a ficha só escreve
	// (a Força, a Destreza e os PV do objeto animado).
	Size  string `json:"size,omitempty"`
	Stats string `json:"stats,omitempty"`
}

// PartnerGroup são as variedades que dividem um máximo por conjuração ("Até 8 Minúsculos ou Pequenos").
type PartnerGroup struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Most      int      `json:"most"`
	Varieties []string `json:"varieties"`
}

// SpellPartnerChange é o que o aprimoramento faz com o parceiro da magia — ver `book.SpellPartnerChange`.
type SpellPartnerChange struct {
	Tier string `json:"tier,omitempty"`
	// Count são quantos parceiros a conjuração traz, cada um de um tipo diferente; zero não mexe.
	Count int `json:"count,omitempty"`
	// TypesEach são quantos tipos o parceiro recebe, além do que vem sempre; zero não mexe. EveryVariety traz um parceiro
	// de cada variedade, e quem conjura diz se cada um ajuda a si ou a um aliado.
	TypesEach    int  `json:"typesEach,omitempty"`
	EveryVariety bool `json:"everyVariety,omitempty"`
	// Variety é a variedade que a conjuração traz no lugar da primeira (`SpellPartner.Varieties`).
	Variety string `json:"variety,omitempty"`
	// SizeSteps são as categorias de tamanho que cada repetição soma à montaria.
	SizeSteps int `json:"sizeSteps,omitempty"`
	// MaxPmPenalty é a penalidade de PM (p224) do parceiro permanente: quanto o PM máximo cai enquanto ele fica.
	MaxPmPenalty int `json:"maxPmPenalty,omitempty"`
	// Permanent põe a duração em permanente, e None é o aprimoramento com que a magia não traz parceiro (o mensageiro).
	Permanent bool `json:"permanent,omitempty"`
	// HalfLevelMost limita os parceiros desta magia na ficha, com os que já estão nela, à metade do nível.
	HalfLevelMost bool `json:"halfLevelMost,omitempty"`
	None          bool `json:"none,omitempty"`
}

// SpellLingering é o que a magia deixa no alvo — ver `book.SpellLingering`.
type SpellLingering struct {
	// At é o momento: "inicio" ou "fim" do turno de quem foi atingido.
	At    string      `json:"at"`
	Rolls []SpellRoll `json:"rolls"`
	// Turns são quantos turnos de quem foi atingido a marca dura: os dois da Flecha, as 5 rodadas do Círculo. Zero
	// é até o mestre a tirar — a Ilusão sustentada, as chamas que alguém apaga.
	Turns int `json:"turns,omitempty"`
	// RepeatsSave diz que quem está sob a marca repete a resistência antes do dado (a Vontade da Ilusão).
	RepeatsSave bool `json:"repeatsSave,omitempty"`
	// Burning diz que a marca SÃO as chamas da condição Em Chamas, com o dado dela no lugar do 1d6 (p394).
	Burning bool `json:"burning,omitempty"`
}

// SpellActions são as ações da magia em vigor — ver `book.SpellActions`.
type SpellActions struct {
	// OncePerTurn é o "uma vez por turno" do livro, que vale para a magia inteira e não para cada opção.
	OncePerTurn bool          `json:"oncePerTurn,omitempty"`
	Options     []SpellAction `json:"options"`
}

// SpellAction é uma opção — ver `book.SpellAction`.
type SpellAction struct {
	Name   string      `json:"name"`
	Action string      `json:"action"`
	Rolls  []SpellRoll `json:"rolls,omitempty"`
	// CastRoll diz que a opção rola o dado da conjuração, e não um dela: o dardo da Lança Ígnea causa "o efeito
	// normal da magia".
	CastRoll bool `json:"castRoll,omitempty"`
	// Save é a resistência escrita da opção, quando ela tem uma própria (as tempestades da Fúria); vazia, vale a
	// da magia. Note é o que o dado não diz: a área, quem é atingido, a condição.
	Save string `json:"save,omitempty"`
	Note string `json:"note,omitempty"`
	// Ends diz que a opção termina a magia: a energia mista do Relâmpago "consome toda a energia da magia".
	Ends bool `json:"ends,omitempty"`
	// Maneuver é a manobra do livro (p234) que a opção faz em vez de rolar dado, e Skill e Bonus o que soma ao
	// d20 dela: o Agarrar e o Empurrar da Mão Poderosa são manobras com o Misticismo de quem conjurou mais 10
	// (p198). Vazio na opção que rola dado.
	Maneuver string `json:"maneuver,omitempty"`
	Skill    string `json:"skill,omitempty"`
	Bonus    int    `json:"bonus,omitempty"`
}

// SpellTurnRoll é o dado da vez — ver `book.SpellTurnRoll`.
type SpellTurnRoll struct {
	// At é o momento: "inicio" ou "fim" do turno de quem conjurou.
	At string `json:"at"`
	// Versions são as versões que se excluem, cada uma com as parcelas dela: o Manto de Luz e o de Trevas,
	// escolhidos ao aprender (p197). A magia de uma versão só tem uma, sem nome.
	Versions []SpellTurnVersion `json:"versions"`
}

// SpellTurnVersion é uma versão do dado da vez — ver `book.SpellTurnVersion`.
type SpellTurnVersion struct {
	Name  string      `json:"name,omitempty"`
	Rolls []SpellRoll `json:"rolls"`
}

// SpellRoll é uma parcela do dado da magia — ver `book.SpellRoll`.
type SpellRoll struct {
	Dice string `json:"dice"`
	Kind string `json:"kind,omitempty"`
	Note string `json:"note,omitempty"`
}

type SpellAugment struct {
	PMCost         int    `json:"pmCost"`
	Kind           string `json:"kind"`
	Description    string `json:"description"`
	Exclusive      bool   `json:"exclusive,omitempty"`
	RequiresCircle int    `json:"requiresCircle,omitempty"`
	ClassOnly      string `json:"classOnly,omitempty"`
	// WhenPicked é a opção da escolha do poder sem a qual o aprimoramento não existe — ver `book.SpellAugment`.
	WhenPicked string `json:"whenPicked,omitempty"`
	Cantrip    bool   `json:"truque,omitempty"`
	Sustains   *bool  `json:"sustains,omitempty"`
	// ReplacesTheBuff é o aprimoramento que troca o efeito inteiro, e o bônus da magia não vale com ele — ver
	// `book.SpellAugment`.
	ReplacesTheBuff bool   `json:"replacesTheBuff,omitempty"`
	Execution       string `json:"execution,omitempty"`
	// Adds, Rolls e ChangesTheRoll são o que o aprimoramento faz com o dado da magia — ver `book.SpellAugment`.
	Adds           []SpellRoll `json:"adds,omitempty"`
	Rolls          []SpellRoll `json:"rolls,omitempty"`
	ChangesTheRoll bool        `json:"changesTheRoll,omitempty"`
	// Actions e Charges são as ações que o aprimoramento dá — ver `book.SpellAugment`.
	Actions *SpellActions `json:"actions,omitempty"`
	Charges int           `json:"charges,omitempty"`
	// ManeuverBonus é o bônus que o aprimoramento põe nas opções que são manobra — ver `book.SpellAugment`.
	ManeuverBonus int `json:"maneuverBonus,omitempty"`
	// LingerAdds é o que o aumento soma ao dado que a magia deixa no alvo — ver `book.SpellAugment`.
	LingerAdds []SpellRoll `json:"lingerAdds,omitempty"`
	// Partner é o que o aprimoramento faz com o parceiro da magia — ver `book.SpellAugment`.
	Partner *SpellPartnerChange `json:"partner,omitempty"`
}

type SpellBuff struct {
	Modifiers     []Modifier     `json:"modifiers"`
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
	DefaultScope  string         `json:"defaultScope,omitempty"`
	Choices       []BuffChoice   `json:"choices,omitempty"`
}

// BuffChoice é uma das versões entre as quais quem conjura escolhe, e só a escolhida vale: "efeitos nocivos mentais ou
// físicos, à sua escolha" (Invulnerabilidade, p195).
type BuffChoice struct {
	ID string `json:"id"`
	// Label é a opção na tela ("Mental"), e Name a versão por extenso ("Proteção mental").
	Label         string         `json:"label"`
	Name          string         `json:"name"`
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
}
