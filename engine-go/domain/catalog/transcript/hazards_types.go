package transcript

// Hazard é um perigo do Capítulo 7 (p317-321): a ameaça que não é criatura (ver GLOSSARY, **perigo**).
type Hazard struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Kind é "armadilha", "doenca", "ambiente" ou "complexo".
	Kind     string `json:"kind"`
	BookPage int    `json:"bookPage"`
	UID      string `json:"uid"`
	// Description é a regra em PARÁFRASE, com os números do livro. A regra que mora noutro lugar diz "veja a página N"
	// (o clima, na p267), e a frase vira elo para o livro.
	Description string         `json:"description"`
	Trap        *HazardTrap    `json:"trap,omitempty"`
	Disease     *HazardDisease `json:"disease,omitempty"`
	// Exposures é o dano por rodada de quem fica no perigo do ambiente, uma por forma de ficar nele (a exposição e
	// a imersão total do ácido e da lava); vazio no perigo que não rola dano por rodada.
	Exposures []HazardExposure `json:"exposures,omitempty"`
	// Complex é a ficha do perigo complexo (p320-321): o ND, o objetivo e as ações. O EFEITO é a `Description`.
	Complex *HazardComplex `json:"complex,omitempty"`
}

// HazardComplex é a ficha do perigo complexo, que é uma cena por si só montada sobre o teste estendido.
type HazardComplex struct {
	ND        float64          `json:"nd"`
	Objective string           `json:"objective"`
	Actions   []HazardAction   `json:"actions"`
	Clock     *HazardClockSpec `json:"clock,omitempty"`
	Counters  []HazardCounter  `json:"counters"`
	Lengths   []HazardLength   `json:"lengths,omitempty"`
	// Foresees é o que a ficha prevê para o fim do relógio ou para cada falha, só para o mestre.
	Foresees string `json:"foresees,omitempty"`
}

// HazardAction é uma ação do perigo complexo: o nome, a perícia e a CD, e o que ela faz, em paráfrase. Sem perícia,
// ela não tem teste; Varies diz que a CD — ou, sem perícia, a própria perícia — varia ("Sobrevivência ou Outras,
// CD varia", "varia").
type HazardAction struct {
	Name        string `json:"name"`
	Test        string `json:"test,omitempty"`
	DC          int    `json:"dc,omitempty"`
	Varies      bool   `json:"varies,omitempty"`
	Description string `json:"description"`
}

// HazardExposure é uma forma de ficar no perigo do ambiente e o dano que ela causa por rodada. Kind fica vazio
// quando o livro não diz o tipo (o ácido: "pontos de dano"), e não se adivinha. Lingers diz que o dano persiste uma
// rodada depois de sair.
type HazardExposure struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Dice    string `json:"dice"`
	Kind    string `json:"kind,omitempty"`
	Lingers bool   `json:"lingers,omitempty"`
}

// HazardTrap é a ficha da armadilha (p317): o que ela causa, a resistência, as CDs para achá-la e desarmá-la e o ND.
type HazardTrap struct {
	ND float64 `json:"nd"`
	// Magical é o nome em ITÁLICO do livro: a armadilha é mágica e Dissipar Magia a anula.
	Magical bool           `json:"magical,omitempty"`
	Damage  []HazardDamage `json:"damage,omitempty"`
	// Area é quem ela alcança, quando não é só quem a disparou ("todas as criaturas a até 3m").
	Area string      `json:"area,omitempty"`
	Save *HazardSave `json:"save,omitempty"`
	// Rounds é o dado de quantas rodadas o dano se repete, vazio na armadilha que causa o dano uma vez só: os 2d4
	// do Gás Venenoso.
	Rounds string `json:"rounds,omitempty"`
	// Investigation e Thievery são as CDs de Investigação (achar) e de Ladinagem (desarmar).
	Investigation int `json:"investigation"`
	Thievery      int `json:"thievery"`
}

// HazardDamage é uma parcela do dano da armadilha.
type HazardDamage struct {
	Dice string `json:"dice"`
	Kind string `json:"kind,omitempty"`
}

// HazardSave é a resistência da vítima: o teste, a CD, e o que passar faz ("evita", "reduz à metade").
type HazardSave struct {
	Test   string `json:"test"`
	DC     int    `json:"dc"`
	Effect string `json:"effect"`
}

// HazardDisease é a ficha da doença (p318): o contágio, a CD de Fortitude e os efeitos, um por falha seguida.
type HazardDisease struct {
	Contagion string   `json:"contagion"`
	DC        int      `json:"dc"`
	Effects   []string `json:"effects"`
}

// O QUE O ABRIR DA MESA MONTA (ver GLOSSARY, **perigo complexo aberto**): o relógio, as contagens, os tamanhos e o que
// a ficha prevê. Cada número carrega o trecho do livro (`Book`) que o diz, e o auditor confere os dois.

// HazardClockSpec é o relógio de rodadas: um número fixo (Rounds) ou um dado que o app rola ao abrir (Dice).
type HazardClockSpec struct {
	Rounds int    `json:"rounds,omitempty"`
	Dice   string `json:"dice,omitempty"`
	Book   string `json:"book"`
}

// HazardCounter é uma contagem que o Abrir monta como teste estendido: o nome, as ações que a alimentam, se é de
// cada um da fila, os sucessos exigidos (zero: sem exigido), se três falhas são a falha total, as marcas que o
// mestre põe nela (Marks: "sucesso", "duplo", "falha" — escritas, e não deduzidas, por decisão do dono), o trecho do
// livro que faz o sucesso por 10 contar dois (DoubleBook, onde há o "duplo"), o efeito dos sucessos no relógio e as
// faixas do desfecho.
type HazardCounter struct {
	Name       string           `json:"name"`
	Actions    []string         `json:"actions"`
	Each       bool             `json:"each,omitempty"`
	Required   int              `json:"required,omitempty"`
	Failures   bool             `json:"failures,omitempty"`
	Marks      []string         `json:"marks"`
	DoubleBook string           `json:"doubleBook,omitempty"`
	Book       string           `json:"book,omitempty"`
	ClockStep  *HazardClockStep `json:"clockStep,omitempty"`
	Bands      []HazardBand     `json:"bands,omitempty"`
}

// HazardClockStep é o que os sucessos da contagem fazem com o relógio: a cada Every sucessos, Rounds rodadas (+1
// das paredes, −1 do navegar).
type HazardClockStep struct {
	Every  int    `json:"every"`
	Rounds int    `json:"rounds"`
	Book   string `json:"book"`
}

// HazardBand é uma faixa do desfecho: até UpTo sucessos (zero: o resto), o que a ficha prevê.
type HazardBand struct {
	UpTo int    `json:"upTo,omitempty"`
	Says string `json:"says"`
	Book string `json:"book"`
}

// HazardLength é um tamanho que o mestre escolhe ao abrir (a jornada curta, média ou longa) e os sucessos que ele
// exige.
type HazardLength struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Required int    `json:"required"`
	Note     string `json:"note"`
	Book     string `json:"book"`
}

// ActionNamed é a ação da ficha com este nome, ou nil.
func (c HazardComplex) ActionNamed(name string) *HazardAction {
	for i := range c.Actions {
		if c.Actions[i].Name == name {
			return &c.Actions[i]
		}
	}
	return nil
}
