package book

import (
	"slices"
	"sort"
	"strings"
	"sync"

	"t20engine/domain/catalog/transcript"
	"t20engine/domain/engine"
)

type Origin struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Benefits []OriginBenefit `json:"benefits"`
	// UniquePower é o poder exclusivo da origem, e ele NÃO está na lista de
	// benefícios — é um campo à parte no catálogo. Ele conta como um dos dois
	// que a pessoa leva (p85), e esquecê-lo torna o poder da origem inescolhível.
	UniquePower OriginBenefit `json:"poderUnico"`
	BookPage    int           `json:"bookPage"`
	// StartingItems são as frases da linha `Itens.` do livro, como ele as imprime; quem as classifica é o
	// `engine.ParseOriginItem`.
	StartingItems []string `json:"itensIniciais"`
}

type OriginBenefit struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// PowerPick é o TIPO de poder geral que o benefício deixa escolher ("um poder de
	// combate a sua escolha", p91): `combate` ou `tormenta`. Vazio no benefício fixo.
	PowerPick string `json:"powerPick,omitempty"`
	// PowerUID aponta o poder geral que o benefício dá pelo nome (o Sortudo do Artista). Quem o resolve é o
	// `PowerNamedBy`.
	PowerUID string `json:"powerUid,omitempty"`
	// Expertise é a perícia que ele treina. Vazia no benefício que é poder.
	Expertise string `json:"expertise,omitempty"`
	// Choice é o que o poder único deixa escolher (a perícia do animal do Amigo Especial, p85), gravado sob o id
	// dele no `powerChoices`.
	Choice *PowerChoice `json:"choice,omitempty"`
	// WordedEffects são os sentidos e as imunidades que ele dá, que a ficha escreve no bloco dela.
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
}

type ClassPower struct {
	ID          string `json:"id"`
	ClassName   string `json:"className"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// GrantedAtLevel e GrantedByChoice são o que a REGRA DE POSSE lê — o nível
	// que concede, ou a escolha de classe que concede. Eles ficam com os campos
	// de texto porque a pergunta "eu tenho este poder?" e a pergunta "o que ele
	// faz?" são feitas na mesma linha da tela.
	GrantedAtLevel  *int           `json:"grantedAtLevel"`
	GrantedByChoice *GrantByChoice `json:"grantedByChoice"`
	BookPage        int            `json:"bookPage"`
	// Choice é a escolha que o poder pede — o atributo do Aumento de Atributo
	// (p38), o animal do Totem. Ela chega pela concessão que APONTA, porque o
	// `resolvedClassPowers` funde o verbete nela.
	Choice *PowerChoice `json:"choice"`
	// Prerequisites são os pré-requisitos do verbete. A ficha lê os de poder, para
	// recusar a troca de uma escolha da qual outra depende.
	Prerequisites []PowerPrerequisite `json:"prerequisites"`
	// MinLevel é o "Nº nível de <classe>" do pré-requisito: o nível DA CLASSE a partir do qual o
	// poder pode ser escolhido (o Mestre em Escola pede o 8º de arcanista, p38).
	MinLevel int `json:"minLevel"`
	// Boost é o que o poder vende no golpe, por PM (o Golpe Divino, p82): nil no poder que não se paga no
	// ataque. A ficha lê só se ele existe — é a lista que a arma Harmonizada oferece (p165).
	Boost *engine.ClassPowerBoost `json:"boost"`
	// SpellAugment é o preço e o efeito do poder de classe que se paga ao conjurar (a Magia Pungente, p38), como
	// os gerais da p131. Nulo em todos os outros. Ver `PowerAugments`.
	SpellAugment *SpellAugment `json:"spellAugment"`
	// Modifiers são o que o poder faz com a ficha, e é daqui que o `book` pergunta a flag que ele liga.
	Modifiers []engine.Modifier `json:"modifiers"`
	// WordedEffects são os sentidos e as imunidades que ele dá, que a ficha escreve no bloco dela.
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
	// Degrees é o bloco de degraus que o poder vende por PM (o Baluarte, p52): nil no poder sem degrau.
	Degrees *Degrees `json:"degrees"`
}

// PowerPrerequisite é um pré-requisito. `IDs` é "um destes" (o `ID` é um só).
type PowerPrerequisite struct {
	Kind        string   `json:"kind"`
	ID          string   `json:"id"`
	IDs         []string `json:"ids"`
	Expertise   string   `json:"expertise"`
	Attr        string   `json:"attr"`
	Min         int      `json:"min"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
}

