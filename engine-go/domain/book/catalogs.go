package book

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"t20engine/domain/engine"
	"t20engine/domain/search"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"t20engine/domain/catalog/transcript"
)

// Condition é uma condição do apêndice (p394-396).
type Condition = transcript.Condition

// SpellAugment é o que o livro imprime abaixo da magia: quanto custa a mais e o
// que muda.
type SpellAugment struct {
	PmCost      int    `json:"pmCost"`
	Kind        string `json:"kind"`
	Description string `json:"description"`
	// WhenPicked é a opção da escolha do PODER sem a qual ele não é aprimoramento: o alcance do Familiar é da
	// coruja (p38), e o gato não o tem. O nome da linha leva a opção ("Familiar (coruja)").
	WhenPicked string `json:"whenPicked,omitempty"`
	// RequiresCircle é o círculo MÍNIMO que o personagem precisa alcançar para escolher este aprimoramento
	// (p171).
	//
	// Ponteiro e não zero: círculo 0 é o TRUQUE, um valor legítimo, e um `int` zerado não distinguiria
	// "exige truque" de "não exige nada".
	RequiresCircle *int `json:"requiresCircle"`
	// Exclusive é o aprimoramento que não aceita companhia na mesma conjuração.
	//
	// A marca é do APRIMORAMENTO e não do truque porque o livro diz a mesma frase em três lugares: como
	// regra geral dos truques (p171) e à mão em dois aprimoramentos comuns — a esfera da Invisibilidade
	// (p195) e a Luz permanente de pó de rubi (p197). Um ramo que perguntasse "é truque?" deixaria os outros
	// dois de fora. Ver GLOSSARY, **aprimoramento exclusivo**.
	Exclusive bool `json:"exclusive"`
	// Cantrip zera o custo da magia INTEIRA, e não só o do aprimoramento: "reduz seu custo em PM para zero"
	// (p171).
	//
	// São dois campos e não um porque são duas perguntas: `Exclusive` responde se ele aceita companhia (os
	// truques e mais dois), `Cantrip` responde quanto a conjuração custa (só os truques). Quem impede os dois
	// de divergirem é o `TestEveryTruqueIsFreeAndAlone`.
	Cantrip bool `json:"truque"`
	// ClassOnly é a marca "Apenas Arcanos / Divinos / Druidas" (p187, p197), vazia em todos os outros: o
	// aprimoramento só existe para quem lança a magia por aquela tradição ou classe, e quem responde por onde
	// a ficha lança é o conjurador (`SpellOnTheSheet.CastsAs`).
	ClassOnly string `json:"classOnly"`
	// Sustains diz se o aprimoramento PÕE a magia na duração sustentada ("Muda a duração para sustentada") ou a
	// TIRA dela (o "Muda a duração para cena" da Oração), e é nulo no que não mexe nisso: é o que decide se a
	// conjuração abre a manutenção (p227; ver GLOSSARY, **magia sustentada**). As outras mudanças de duração
	// não têm marca, porque nenhuma conta as lê. Quem prende a marca ao texto é o
	// `TestEveryAugmentThatChangesWhetherTheSpellIsSustainedSaysSo`.
	Sustains *bool `json:"sustains"`
	// ReplacesTheBuff é o aprimoramento que troca o efeito INTEIRO, e o bônus da magia não vale com ele: a esfera
	// do Campo de Força prende outra criatura e não dá os 30 PV temporários (p183). É o que tira a duração dele do
	// Aplicar da aba Efeitos (`sheet.BuffDurations`; ver GLOSSARY, **efeito da magia**). Só importa no que muda a
	// duração, porque é só ela que o Aplicar oferece.
	ReplacesTheBuff bool `json:"replacesTheBuff"`
	// Execution é a execução que o aprimoramento dá ("Muda a execução para ação de movimento"), na grafia do
	// turno (`engine.ActionCost`), vazia no que não a muda: 1 minuto, 1 hora e 1 dia são a longa, que numa
	// cena de ação não cabe. É o que a conjuração cobra do turno e o que a Magia Acelerada apaga (p171); quem
	// prende a marca ao texto é o `TestEveryAugmentThatChangesTheExecutionSaysWhichOne`.
	Execution string `json:"execution"`
	// Adds é o dado que o aprimoramento que AUMENTA soma, por repetição, à parcela do mesmo tipo do dado da
	// magia ("Aumenta o dano em +2d6"); o aumento sem tipo vira parcela própria, e o tipado sem parcela do tipo
	// não soma — ele vale com o aprimoramento que traz a parcela (a cura do Raio Solar). O aumento vale também
	// sobre o dado que um aprimoramento que muda pôs no lugar (decisão do dono: os +2d6 da Bola de Fogo somam à
	// esfera flamejante, como o livro escreve à mão na Vitalidade Fantasma, p211). Rolls é o dado que
	// o que MUDA põe no lugar do da magia, e ChangesTheRoll diz que ele o muda — sem Rolls, o novo dado é do
	// texto, e a conjuração não o rola. Ver GLOSSARY, **dado da magia**.
	Adds           []SpellRoll `json:"adds"`
	Rolls          []SpellRoll `json:"rolls"`
	ChangesTheRoll bool        `json:"changesTheRoll"`
	// Actions são as ações que o aprimoramento dá a quem conjurou, e Charges quantas vezes, nil e zero no resto:
	// os quatro dardos de lava da Lança Ígnea (p196), que valem "em vez do efeito normal" — a conjuração com
	// ele não rola nada, e cada dardo rola o dado dela. Ver GLOSSARY, **ação da magia**.
	Actions *SpellActions `json:"actions"`
	Charges int           `json:"charges"`
	// ManeuverBonus é o bônus que o aprimoramento põe no lugar do das opções que são manobra: "muda o bônus em
	// Misticismo para +20" da Mão Poderosa (p198). Zero no que não mexe nisso.
	ManeuverBonus int `json:"maneuverBonus"`
	// LingerAdds é o que o aumento soma ao dado que a magia deixa no alvo (`Spell.Lingering`), pela regra do
	// `Adds` (ver GLOSSARY, **marca na fila**).
	LingerAdds []SpellRoll `json:"lingerAdds"`
	// Partner é o que o aprimoramento faz com o parceiro da magia, nil no que não mexe nele.
	Partner *SpellPartnerChange `json:"partner"`
}

