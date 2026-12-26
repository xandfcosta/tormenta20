package engine

import (
	"slices"
	"strings"

	"t20engine/domain/catalog/transcript"
)

// OS PARCEIROS (p260-262): o NPC que se aventura com o grupo, não tem turno e dá ao personagem que ajuda o bônus do seu
// TIPO no seu PATAMAR. Ele vem de um poder (`powerPartners`), da mochila (`boughtAnimals`) ou de uma magia em vigor
// (`spellPartners`), ou outro personagem o emprestou (`borrowedPartners`), e aqui mora o que vale para todos: a vaga, o
// benefício e a coleta.

// PartnerType é um tipo de parceiro, com o que ele dá em cada patamar — o `transcript.PartnerType`.
type PartnerType struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	BookPage int           `json:"bookPage"`
	Tiers    []PartnerTier `json:"tiers"`
	// Mount diz que o tipo é uma espécie de montaria (p262): o bônus dela só vale montado.
	Mount *PartnerMount `json:"mount"`
	// Special é o parceiro especial: sem patamar, e fora do limite (ver `transcript.PartnerType.Special`).
	Special bool `json:"special"`
}

// PartnerMount é o porte da espécie de montaria e a espécie cujos números ela usa.
type PartnerMount = transcript.PartnerMount

// PartnerTier é o que o tipo dá num patamar.
type PartnerTier struct {
	Tier      string     `json:"tier"`
	Modifiers []Modifier `json:"modifiers"`
	Unmodeled string     `json:"unmodeled"`
	// LandMetres e FlyMetres são o deslocamento de quem está montado, e Unrideable o patamar que não se monta.
	LandMetres int  `json:"landMetres"`
	FlyMetres  int  `json:"flyMetres"`
	Unrideable bool `json:"unrideable"`
	// WordedEffects são os efeitos em texto do patamar.
	WordedEffects []transcript.WordedEffect `json:"wordedEffects"`
}

// Partner é um parceiro que o personagem tem: de que poder ele vem, os tipos (o primeiro é o ORIGINAL), o patamar
// e se ele cabe no limite. O que passa do limite continua na lista, para a ficha o mostrar marcado, e não soma.
type Partner struct {
	SourceID string
	Source   string
	Types    []PartnerType
	Tier     string
	// Doubled diz que o bônus do tipo original vale em dobro (o Companheiro Animal Lendário, p62).
	Doubled   bool
	InLimit   bool
	Modifiers []Modifier
	// Unmodeled é a parte do benefício que o motor ainda não soma, em palavras.
	Unmodeled string
	// extra é o que o parceiro dá além dos tipos: o do poder que o dá e o dos aprimoramentos (`PartnerBenefit`).
	extra []Modifier
	// class é a classe do poder que deu o parceiro, que diz o atributo-chave (`KeyAttribute`); vazia no poder geral
	// e no animal comprado.
	class string
	// Rideable diz que o parceiro é uma montaria que se monta no patamar dele (p261-262), e Mounted que o
	// personagem está nela. WhenMounted é o bônus que a montaria dá montada, fora de `Modifiers`: a coleta só o
	// soma com Mounted, pelo `ridingAsAnItem`, e a ficha o mostra nos dois casos. LandMetres e FlyMetres são o deslocamento de quem está
	// montado, zero quando ela não muda o dele. MountRefusal é por que o personagem não pode montá-lo agora, vazio
	// quando pode, e MountSize o porte em que ela o leva (a chave do catálogo): os dois saem do `settleTheMount`.
	// Special é o parceiro especial (p38, p54, p85): ele não tem patamar, não ocupa vaga e sempre soma.
	// OutsideLimit é o que também não ocupa vaga e sempre soma, mas tem patamar (o Antigo Mestre, p94).
	Special      bool
	OutsideLimit bool
	// CalledBy é a ativação que CHAMA o parceiro que vem e vai (`PartnerGrant.PresentWhile`), vazia no que está
	// sempre lá; Absent diz que ele não foi chamado ainda, ou já foi embora. O ausente fica na lista, para a folha
	// dizer que ele pode ser chamado e o Usar saber que há quem chamar, mas não ocupa vaga e não soma (decisão do
	// dono).
	CalledBy string
	Absent   bool
	// KeptBy é a regra da mesa que deixa o parceiro chamado sempre presente, sem o Usar (`RuleKeepsPartner`).
	KeptBy string
	// Sacrifice é o que o dono sacrifica para sofrer metade do dano ("o cadáver", p136), vazio no parceiro que não se
	// sacrifica. Ver `Sacrificable`.
	Sacrifice    string
	Rideable     bool
	Mounted      bool
	WhenMounted  []Modifier
	LandMetres   int
	FlyMetres    int
	MountRefusal string
	MountSize    string
	// Note é o que a ficha só INFORMA do parceiro: o teste de Cavalgar do animal comprado sem treino de guerra
	// (p162-163). Idle é por que o personagem não pode usar o animal comprado de jeito nenhum (o cão de caça do
	// humano sem Adestramento, p162): ele fica na lista, sem ocupar vaga e sem dar nada.
	Note string
	Idle string
	// ItemID é a linha da mochila do animal comprado, e zero no parceiro de poder: é ela que leva o parceiro à
	// folha do item.
	ItemID int64
	// SpellID é a magia que trouxe o parceiro, pelo id do catálogo; EffectID e EffectPosition, a linha em vigor dela e o
	// lugar dele nela. Os três ficam vazios nos outros. MaxPmPenalty é a penalidade de PM do permanente, que vale com ou
	// sem vaga (p224).
	SpellID        string
	EffectID       int64
	EffectPosition int64
	MaxPmPenalty   int64
	// PresenceEffectID é o efeito que mantém o parceiro na ficha, da magia ou do Usar, e zero no que está sempre lá.
	PresenceEffectID int64
	// Nature é o que o parceiro da magia é ("elemental do fogo"), vazia no que o livro só chama pelo tipo. WithAlly é o
	// que ajuda outro: ele não ocupa vaga e não soma aqui.
	Nature   string
	WithAlly bool
	// HelpsName é o personagem que o parceiro emprestado ajuda, vazio no que ajuda o dono ou uma criatura sem ficha na mesa.
	// LoanRefusal é por que ele não pode ser passado agora, e Animal, que passá-lo pede Adestramento (p260).
	HelpsName   string
	LoanRefusal string
	Animal      bool
	// LoanID é o empréstimo que o trouxe, e LenderName quem o passou: zero e vazio nos parceiros do próprio personagem.
	LoanID     int64
	LenderName string
	// Stats são os números da criatura que a mesa usa e a ficha só escreve, e Commanded diz que o personagem pode mandar o
	// parceiro ajudar outra criatura (os objetos animados, p179).
	Stats     string
	Commanded bool
	// outdone são os alvos em que o bônus deste parceiro perdeu para o de outro (p226), e só o `PartnersWithOutdone` os
	// preenche.
	outdone map[string]bool
	// RaisedBy é a magia que melhorou o parceiro (`raiseThePartners`): raisedType é o tipo que mudou, e raisedTo o
	// patamar dele, que pode não ser o dos outros.
	RaisedBy   string
	raisedType string
	raisedTo   string
	// Serves são os tipos que o animal comprado serve a este personagem, quando são mais de um: a folha do item
	// oferece a escolha entre eles (o cão de caça do hynne treinado em Adestramento, p162).
	Serves []PartnerType
}