// PowerChoice é a escolha de um poder, como o catálogo a escreve.
type PowerChoice struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	// Repeatable é o "você pode escolher este poder várias vezes" do livro.
	Repeatable bool                `json:"repeatable"`
	Options    []PowerChoiceOption `json:"options"`
	// CountAttribute diz que a escolha toma VÁRIAS opções sem gastar vaga, e
	// quantas: o atributo sem temporários, mínimo 1 — as perícias do
	// Especialista, p73 (ALE-501).
	CountAttribute string `json:"countAttribute"`
	// Count é o número fixo de opções DISTINTAS: as duas perícias da
	// Deformidade, e as três escolas das Magias do bardo e do druida (p44, p61).
	// SwapFor é o que pode tomar o lugar de UMA delas ("tormenta-power", p24).
	Count   int    `json:"count"`
	SwapFor string `json:"swapFor"`
	// CountLevels são os níveis da classe em que se ganha uma escolha, e cada
	// opção pode se repetir — o Explorador (p50, ALE-503).
	CountLevels []int `json:"countLevels"`
	// Exclude são as opções que o livro tira da lista — Luta e Pontaria no
	// Foco em Perícia (p130).
	Exclude []string `json:"exclude"`
	// RequiresProficiency diz que a arma escolhida pede proficiência: o Foco
	// em Arma (p128), e não a Especialização em Arma (p65).
	RequiresProficiency bool `json:"requiresProficiency"`
	// AmongPicksOf é o poder cujas escolhas limitam esta: o Mestre em Escola escolhe uma escola que o
	// Especialista em Escola já escolheu (p38).
	AmongPicksOf string `json:"amongPicksOf,omitempty"`
	// PairsWith é o poder cujas escolhas esta COMPLETA: a escolha é o par "escolha dele:opção desta" — o
	// companheiro e o tipo novo do Companheiro Animal Aprimorado (p62). Ver `PairOptions`.
	PairsWith string `json:"pairsWith,omitempty"`
	// GrantsSpellAttribute diz que a escolha ENSINA magia, e qual atributo a conjura: a opção é a magia, pelo
	// nome na `Note` dela.
	GrantsSpellAttribute string `json:"grantsSpellAttribute,omitempty"`
}

type PowerChoiceOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Note é o que a opção carrega além do nome; na escolha que ensina magia, o NOME da magia.
	Note string `json:"note,omitempty"`
	// NaturalWeapon diz que a opção é uma arma natural, que só vale para quem a tem.
	NaturalWeapon bool `json:"naturalWeapon,omitempty"`
	// MinLevel é o nível da classe a partir do qual a opção vale.
	MinLevel int `json:"minLevel"`
}

// PairOption é um par que a escolha em PAR oferece: o valor que a ficha grava e o rótulo da tela.
type PairOption struct {
	Value string
	Label string
}

// PairOptions são os pares que a escolha em PAR oferece à ficha cujas escolhas no outro poder são `owned`: um por
// escolha dele e opção desta que ela ainda não é — "Guardião → Fortão" (decisão do dono). É a lista que a tela
// desenha, e a ficha e a semente conferem por pertença a ela. A escolha do outro poder se nomeia pelas opções
// DELE: as desta podem não incluí-la, e o Mágico só oferece os tipos mágicos.
//
//	ClassPowers()["class.druida.companheiro-animal-aprimorado"].Choice.PairOptions([]string{"guardiao"})
//	// [{guardiao:ajudante Guardião → Ajudante} …]
func (c PowerChoice) PairOptions(owned []string) []PairOption {
	names := map[string]string{}
	if of, known := ClassPowers()[c.PairsWith]; known && of.Choice != nil {
		for _, o := range of.Choice.Offered() {
			names[o.ID] = o.Name
		}
	}
	out := []PairOption{}
	for _, mine := range owned {
		for _, o := range c.Offered() {
			if o.ID == mine {
				continue
			}
			out = append(out, PairOption{Value: mine + ":" + o.ID, Label: names[mine] + " → " + o.Name})
		}
	}
	return out
}