// SpellPartner é o parceiro que a magia traz enquanto dura (p260): os tipos entre os quais quem conjura escolhe, e o
// patamar. Ver GLOSSARY, **parceiro da magia**.
type SpellPartner = transcript.SpellPartner

// Como quem conjura diz o parceiro da magia (`SpellPartner.PickedBy`).
const (
	PickedByType    = transcript.PickedByType
	PickedByVariety = transcript.PickedByVariety
	PickedByAugment = transcript.PickedByAugment
	PickedByCount   = transcript.PickedByCount
)

// PartnerGroup é um grupo da magia que se escolhe pela quantidade — ver `transcript.PartnerGroup`.
type PartnerGroup = transcript.PartnerGroup

// SpellPartnerChange é o que o aprimoramento faz com ele: o patamar, a quantidade, o tamanho, a duração permanente
// com a penalidade de PM, ou nenhum parceiro (o mensageiro do Aliado Animal, p178).
type SpellPartnerChange = transcript.SpellPartnerChange

// SpellRoll é uma parcela do dado que a magia rola ao ser conjurada: "6d6" de fogo, "2d8+2" de cura.
//
// Kind é o tipo do dano ("fogo", "luz"), ou "cura", ou "PV temporários"; vazio quando o livro não diz o tipo,
// que não é adivinhado. Note é a condição que o texto põe e o dado não diz: "4d12 em mortos-vivos".
type SpellRoll = transcript.SpellRoll

// Os dois tipos de parcela que não são dano (ver GLOSSARY, **dado da magia**).
const (
	healingKind            = "cura"
	temporaryHitPointsKind = "PV temporários"
)

// IsDamageRoll diz se a parcela é DANO: tudo que não é cura nem PV temporários, inclusive a sem tipo. É a pergunta dos
// poderes que valem "se a magia causa dano" (p38, p58).
//
//	book.IsDamageRoll(book.SpellRoll{Dice: "6d6", Kind: "fogo"}) // true
func IsDamageRoll(r SpellRoll) bool {
	return r.Kind != healingKind && r.Kind != temporaryHitPointsKind
}

// IsHealingRoll diz se a parcela é CURA, a que a Comunhão Vital divide (p58).
func IsHealingRoll(r SpellRoll) bool {
	return r.Kind == healingKind
}

// SpellBuff é o efeito em curso que a magia aplica: os modificadores como o livro os escreve, que quem aplica o
// buff serializa ao gravar.
type SpellBuff struct {
	// DefaultScope só existe onde a magia NÃO PODE dizer quanto o efeito dura: a instantânea, cuja
	// consequência não é a magia, e a definida sem quantia. Nos outros casos ele era uma cópia da duração e
	// foi apagado — quem recusa o retorno dele é o `TestEveryBuffLastsAsLongAsItsSpell`.
	DefaultScope string                `json:"defaultScope"`
	Modifiers    []transcript.Modifier `json:"modifiers"`
	// WordedEffects são o que a magia dá e a ficha não soma: a ação a mais da Velocidade, a imunidade a medo do Heroísmo.
	WordedEffects []WordedEffect `json:"wordedEffects,omitempty"`
	// Choices são as versões entre as quais se escolhe ao aplicar; com elas, o WordedEffects é o da linha sem escolha.
	Choices []BuffChoice `json:"choices,omitempty"`
}

// AugmentKindName: o livro separa o que AUMENTA um efeito do que o
// MUDA, e a diferença importa na hora de gastar mana.
func AugmentKindName(kind string) string {
	if kind == "aumenta" {
		return "aumenta"
	}
	return "muda"
}