// Key é a identidade do parceiro na ficha: o poder que o dá e o tipo original. É o que o estado de montado guarda
// (`Character.Mount`).
func (p Partner) Key() string {
	return p.SourceID + ":" + p.Types[0].ID
}

// PartnerWithKey acha o parceiro pela chave, e se ele está na lista.
//
//	horse, found := engine.PartnerWithKey(partners, "class.cavaleiro.caminho-montaria:cavalo")
func PartnerWithKey(partners []Partner, key string) (Partner, bool) {
	at := slices.IndexFunc(partners, func(p Partner) bool { return p.Key() == key })
	if at < 0 {
		return Partner{}, false
	}
	return partners[at], true
}

// Label é o parceiro como a ficha o escreve: os tipos e o patamar ("guardião fortão veterano"), ou só os tipos no
// parceiro especial, que não tem patamar ("gato").
func (p Partner) Label() string {
	return strings.ToLower(p.Title())
}

// Title é o `Label` como título: "Guardião fortão veterano", ou "Guardião mestre combatente iniciante" no que uma magia
// melhorou e tem um tipo em cada patamar.
func (p Partner) Title() string {
	if p.RaisedBy == "" || len(p.Types) == 1 {
		return strings.TrimSpace(p.Name() + " " + p.tierOf(p.Types[0]))
	}
	parts := make([]string, len(p.Types))
	for i, kind := range p.Types {
		parts[i] = kind.Name
		if i > 0 {
			parts[i] = strings.ToLower(kind.Name)
		}
		parts[i] += " " + p.tierOf(kind)
	}
	return strings.Join(parts, " ")
}

// tierOf é o patamar do parceiro naquele tipo: o dele, ou o do tipo que uma magia melhorou.
func (p Partner) tierOf(kind PartnerType) string {
	if p.RaisedBy != "" && kind.ID == p.raisedType {
		return p.raisedTo
	}
	return p.Tier
}

// Name é como o livro chama o parceiro: os tipos em sequência, "Guardião fortão" (p62).
func (p Partner) Name() string {
	names := make([]string, len(p.Types))
	for i, t := range p.Types {
		names[i] = t.Name
		if i > 0 {
			names[i] = strings.ToLower(t.Name)
		}
	}
	return strings.Join(names, " ")
}