// Offered são as opções que a escolha oferece. A lista do catálogo, quando ele
// a escreve; para a escolha de ARMA (Especialização em Arma, p65), as armas do
// catálogo de itens; para a de perícia, as perícias do livro; para a de
// proficiência, as categorias do livro; para a de magia, o acervo de magias — escrevê-las de novo no verbete seria a
// segunda cópia de uma lista que já tem dono.
//
//	ClassPowers()["class.guerreiro.especializacao-em-arma"].Choice.Offered()
//	// [{adaga Adaga} {alabarda Alabarda} …]
func (c PowerChoice) Offered() []PowerChoiceOption {
	if len(c.Options) == 0 && (c.Kind == "expertise" || c.Kind == "trained-expertise" || c.Kind == "untrained-expertise") {
		out := []PowerChoiceOption{}
		for _, e := range Expertises() {
			if !slices.Contains(c.Exclude, e.Name) {
				out = append(out, PowerChoiceOption{ID: e.Name, Name: e.Name})
			}
		}
		return out
	}
	// A de MAGIA (Foco em Magia, p131) sai do acervo de magias; quem filtra as
	// do grimório da ficha é a tela.
	if c.Kind == "spell" {
		out := []PowerChoiceOption{}
		for _, spell := range Catalogs().Spells {
			out = append(out, PowerChoiceOption{ID: spell.ID, Name: spell.Name})
		}
		return out
	}
	// A de ESCOLA (as Magias do bardo e do druida, p44 e p61) sai do catálogo
	// das escolas.
	if c.Kind == "school" {
		out := []PowerChoiceOption{}
		for _, school := range SpellSchools() {
			out = append(out, PowerChoiceOption{ID: school.ID, Name: school.Name})
		}
		return out
	}
	// A de PROFICIÊNCIA (p129) sai das categorias do livro, menos as que o
	// verbete não oferece.
	if c.Kind == "proficiency" {
		out := []PowerChoiceOption{}
		for _, cat := range ProficiencyCategories {
			if !slices.Contains(c.Exclude, cat.Key) {
				out = append(out, PowerChoiceOption{ID: cat.Key, Name: cat.Label})
			}
		}
		return out
	}
	if len(c.Options) > 0 || c.Kind != "weapon" {
		return c.Options
	}
	out := []PowerChoiceOption{}
	for _, item := range Catalogs().Items {
		// O item COMPOSTO é a arma específica do capítulo 8 (a Avalanche, p337):
		// ela herda a forma da arma mundana e por isso tem `Weapon`, mas "escolha
		// uma arma" é o tipo — a espada longa, e não uma espada encantada.
		if item.Weapon != nil && item.ComposedOf == nil {
			out = append(out, PowerChoiceOption{ID: item.ID, Name: item.Name})
		}
	}
	// "Escolha uma arma" (p128). A arma natural só o Foco em Arma alcança, por decisão do dono.
	if c.RequiresProficiency {
		out = append(out, naturalWeaponOptions()...)
	}
	return out
}

// OptionName é o nome da opção `id` na tela, ou o próprio id quando a escolha não a oferece.
//
//	ClassPowers()["class.arcanista.familiar"].Choice.OptionName("falcao") // "Falcão"
func (c PowerChoice) OptionName(id string) string {
	for _, o := range c.Offered() {
		if o.ID == id {
			return o.Name
		}
	}
	return id
}

// naturalWeaponOptions são as armas naturais do livro, com a fonte como id: é o escopo da carta.
func naturalWeaponOptions() []PowerChoiceOption {
	out := []PowerChoiceOption{}
	add := func(id string, weapon *namedNaturalWeapon) {
		if weapon != nil {
			out = append(out, PowerChoiceOption{ID: id, Name: weapon.Name, NaturalWeapon: true})
		}
	}
	for key, race := range RaceTraitsByKey() {
		if key != race.ID {
			continue
		}
		for _, ability := range race.Abilities {
			add(ability.ID, ability.NaturalWeapon)
		}
	}
	for id, power := range GeneralPowers() {
		add(id, power.NaturalWeapon)
	}
	for _, power := range transcript.GrantedPowers {
		if power.NaturalWeapon != nil {
			add(power.ID, &namedNaturalWeapon{Name: power.NaturalWeapon.Name})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID < out[b].ID })
	return out
}