type Spell struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Circle    int    `json:"circle"`
	School    string `json:"school"`
	Execution string `json:"execution"`
	Range     string `json:"range"`
	// Targeting é o Alvo, a Área ou o Efeito, nas palavras do livro: "Área: linha de 30m".
	Targeting  string `json:"targeting"`
	Duration   string `json:"duration"`
	SaveType   string `json:"saveType"`
	Resistance string `json:"resistance,omitempty"`
	// As notas são o texto do livro onde o campo acima não tem como dizer.
	// DurationNote é lida pelo motor, que precisa entender o texto. DurationText é o texto do livro
	// onde os dois divergem, e só a tela o lê.
	DurationNote   string         `json:"durationNote,omitempty"`
	DurationText   string         `json:"durationText,omitempty"`
	ExecutionNote  string         `json:"executionNote,omitempty"`
	RangeNote      string         `json:"rangeNote,omitempty"`
	ResistanceNote string         `json:"resistanceNote,omitempty"`
	BaseEffect     string         `json:"baseEffect"`
	Augments       []SpellAugment `json:"augments"`
	Classes        []string       `json:"classes"`
	BookPage       int            `json:"bookPage"`
	// Buff é o efeito em curso que a magia aplica, nil na que não aplica nenhum.
	Buff *SpellBuff `json:"buff"`
	// Rolls é o dado que a magia rola AO SER CONJURADA, em parcelas: a Coluna de Chamas tem 6d6 de fogo e 6d6 de
	// luz. Vazio na que não rola nada na conjuração — o `TestEverySpellSaysWhatItRollsWhenCast` diz por quê de
	// cada uma.
	Rolls []SpellRoll `json:"rolls"`
	// TurnRoll é o dado da vez, nil na magia que não rola nada de novo na vez de quem conjurou (ver GLOSSARY,
	// **dado da vez**).
	TurnRoll *SpellTurnRoll `json:"turnRoll"`
	// Actions são as ações da magia em vigor, nil na que não dá nenhuma (ver GLOSSARY, **ação da magia**).
	Actions *SpellActions `json:"actions"`
	// Lingering é o que a magia deixa na criatura atingida e rola na vez DELA, nil na que não deixa nada (ver
	// GLOSSARY, **marca na fila**).
	Lingering *SpellLingering `json:"lingering"`
	// Partner é o parceiro que a magia traz, nil na que não traz nenhum.
	Partner *SpellPartner `json:"partner"`
}

// SpellLingering é o dado que a magia deixa na criatura atingida, rolado na vez dela, e não na de quem conjurou:
// o muco da Flecha Ácida (p193), as chamas da Lança Ígnea de Aleph (p196), a Ilusão Lacerante (p195) e a cura do
// Círculo da Restauração (p184). O mestre marca quem ficou sob ele (ver GLOSSARY, **marca na fila**).
//
// Os aprimoramentos escolhidos ao conjurar valem sobre ele pelo `LingerAdds`, e não pelo `Adds`: o aumento da
// Lança soma +2d6 ao dado da conjuração e +1d6 às chamas (`SpellOnTheSheet.LingeringRoll`).
type SpellLingering = transcript.SpellLingering

// SpellTurnRoll é o dado que a magia rola de novo na vez de quem a conjurou, enquanto ela dura: o Ferver Sangue
// no início de cada um dos seus turnos (p193), o Enxame de Pestes no final deles (p192).
//
// Os aprimoramentos escolhidos ao conjurar valem sobre ele como valem sobre o dado da conjuração: o que muda troca
// as parcelas, e o que aumenta soma à do mesmo tipo (`SpellOnTheSheet.TurnRoll`).
type SpellTurnRoll = transcript.SpellTurnRoll

// SpellTurnVersion é uma versão do dado da vez: o nome, vazio na magia de versão única, e as parcelas.
type SpellTurnVersion = transcript.SpellTurnVersion

// SpellActions são as ações que a magia em vigor dá a quem a conjurou (ver GLOSSARY, **ação da magia**): o
// Esmagar da Mão Poderosa de Talude (p198), as rajadas do Relâmpago Flamejante de Reynard (p204), as tempestades
// da Fúria do Panteão (p194). Os aprimoramentos escolhidos ao conjurar valem sobre o dado delas como valem sobre
// o da conjuração.
type SpellActions = transcript.SpellActions

// SpellAction é uma opção: o nome, a ação que ela custa na grafia do turno (`engine.ActionCost`) e o dado.
type SpellAction = transcript.SpellAction

// TurnRollAt escreve o momento do dado da vez como a mesa o lê: "início do turno", "fim do turno".
func TurnRollAt(at string) string {
	if at == "fim" {
		return "fim do turno"
	}
	return "início do turno"
}

// Power é o poder ACHATADO. O livro espalha poder por três catálogos —
// habilidade de classe, poder geral/de combate e poder concedido —, e o mestre
// quer UMA lista buscável. A `Fonte` diz de onde veio, que é o que o
// achatamento não pode perder.
type Power struct {
	ID          string
	Name        string
	Source      string
	Description string
	// Requires é o pré-requisito por extenso, vazio quando não há.
	Requires      string
	BookPage      int
	WordedEffects []WordedEffect
}