// PartnerLimit é quantos parceiros o personagem pode ter (p260): um no patamar iniciante, dois no veterano e no
// campeão, três no lenda.
//
//	PartnerLimit(5) // 2
func PartnerLimit(level int) int {
	switch patamarOf(level) {
	case 1:
		return 1
	case 4:
		return 3
	}
	return 2
}

// PartnersOf são os parceiros do personagem, e o limite dele: os dos poderes, na ordem dos poderes e das escolhas,
// os animais comprados, na ordem da mochila, os que as magias trouxeram e os que outros passaram, na ordem em que chegaram.
// Quem cabe no limite é o `seatPartners` que diz.
//
//	partners, limit := world.PartnersOf(druid) // [{Source: "Companheiro Animal", Types: [Guardião], Tier: "veterano", InLimit: true}], 2
func (r *Ruleset) PartnersOf(ch Character) (partners []Partner, limit int) {
	limit = PartnerLimit(ch.Level)
	partners = slices.Concat(r.powerPartners(ch), r.boughtAnimals(ch), r.spellPartners(ch))
	r.raiseThePartners(partners, ch.ActiveEffects)
	lendThePartners(partners, ch.LentPartners)
	partners = append(partners, borrowedPartners(ch)...)
	seatPartners(partners, limit)
	// O veredito da montaria pede a vaga (a que passou do limite não se monta), e o benefício pede a montaria.
	for i := range partners {
		p := &partners[i]
		r.settleTheMount(p, ch, limit)
		p.Modifiers, p.WhenMounted, p.Unmodeled = partnerBenefit(*p)
		p.Modifiers = withKeyAttribute(p.Modifiers, keyAttributeOf(ch, *p))
		// A espécie de montaria que um poder dá é animal (p262); a da magia, só quando o verbete dela o diz.
		p.Animal = p.Animal || p.ItemID != 0 || p.SpellID == "" && mountTypeOf(*p) != nil
		p.LoanRefusal = loanRefusal(ch, *p)
		p.PresenceEffectID = presenceOf(ch, *p)
	}
	return partners, limit
}

// seatPartners dá as vagas do limite (p260), na ordem da lista: os parceiros dos poderes, na ordem em que a ficha
// os pegou, depois os animais comprados, na ordem da mochila, e por fim os das magias: o que passa do limite é o
// temporário que um efeito fornece (p260). O parceiro especial não ocupa vaga e sempre soma
// (p38, p54, p85); o que outro personagem passou vem no fim de todos (decisão do dono); o animal
// que não serve ao personagem não ocupa vaga e não soma; os outros cabem até o limite, e
// quem chegou depois fica de fora (decisão do dono). O que o livro põe fora do limite sem ser especial (o Antigo
// Mestre, p94) também soma sem vaga, e o parceiro chamado que está ausente e o que ajuda um aliado não ocupam vaga nem
// somam.
func seatPartners(partners []Partner, limit int) {
	taken := 0
	for i := range partners {
		p := &partners[i]
		switch {
		case p.Absent, p.WithAlly:
			p.InLimit = false
		case p.Special, p.OutsideLimit:
			p.InLimit = true
		case p.Idle != "":
			p.InLimit = false
		default:
			p.InLimit = taken < limit
			taken++
		}
	}
}

// partnerBonusType é o balde do que o TIPO do parceiro dá: efeitos de parceiros acumulam com os de outras fontes, mas não
// entre si (p226). O `extra` fica fora dele, porque a fonte é o poder que o dá.
const partnerBonusType = "partner"

// partnerBenefit é o que o parceiro dá no patamar dele: os bônus de todos os tipos, com o do original em dobro
// quando o parceiro é `Doubled`, e o resto em palavras. O da montaria — o da espécie e o `extra` de quem tem uma —
// sai à parte, porque só soma montado.
func partnerBenefit(p Partner) (counted, whenMounted []Modifier, unmodeled string) {
	var mods []Modifier
	var words []string
	riding := mountTypeOf(p) != nil
	for i, kind := range p.Types {
		doubled := p.Doubled && i == 0
		prefix := ""
		if doubled {
			prefix = "em dobro: "
		}
		for _, t := range kind.Tiers {
			if t.Tier != p.tierOf(kind) {
				continue
			}
			for _, m := range t.Modifiers {
				if doubled {
					m.Amount *= 2
				}
				if BonusTypeAccumulates(m.BonusType) {
					m.BonusType = partnerBonusType
				}
				if kind.Mount != nil {
					whenMounted = append(whenMounted, m)
					continue
				}
				mods = append(mods, m)
			}
			if t.Unmodeled != "" {
				words = append(words, prefix+t.Unmodeled)
			}
		}
	}
	if riding {
		whenMounted = append(whenMounted, p.extra...)
	} else {
		mods = append(mods, p.extra...)
	}
	return mods, whenMounted, strings.Join(words, " · ")
}