// namedNaturalWeapon é o que a escolha lê da arma natural: o nome. A conta é do motor.
type namedNaturalWeapon struct {
	Name string `json:"name"`
}

// GrantByChoice é a escolha de classe que destrava o poder: o campo e o valor que, escolhidos, o concedem. É o
// tipo do livro, sem cópia.
type GrantByChoice = transcript.ChoiceGrant

// ForEngine traduz o verbete para a forma que a REGRA DE POSSE lê.
//
// A ponte mora aqui e não em quem pergunta porque ela já tinha DOIS lugares
// para estar — a aba Poderes e o caso de uso que sobe o bônus cumulativo —, e
// o motor é puro: ele não pode importar este pacote, então alguém tem de
// atravessar. Um campo novo em `ClassPower` que não atravesse some em silêncio,
// que é o mesmo defeito que a sombra do `Modifier` já custou.
func (p ClassPower) ForEngine() *engine.ClassPower {
	out := &engine.ClassPower{
		ID: p.ID, ClassName: p.ClassName, Name: p.Name, GrantedAtLevel: p.GrantedAtLevel,
		// O MÍNIMO viaja porque é ele que corta o poder ESCOLHIDO abaixo do nível na
		// classe; sem ele, a ficha dava o poder que o motor não somava.
		MinLevel: p.MinLevel,
	}
	if p.GrantedByChoice != nil {
		out.GrantedByChoice = &engine.GrantedByChoice{
			Field: p.GrantedByChoice.Field, Value: p.GrantedByChoice.Value,
		}
	}
	return out
}

type GeneralPower struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Description string `json:"description"`
	BookPage    int    `json:"bookPage"`
	// Choice é a escolha que o poder geral pede — a perícia do Foco em Perícia,
	// a arma do Foco em Arma (p128-130, ALE-510).
	Choice *PowerChoice `json:"choice"`
	// Prerequisites, como no poder de classe.
	Prerequisites []PowerPrerequisite `json:"prerequisites"`
	// MinLevel é o "Nº nível de personagem" do pré-requisito (o Ao Sabor do Destino pede o 6º).
	MinLevel int `json:"minLevel"`
	// RequiresPower e RequiresOtherPowers são o pré-requisito do poder da Tormenta (p136-137): o poder pelo id, e quantos
	// OUTROS poderes da Tormenta ele pede.
	RequiresPower       string `json:"requiresPower"`
	RequiresOtherPowers int    `json:"requiresOtherPowers"`
	// SpellAugment é o preço e o efeito do poder que é aprimoramento (p131), que
	// se escolhe ao conjurar. Nulo em todos os outros. Ver `PowerAugments`.
	SpellAugment *SpellAugment `json:"spellAugment"`
	// NaturalWeapon é a arma natural que o poder da Tormenta dá (p137).
	NaturalWeapon *namedNaturalWeapon `json:"naturalWeapon"`
	// WordedEffects são os sentidos e as imunidades que ele dá, que a ficha escreve no bloco dela.
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
}

// PowerWithChoice é o poder de id dado quando ele pede escolha, de CLASSE ou
// GERAL, na forma que a máquina de escolha lê: o nome, a escolha e o nível que
// o concede. O geral nunca é concedido por nível.
//
//	PowerWithChoice("foco-em-pericia") // {Name: "Foco em Perícia", Choice: perícia treinada}
func PowerWithChoice(id string) (ClassPower, bool) {
	if power, found := ClassPowers()[id]; found {
		return power, power.Choice != nil
	}
	general, found := GeneralPowers()[id]
	if !found || general.Choice == nil {
		if granted, chooses := grantedWithChoice(id); chooses {
			return granted, true
		}
		return originUniqueWithChoice(id)
	}
	return ClassPower{
		ID: general.ID, Name: general.Name, Description: general.Description,
		BookPage: general.BookPage, Choice: general.Choice,
	}, true
}