// Item é a entrada do catálogo de itens — o que a vitrine do mestre mostra E o
// que a Mochila do jogador precisa. Um segundo leitor do mesmo `items.json`
// daria duas verdades sobre o mesmo arquivo, então quem cresce é este.
type Item struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Slots    float64 `json:"slots"`
	BookPage int     `json:"bookPage"`
	// PriceByItem é o preço do MATERIAL por tipo de item (Tabela 3-9, p167); nulo em todo o resto. O `Price` dele é só a
	// coluna de arma: quem escreve preço de material pergunta ao `MaterialPrice`.
	PriceByItem *transcript.PriceByItem `json:"priceByItem"`
	// Equip é o eixo do livro: `vested`, `wielded` ou `either`.
	Equip string `json:"equip"`
	Hands int    `json:"hands"`
	// Esoteric é o esotérico (p159-160), que a categoria chama de vestuário: ele aceita material especial, e o resto do
	// vestuário não (p166).
	Esoteric bool `json:"esoteric"`
	// AppliesTo é a família que uma MELHORIA ou um MATERIAL aceita — arma,
	// armadura, escudo, vestuário. Vazio em tudo que não é sobreposição.
	AppliesTo  []string          `json:"appliesTo"`
	Weapon     *Weapon           `json:"weapon"`
	Armor      *Armor            `json:"armor"`
	Shield     *Armor            `json:"shield"`
	Consumable *Consumable       `json:"consumable"`
	Modifiers  []engine.Modifier `json:"modifiers"`
	// SkillTies são as perícias a que o item está ligado sem somar número (p158-159).
	SkillTies []engine.SkillTie `json:"skillTies"`
	// PowerChanges é o que o item EMPUNHADO muda num poder — ver `ActivationHeld`.
	PowerChanges []PowerChange `json:"powerChanges"`
	// RollMin e RollMax são a faixa de `d%` da tabela de SAQUE que sorteia este
	// item (p335-345). Quase todo item mágico tem uma: é ela que separa a
	// espada longa da Vingadora sagrada, e é por ela que o `Item.MasterOnly`
	// reconhece o que só o mestre entrega.
	RollMin int `json:"rollMin"`
	RollMax int `json:"rollMax"`
	// Artifact é o ARTEFATO (p346-348), e ele existe porque a faixa de `d%`
	// deixou de bastar: o livro diz que "não há tabelas para geração aleatória
	// de artefatos, nem custo para fabricá-los. Esses itens devem entrar em uma
	// campanha apenas por decisão deliberada do mestre".
	//
	// Ou seja, o artefato é o item mágico que NÃO se sorteia — e sem este campo
	// ele cairia no diálogo de adicionar do JOGADOR, que é o oposto do que a
	// página manda. São três no livro inteiro, e nenhum tem preço nem faixa.
	Artifact bool `json:"artifact"`
	// CountsAs é do ENCANTO, e só dele: o asterisco da Tabela 8-8, "conta como dois encantos" (p334), é regra de TETO.
	CountsAs int `json:"countsAs"`
	// Requires é o "Pré-requisito:" do verbete: o encanto (p335-336) ou a melhoria (p164-166) que tem de estar no mesmo item.
	Requires string `json:"requires"`
	// FitsOnly são as peças em que a melhoria ou o material cabe (`ImprovementFitsItem`).
	FitsOnly *transcript.FitsOnly `json:"fitsOnly"`
	// ComposedOf é o que o verbete já traz aplicado — o item específico das
	// Tabelas 8-9 e 8-11 (p337, p340). Quem o resolve é o `expandComposedItems`,
	// e a regra dele mora no `engine.Composition`.
	ComposedOf *engine.Composition `json:"composedOf"`
	// Boost é o gasto de PM no golpe que o encanto oferece (p335-336); a escolha do tipo de criatura da
	// Anticriatura mora nele (`enchant_choice.go`).
	Boost *engine.ItemBoost `json:"boost"`
	// Description é a regra do livro em prosa. Hoje só o encanto a traz, e é ela
	// que o `cmd/audit/enchants` mede contra o verbete.
	Description string `json:"description"`
	// Partner é o animal comprado, que é parceiro (p162); a folha do item grava nele o tipo escolhido.
	Partner *engine.ItemPartner `json:"partner"`
}

type Weapon struct {
	// Hand é `light`, `one` ou `two`: arma leve, de uma mão ou de duas.
	Hand      string   `json:"hand"`
	Damage    string   `json:"damage"`
	CritRange int      `json:"critRange"`
	CritMult  int      `json:"critMult"`
	Type      string   `json:"type"`
	Purpose   string   `json:"purpose"`
	Traits    []string `json:"traits"`
}

// Armor serve armadura E escudo: os dois trazem os mesmos três
// números, e o livro os apresenta na mesma tabela (p154).
type Armor = transcript.ArmorStats

// ── a leitura, uma vez só ────────────────────────────────────────────────────