// KeyAttribute é o atributo que o catálogo escreve como "o atributo-chave" de quem tem o parceiro (o rato e o sapo do
// familiar, p38): o motor o troca pelo atributo de conjuração da classe que deu o parceiro, que no arcanista é o do
// caminho. O catálogo não pode escrever a Inteligência, porque o feiticeiro conjura com Carisma.
const KeyAttribute = "key"

// withKeyAttribute troca o `KeyAttribute` dos modificadores pelo atributo-chave `key`, no alvo e na escala. Sem classe
// que conjure, `key` é vazio, e o modificador não alcança atributo nenhum.
func withKeyAttribute(mods []Modifier, key string) []Modifier {
	for i, m := range mods {
		if m.Target.Attribute == KeyAttribute {
			mods[i].Target.Attribute = key
		}
		if m.Scale != nil && m.Scale.Attribute == KeyAttribute {
			scale := *m.Scale
			scale.Attribute = key
			mods[i].Scale = &scale
		}
	}
	return mods
}

// partnerTypesByID são os tipos de parceiro pelo id, que é o da opção na escolha do poder. A espécie
// que usa os números de outra (o pônei, o lobo) recebe os patamares dela aqui.
func partnerTypesByID(types []PartnerType) map[string]*PartnerType {
	out := make(map[string]*PartnerType, len(types))
	for i := range types {
		out[types[i].ID] = &types[i]
	}
	// A variante é uma CÓPIA com os patamares da outra: escrever pelo ponteiro mudaria a fatia de quem chamou.
	for id, kind := range out {
		if kind.Mount != nil && kind.Mount.SameAs != "" {
			if same := out[kind.Mount.SameAs]; same != nil {
				variant := *kind
				variant.Tiers = same.Tiers
				out[id] = &variant
			}
		}
	}
	return out
}

// PartnersWithOutdone são os parceiros da ficha e o limite, como o `PartnersOf`, e cada um sabe que bônus dele não somam
// (`Partner.IsOutdone`). Quem diz é a conta da ficha, e não uma segunda disputa: a coleta parte dos parceiros, e por isso o
// `PartnersOf` não pode perguntar a ela.
func (r *Ruleset) PartnersWithOutdone(ch Character) ([]Partner, int) {
	partners, limit := r.PartnersOf(ch)
	if len(partners) < 2 {
		return partners, limit
	}
	lost := map[string]map[string]bool{}
	for target, stat := range r.EffectsOf(ch, nil).ByTarget {
		for _, c := range stat.Dropped {
			if lost[c.SourceID] == nil {
				lost[c.SourceID] = map[string]bool{}
			}
			lost[c.SourceID][target] = true
		}
	}
	for i := range partners {
		partners[i].outdone = lost[partnerSourcePrefix+partners[i].Key()]
	}
	return partners, limit
}

// IsOutdone diz que o bônus do parceiro não soma, porque o de outro parceiro no mesmo número é maior ou veio antes (p226).
func (p Partner) IsOutdone(m Modifier) bool { return p.outdone[targetKey(m.Target)] }

// partnerSourcePrefix abre o `SourceID` de um parceiro na coleta, para ele não se confundir com o poder que o dá.
const partnerSourcePrefix = "partner:"

// GiverName é o parceiro como quem dá um número ou uma imunidade à ficha: "Familiar: falcão".
func (p Partner) GiverName() string { return p.Source + ": " + p.Label() }

// WordedEffects são os efeitos em texto que o parceiro dá no patamar dele.
func (p Partner) WordedEffects() []transcript.WordedEffect {
	var worded []transcript.WordedEffect
	for _, kind := range p.Types {
		for _, tier := range kind.Tiers {
			if tier.Tier == p.tierOf(kind) {
				worded = append(worded, tier.WordedEffects...)
			}
		}
	}
	return worded
}

// partnerActiveItems é a FONTE da coleta: um item por parceiro que cabe no limite, com o bônus do patamar dele, e as
// penalidades de PM dos que a magia tornou permanentes. O que a montaria dá montada não está aqui: é de estar montado
// (`ridingAsAnItem`).
func (r *Ruleset) partnerActiveItems(ch Character) []ActiveItem {
	out := permanentPartnerItems(ch)
	partners, _ := r.PartnersOf(ch)
	for _, p := range partners {
		if !p.InLimit || len(p.Modifiers) == 0 {
			continue
		}
		out = append(out, ActiveItem{
			SourceID:  partnerSourcePrefix + p.Key(),
			Source:    p.GiverName(),
			Equipped:  &vestedWear,
			Modifiers: append([]Modifier(nil), p.Modifiers...),
		})
	}
	return out
}