// grantedWithChoice é o poder CONCEDIDO que deixa escolher (o tipo do cadáver do Zumbificar, p136), pelo id que o
// `GodPowers` da ficha guarda: a escolha dele se grava e se confere como a de um poder.
func grantedWithChoice(id string) (ClassPower, bool) {
	for _, granted := range transcript.GrantedPowers {
		if granted.ID == id && granted.Choice != nil {
			return ClassPower{ID: granted.ID, Name: granted.Name, Description: granted.Description, BookPage: granted.BookPage, Choice: powerChoiceFromTranscript(granted.Choice)}, true
		}
	}
	return ClassPower{}, false
}

// originUniqueWithChoice é o poder único de origem que deixa escolher (a perícia do animal do Amigo Especial,
// p85), lido como poder com escolha: a escolha dele se grava e se confere como a de um poder.
func originUniqueWithChoice(id string) (ClassPower, bool) {
	for _, origin := range Origins() {
		if unique := origin.UniquePower; unique.ID == id && unique.Choice != nil {
			return ClassPower{ID: unique.ID, Name: unique.Name, Description: unique.Description, BookPage: origin.BookPage, Choice: unique.Choice}, true
		}
	}
	return ClassPower{}, false
}

var (
	acervoDePoderesUmaVez sync.Once
	origensPorId          map[string]Origin
	poderesDeClassePorID  map[string]ClassPower
	poderesGeraisPorID    map[string]GeneralPower
)

// PowerCatalogs lê os três catálogos UMA vez, indexados por id.
//
// Por id e não por lista porque toda pergunta desta aba é "quem é este id" — a
// varredura linear que a Mochila faz custaria 462 comparações por poder numa
// ficha de nível 20, que tem trinta e poucos.
func PowerCatalogs() {
	acervoDePoderesUmaVez.Do(func() {
		// Por ID e não por nome (ALE-404): o `dto.Origin` da ficha guarda o
		// slug, e indexar pelo rótulo só funcionava enquanto o id do catálogo
		// ERA o rótulo.
		origensPorId = map[string]Origin{}
		for _, o := range originsFromTranscript() {
			origensPorId[o.ID] = o
		}
		poderesDeClassePorID = map[string]ClassPower{}
		// O arquivo guarda verbete e concessão em linhas separadas desde a
		// ALE-403, e quem as junta é o `resolvedClassPowers`.
		for _, p := range resolvedClassPowers() {
			poderesDeClassePorID[p.ID] = p
		}
		poderesGeraisPorID = map[string]GeneralPower{}
		for _, p := range generalPowersFromTranscript() {
			poderesGeraisPorID[p.ID] = p
		}
		for id, p := range tormentaPowersFromTranscript() {
			p.ID, p.Kind = id, "tormenta"
			poderesGeraisPorID[id] = p
		}
	})
}

func Origins() map[string]Origin {
	PowerCatalogs()
	return origensPorId
}

func ClassPowers() map[string]ClassPower {
	PowerCatalogs()
	return poderesDeClassePorID
}

// PaidOnAttackPowers são os poderes de classe que se pagam no golpe, pelo nome: as habilidades "ativadas ao se
// fazer um ataque […] e que custem pontos de mana" que a arma Harmonizada pode escolher (p165).
//
//	book.PaidOnAttackPowers() // [Ataque Especial (Guerreiro), Golpe Divino (Paladino)]
func PaidOnAttackPowers() []ClassPower {
	out := []ClassPower{}
	for _, power := range ClassPowers() {
		if power.Boost != nil {
			out = append(out, power)
		}
	}
	slices.SortFunc(out, func(a, b ClassPower) int { return strings.Compare(a.Name, b.Name) })
	return out
}

func GeneralPowers() map[string]GeneralPower {
	PowerCatalogs()
	return poderesGeraisPorID
}

// ── o que a RAÇA pede escolher ───────────────────────────────────────────────

// OriginLabel devolve o rótulo da origem a partir do que a ficha guarda.
//
// Exemplo: `OriginLabel("heroi-campones")` devolve "Herói Camponês". Devolve a
// própria chave quando o catálogo não a conhece, pela mesma razão do
// `RaceLabel`.
func OriginLabel(originKey string) string {
	if origin, ok := Origins()[originKey]; ok && origin.Name != "" {
		return origin.Name
	}
	return originKey
}