// Catalogs lê os quatro catálogos e os ORDENA uma vez.
//
// Ordenar aqui e não a cada pedido: a ordem não depende do filtro, e refazer
// quatro ordenações a cada tecla digitada seria trabalho por nada. O
// `sync.Once` é o mesmo padrão do bestiário.
func Catalogs() GMCatalogs {
	acervoUmaVez.Do(func() {
		col := collate.New(language.BrazilianPortuguese)
		byName := func(a, b string) int { return col.CompareString(a, b) }

		acervo.Conditions = slices.Clone(transcript.Conditions)
		slices.SortStableFunc(acervo.Conditions, func(a, b Condition) int {
			return byName(a.Name, b.Name)
		})

		for _, spell := range spellsFromTranscript() {
			acervo.Spells = append(acervo.Spells, spell)
		}
		// Magia ordena por CÍRCULO e depois por nome: o mestre procura "o que
		// existe de 3º círculo", e alfabético puro embaralharia os círculos.
		slices.SortStableFunc(acervo.Spells, func(a, b Spell) int {
			if a.Circle != b.Circle {
				return a.Circle - b.Circle
			}
			return byName(a.Name, b.Name)
		})

		acervo.Powers = FlattenedPowers()
		slices.SortStableFunc(acervo.Powers, func(a, b Power) int {
			return byName(a.Name, b.Name)
		})

		acervo.Items = itemsFromTranscript()
		expandComposedItems(acervo.Items)
		slices.SortStableFunc(acervo.Items, func(a, b Item) int {
			return byName(a.Name, b.Name)
		})
	})
	return acervo
}

// FlattenedPowers junta os três catálogos de poder numa lista só: habilidade de
// classe, poder geral/de combate e poder concedido pelos deuses.
func FlattenedPowers() []Power {
	var outside []Power

	// Desde a ALE-403 o arquivo tem o VERBETE (a regra, sem classe) e a
	// CONCESSÃO (a classe e o nível, apontando). O acervo lista
	// concessões — uma linha por poder que uma classe dá —, e uma linha de
	// verbete aqui apareceria sem fonte.
	for _, p := range resolvedClassPowers() {
		outside = append(outside, Power{
			ID: p.ID, Name: p.Name, Source: p.ClassName, Description: p.Description,
			Requires: PowerRequirements(p.ID), BookPage: p.BookPage,
		})
	}

	for _, p := range generalPowersFromTranscript() {
		outside = append(outside, Power{
			ID: "general." + p.ID, Name: p.Name, Source: "Geral · " + p.Kind,
			Description: p.Description, Requires: PowerRequirements(p.ID), BookPage: p.BookPage,
		})
	}

	return append(outside, DivinePowers()...)
}

// DivinePowers são os que os DEUSES concedem, na forma da lista de poderes do acervo: um por poder, com os
// deuses que o concedem como a fonte ("Divino · Arsenal, Khalmyr, Lin-Wu, Valkaria").
func DivinePowers() []Power {
	out := make([]Power, 0, len(transcript.GrantedPowers))
	for _, p := range transcript.GrantedPowers {
		out = append(out, divinePower(p))
	}
	return out
}

// DivinePowerOf é o poder do acervo para o id do catálogo que a ficha guarda, e falso para um id que o livro
// não tem.
//
//	DivinePowerOf("dom-da-verdade") // Power{ID: "dom-da-verdade", Name: "Dom da Verdade", …}, true
func DivinePowerOf(grantedID string) (Power, bool) {
	for _, p := range transcript.GrantedPowers {
		if p.ID == grantedID {
			return divinePower(p), true
		}
	}
	return Power{}, false
}

func divinePower(p transcript.GrantedPower) Power {
	gods := make([]string, len(p.Gods))
	for i, god := range p.Gods {
		gods[i] = GodName(god)
	}
	return Power{
		ID:            p.ID,
		Name:          p.Name,
		Source:        "Divino · " + strings.Join(gods, ", "),
		Description:   p.Description,
		BookPage:      p.BookPage,
		WordedEffects: cloneOrNil(p.WordedEffects),
	}
}

// KeyOfName transforma um nome em chave de endereço: sem acento, minúsculo,
// espaços viram hífen. É a mesma forma dos ids que os catálogos já usam.
func KeyOfName(name string) string {
	return strings.ReplaceAll(search.Fold(name), " ", "-")
}

// ── o que cada catálogo busca ────────────────────────────────────────────────
//
// Os campos ficam aqui e não espalhados na cena, para a aba e a busca unificada
// concordarem POR CONSTRUÇÃO em vez de por cópia.

func ConditionFields(c Condition) []string {
	return append([]string{c.Name, c.Description}, c.Tags...)
}
func SpellFields(m Spell) []string { return []string{m.Name, m.BaseEffect} }
func PowerFields(p Power) []string { return []string{p.Name, p.Source, p.Description} }
func ItemFields(i Item) []string   { return []string{i.Name, i.Category} }

// ── a busca unificada ────────────────────────────────────────────────────────

func CastingName(e string) string {
	if r, ok := executionLabel[e]; ok {
		return r
	}
	return e
}

func RangeName(a string) string {
	if r, ok := rangeLabel[a]; ok {
		return r
	}
	return a
}

// DurationName escreve a duração da magia como o livro, e não como a chave que o
// motor lê (`instantanea`). A "definida" sai vazia: é a magia cuja duração o próprio
// texto diz ("1 rodada", "1 hora"), e ele a escreve melhor do que uma palavra.
func DurationName(id string) string {
	switch id {
	case "instantanea":
		return "instantânea"
	case "dia":
		return "1 dia"
	case "definida":
		return ""
	}
	return id
}

func CategoryName(c string) string {
	if r, ok := categoryLabel[c]; ok {
		return r
	}
	return c
}

// ── o que a cena precisa escrever ────────────────────────────────────────────

// ConditionName resolve o id de uma condição no nome que se lê. Sem ela a linha
// sai "Agrava para apavorado" em caixa baixa: o dado do agravamento é um id, e o
// nome existe no mesmo catálogo.
func ConditionName(id string) string {
	if c := ConditionByID(id); c != nil {
		return c.Name
	}
	return id
}

// ConditionByID é a condição do catálogo, ou nil.
func ConditionByID(id string) *Condition {
	conditions := Catalogs().Conditions
	for i := range conditions {
		if conditions[i].ID == id {
			return &conditions[i]
		}
	}
	return nil
}

// Escrito diz o custo como o livro: "+2 PM".
func (a SpellAugment) Escrito() string { return fmt.Sprintf("+%d PM", a.PmCost) }

type GMCatalogs struct {
	Conditions []Condition
	Spells     []Spell
	Powers     []Power
	Items      []Item
}

var (
	acervoUmaVez sync.Once
	acervo       GMCatalogs
)

// GodName resolve o id que o poder divino guarda ("lin-wu") no nome que se lê.
//
// Lê o catálogo DIRETO e NÃO pelo `CharacterCatalogs`: aquele carregador tem um
// `sync.Once` que chama o `FlattenedPowers`, e chamá-lo de volta daqui fecha o
// ciclo. `Once` reentrante trava para sempre — não é pânico, não é teste
// vermelho, é o processo parado, e o sintoma na bancada é "a suíte demora". Quem
// aponta o dedo é o `go test -timeout`, que despeja a pilha das goroutines.
var (
	deusesUmaVez sync.Once
	nomePorDeus  map[string]string
)

func GodName(id string) string {
	deusesUmaVez.Do(func() {
		nomePorDeus = map[string]string{}
		for _, d := range transcript.Gods {
			nomePorDeus[d.ID] = d.Name
		}
	})
	if name, found := nomePorDeus[id]; found {
		return name
	}
	return id
}

var executionLabel = map[string]string{
	"padrao":    "Padrão",
	"movimento": "Movimento",
	"completa":  "Completa",
	"livre":     "Livre",
	"reacao":    "Reação",
}

var rangeLabel = map[string]string{
	"pessoal":   "Pessoal",
	"toque":     "Toque",
	"curto":     "Curto",
	"medio":     "Médio",
	"longo":     "Longo",
	"ilimitado": "Ilimitado",
}

var categoryLabel = map[string]string{
	"weapon-simple":  "Arma simples",
	"weapon-martial": "Arma marcial",
	"weapon-exotic":  "Arma exótica",
	"weapon-firearm": "Arma de fogo",
	"armor-light":    "Armadura leve",
	"armor-heavy":    "Armadura pesada",
	"shield":         "Escudo",
	"apparel":        "Vestuário",
	"consumable":     "Consumível",
	"meal":           "Alimentação",
	"catalyst":       "Catalisador",
	"improvement":    "Melhoria",
	// Os dois encantos saem com o ALVO no rótulo porque a mesa os distingue: o
	// livro tem uma tabela para cada um (8-8 e 8-10), com faixas de d% próprias,
	// e um "Encanto" seco na grade não diria se ele cabe na espada ou na
	// armadura.
	"weapon-enchant": "Encanto de arma",
	"armor-enchant":  "Encanto de armadura",
	"material":       "Material",
	"animal":         "Animal",
	"vehicle":        "Veículo",
}

// WithSign escreve o modificador como o livro: "+2", "-1". O irmão que aceita
// ausência é o `WithSignPtr`, no `bestiary.go`.
func WithSign(n int) string {
	if n >= 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

// MetresWithSign escreve uma DISTÂNCIA do livro, com sinal e unidade: "+1,5m",
// "-3m".
//
// O inteiro sai sem casa decimal porque "−3,0m" não é como a mesa lê, e a
// fração sai com VÍRGULA porque é como o livro imprime. Ela existe desde que o
// motor passou a contar deslocamento em QUADRADOS (ALE-390): a tela continua
// falando metros, e quem converte de volta é quem desenha.
//
// Não é o `meters` do medidor da Mesa: aquele mostra SEMPRE uma casa ("3,0"),
// porque uma régua que alterna entre "3" e "3,5" pula de largura enquanto a
// pessoa arrasta.
//
// @example book.MetresWithSign(-3) // "-3m"
func MetresWithSign(m float64) string {
	texto := strconv.FormatFloat(m, 'f', -1, 64)
	texto = strings.Replace(texto, ".", ",", 1)
	if m >= 0 {
		texto = "+" + texto
	}
	return texto + "m"
}

// OS ELOS entre entradas do acervo.
//
// O livro é uma rede: a condição Abalado termina em "Medo.", que é um TIPO DE
// EFEITO definido na p228; ela agrava para Apavorado, que é outra condição; o
// deus concede poderes que têm verbete próprio.
//
// O elo leva para a MESMA cena com a entrada filtrada (`routes.MasterSearch`),
// que é o endereço que o buscador já usa — nenhuma superfície nova.
//
// O que NÃO virou elo, e é decisão: nome de entrada citado no meio de descrição
// de MAGIA ou de PODER. São 3 citações em 668 entradas, porque as descrições da
// casa são resumos e não o texto do livro, e varrer 992 descrições atrás de 35
// nomes para achar três acertos é custo por tela sem retorno. Nas CONDIÇÕES são
// 11 em 35, e por isso elas têm.

// trecho é um pedaço de descrição. `Aba` vazia é texto puro; preenchida, o
// pedaço é um ELO para aquela aba do acervo.
//
// Um tipo e não HTML montado em string: texto do catálogo passa pelo escape do
// templ como qualquer outro, e montar `<a>` aqui seria abrir mão disso para
// sempre — a primeira descrição com um `<` viraria tela quebrada ou pior.
type Chunk struct {
	Text string
	Aba  string
	// ID é a chave do verbete de destino. O elo endereça por ID e não pelo
	// texto: nome é tela e muda com revisão do livro, id é como os catálogos já
	// se referem uns aos outros.
	ID string
	// Page, quando maior que zero, faz o pedaço virar um elo para o LIVRO em
	// vez de para o acervo: é uma referência escrita no texto ("veja a página
	// 230"), e ela merece o mesmo clique que o botão de página do cartão.
	Page int
}

// WithConditionLinks parte a descrição nos nomes de CONDIÇÃO que ela cita.
//
//	"Desprevenido e imóvel; -2 em ataques"
//	→ [{Desprevenido, condicoes}, {" e imóvel; -2 em ataques", ""}]
//
// Do MAIS LONGO para o mais curto, e isso é regra e não gosto: "Desprevenido"
// contém "Desprevenido" e nada mais, mas o dia em que existir "Cego" e "Cego de
// Nascença", casar o curto primeiro deixaria metade do nome longo solta na tela.
//
// A própria entrada é excluída: um elo que aponta para a página em que já se
// está é ruído com cara de saída.
func WithConditionLinks(text, except string) []Chunk {
	return WithPageLinks(splitOnNames(text, conditionNamesBySize(), except, "condicoes"))
}

// pageRef é como o livro cita a si mesmo: "veja a página 230", "pág. 172".
var pageRef = regexp.MustCompile(`(?i)p[áa]g(?:ina)?\.?\s*(\d{1,3})`)

// WithPageLinks parte os pedaços de TEXTO PURO nas referências de página.
//
// Roda DEPOIS da varredura de nomes e só sobre o que sobrou como texto: um
// pedaço que já virou elo para um verbete não pode virar elo para o livro
// também — dois destinos na mesma palavra é uma escolha que ninguém pediu.
func WithPageLinks(chunks []Chunk) []Chunk {
	var outside []Chunk
	for _, chunk := range chunks {
		if chunk.Aba != "" {
			outside = append(outside, chunk)
			continue
		}
		outside = append(outside, splitOnPages(chunk.Text)...)
	}
	return outside
}

func splitOnPages(text string) []Chunk {
	marks := pageRef.FindAllStringSubmatchIndex(text, -1)
	if marks == nil {
		return []Chunk{{Text: text}}
	}
	var outside []Chunk
	end := 0
	for _, m := range marks {
		page, err := strconv.Atoi(text[m[2]:m[3]])
		if err != nil || page <= 0 {
			continue
		}
		if before := text[end:m[0]]; before != "" {
			outside = append(outside, Chunk{Text: before})
		}
		outside = append(outside, Chunk{Text: text[m[0]:m[1]], Page: page})
		end = m[1]
	}
	if rest := text[end:]; rest != "" {
		outside = append(outside, Chunk{Text: rest})
	}
	return outside
}

// WithLinks é a varredura para os catálogos que NÃO citam condições — só as
// referências de página. Ver o cabeçalho para por que magia e poder ficam de
// fora da varredura de nomes.
func WithLinks(text string) []Chunk {
	return splitOnPages(text)
}

// conditionID resolve o nome no id com que o catálogo a guarda.
func conditionID(name string) string {
	for _, c := range Catalogs().Conditions {
		if c.Name == name {
			return c.ID
		}
	}
	return ""
}

var (
	nomesUmaVez sync.Once
	nomesLongos []string
)

func conditionNamesBySize() []string {
	nomesUmaVez.Do(func() {
		for _, c := range Catalogs().Conditions {
			nomesLongos = append(nomesLongos, c.Name)
		}
		slices.SortFunc(nomesLongos, func(a, b string) int { return len(b) - len(a) })
	})
	return nomesLongos
}

// splitOnNames é a varredura, e ela casa PALAVRA INTEIRA com a caixa do livro.
//
// Caixa exata porque no texto do livro a condição é escrita com maiúscula
// ("fica Abalado") e a palavra comum não ("um efeito de medo") — casar sem caixa
// encheria a tela de elos que não são citação nenhuma.
func splitOnNames(text string, names []string, except, aba string) []Chunk {
	for _, name := range names {
		if name == except {
			continue
		}
		where := wholeWordIndex(text, name)
		if where < 0 {
			continue
		}
		var outside []Chunk
		if before := text[:where]; before != "" {
			outside = append(outside, splitOnNames(before, names, except, aba)...)
		}
		outside = append(outside, Chunk{Text: name, Aba: aba, ID: conditionID(name)})
		if after := text[where+len(name):]; after != "" {
			outside = append(outside, splitOnNames(after, names, except, aba)...)
		}
		return outside
	}
	return []Chunk{{Text: text}}
}

// wholeWordIndex acha o nome com fronteira dos dois lados, ou -1.
func wholeWordIndex(text, name string) int {
	de := 0
	for {
		where := strings.Index(text[de:], name)
		if where < 0 {
			return -1
		}
		where += de
		if isBoundary(text, where-1) && isBoundary(text, where+len(name)) {
			return where
		}
		de = where + 1
	}
}

// fronteira: fora do texto conta como fronteira, e letra não conta.
func isBoundary(text string, i int) bool {
	if i < 0 || i >= len(text) {
		return true
	}
	r := rune(text[i])
	return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r >= 0x80)
}

// ── os elos que vêm de CAMPO e não de texto ──────────────────────────────────

// DevoteeLink acha a aba e o id de um devoto do deus ("Elfos", "Bárbaros").
//
// O dado vem no PLURAL e as entradas são singulares, e tirar "s"/"es" não basta:
// "Anões", "Golens" e "Sereias/Tritões" são plurais que o português não faz
// acrescentando letra, e o último é composto com as DUAS metades no plural.
//
// "Aggelus" e "Sulfure" não são plural de nada: são as ASCENDÊNCIAS do suraggel,
// e o catálogo já as guarda no campo `ascendencias`. O elo leva à raça que as
// contém — resolver por dado e não por uma tabela de exceções escrita à mão, que
// envelheceria na primeira raça nova.
//
// Não achou, não vira elo: "Quaisquer" e "Aventureiros (todas as classes)" não
// são verbete de nada.
func DevoteeLink(name string) (aba, id string) {
	races, classes, _ := CharacterCatalogs()
	for _, candidate := range singular(name) {
		for _, r := range races {
			if r.Name == candidate {
				return "racas", r.ID
			}
		}
		for _, c := range classes {
			if c.Name == candidate {
				return "classes", c.ID
			}
		}
	}
	for _, r := range races {
		if slices.Contains(r.Ancestries, fold(name)) {
			return "racas", r.ID
		}
	}
	return "", ""
}

// singular devolve as formas a tentar, do nome como veio ao singular provável.
// Cada regra é um caso do catálogo:
//
//	"Elfos"            → "Elfo"      (s)
//	"Caçadores"        → "Caçador"   (es)
//	"Anões"            → "Anão"      (ões → ão)
//	"Golens"           → "Golem"     (ns → m)
//	"Sereias/Tritões"  → "Sereia/Tritão"  (as duas metades)
func singular(name string) []string {
	singular := func(word string) []string {
		outside := []string{word}
		for de, to := range map[string]string{"ões": "ão", "ãos": "ão", "ns": "m", "es": "", "s": ""} {
			if strings.HasSuffix(word, de) {
				outside = append(outside, strings.TrimSuffix(word, de)+to)
			}
		}
		return outside
	}
	if !strings.Contains(name, "/") {
		return singular(name)
	}
	// Nome composto: cada metade vai para o singular, e só a combinação de todas
	// as metades no singular casa "Sereia/Tritão".
	var parts [][]string
	for _, part := range strings.Split(name, "/") {
		parts = append(parts, singular(part))
	}
	excluded := []string{name}
	for _, left := range parts[0] {
		for _, right := range parts[len(parts)-1] {
			excluded = append(excluded, left+"/"+right)
		}
	}
	return excluded
}

// fold é minúsculas sem acento, para casar a ascendência que o catálogo
// guarda em caixa baixa ("aggelus") com o nome que o deus escreve ("Aggelus").
func fold(s string) string {
	return strings.ToLower(s)
}

// DefenseLabel é a Defesa como a TELA a diz, e é UMA função porque a ficha e o
// diálogo do elenco mostram o mesmo herói: uma frase montada em dois lugares
// diverge no dia em que uma delas ganhar um caso.
//
// O Caído dá −5 na Defesa contra ataques corpo a corpo e +5 contra ataques à
// distância (T20 p394), então um personagem caído não tem "a Defesa": tem duas.
// O motor calcula as duas e mantém o `Total` intacto, que é a leitura certa do
// livro.
//
// O TOTAL SAI do rótulo quando as duas divergem (decisão do dono): na mesa a
// pergunta é "acerta?", e enquanto o alvo está caído nenhum ataque testa contra
// o total — mostrá-lo em destaque é mostrar com confiança o único número que não
// responde a pergunta feita. Ele continua no diálogo de decomposição, com as
// duas linhas que dizem de onde os ±5 vêm.
func DefenseLabel(d engine.DefenseBreakdown) string {
	if d.VsMelee == d.Total && d.VsRanged == d.Total {
		return strconv.Itoa(d.Total)
	}
	// As abreviaturas são as que a ficha já usa nos ataques ("Atq CaC", "Atq
	// Dist"): duas grafias para o mesmo par fariam a mesma tela chamar corpo a
	// corpo de duas coisas.
	return strconv.Itoa(d.VsMelee) + " CaC · " + strconv.Itoa(d.VsRanged) + " Dist"
}
