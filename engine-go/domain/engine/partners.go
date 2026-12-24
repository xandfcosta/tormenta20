package engine

import (
	"cmp"
	"slices"
	"strings"

	"t20engine/domain/catalog/transcript"
)

// OS PARCEIROS (p260-262): o NPC que se aventura com o grupo, não tem turno e dá ao personagem que ajuda o
// bônus do seu TIPO no seu PATAMAR. O parceiro vem de um poder que o declara (`Partner`), de classe ou geral; o
// tipo sai da escolha do poder, ou do próprio `Partner` quando é fixo (o Homúnculo, p69); e o patamar, do nível
// NA CLASSE que concede o poder, ou do nível do personagem no poder geral. Ele ajuda sempre o dono. Outro poder
// pode APRIMORAR um parceiro já dado: um segundo tipo, ou o dobro do tipo original (p62).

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
}

// PartnerGrant é o que um poder faz com parceiros — o `transcript.PartnerGrant`, com os modificadores do motor.
// O que DÁ um traz os níveis em que ele muda de patamar (`Tiers`) e, quando o tipo não é escolha, o tipo
// (`Type`). O que APRIMORA um que outro poder deu traz esse poder (`Upgrades`) e o que dá a ele (`Gives`):
// `PartnerSecondType`, com a escolha no par "companheiro:tipo"; `PartnerDoubled`, com a escolha no companheiro; ou
// `PartnerBenefit`, sem escolha, com os `Modifiers`.
type PartnerGrant struct {
	Tiers     []PartnerTierAt `json:"tiers"`
	Type      string          `json:"type"`
	Upgrades  string          `json:"upgrades"`
	Gives     string          `json:"gives"`
	Modifiers []Modifier      `json:"modifiers"`
	// PresentWhile e OutsideLimit são os do `transcript.PartnerGrant`: o parceiro que só existe enquanto o efeito
	// daquela ativação vive, e o que não ocupa vaga.
	PresentWhile string `json:"presentWhile"`
	OutsideLimit bool   `json:"outsideLimit"`
	// Shape é a forma do `transcript.PartnerShape`: o tipo a mais enquanto o efeito daquela ativação vive.
	Shape *PartnerShape `json:"shape"`
	// Sacrifice é o do `transcript.PartnerGrant`: o que se sacrifica para sofrer metade do dano.
	Sacrifice string `json:"sacrifice"`
}

// PartnerShape é o `transcript.PartnerShape`.
type PartnerShape = transcript.PartnerShape

// O que um aprimoramento dá ao parceiro (`PartnerGrant.Gives`).
const (
	PartnerSecondType = "second-type"
	PartnerDoubled    = "doubled"
	// PartnerBenefit são modificadores a mais: a Montaria Corajosa, +1d6 no dano corpo a corpo (p54).
	PartnerBenefit = "benefit"
)

// PartnerTierAt é o nível na classe a partir do qual o parceiro tem o patamar.
type PartnerTierAt = transcript.PartnerTierAt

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
	// Granted diz que o parceiro vem de um poder CONCEDIDO (o Zumbificar, p136): o `SourceID` é o id do catálogo
	// que o `Character.GodPowers` guarda.
	Granted bool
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
	// Serves são os tipos que o animal comprado serve a este personagem, quando são mais de um: a folha do item
	// oferece a escolha entre eles (o cão de caça do hynne treinado em Adestramento, p162).
	Serves []PartnerType
}

// Key é a identidade do parceiro na ficha: o poder que o dá e o tipo original. É o que o estado de montado guarda
// (`Character.Mount`).
func (p Partner) Key() string {
	return p.SourceID + ":" + p.Types[0].ID
}

// Label é o parceiro como a ficha o escreve: os tipos e o patamar ("guardião fortão veterano"), ou só os tipos no
// parceiro especial, que não tem patamar ("gato").
func (p Partner) Label() string {
	return strings.TrimSpace(strings.ToLower(p.Name()) + " " + p.Tier)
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
// os animais comprados, na ordem da mochila, e os que as magias trouxeram, na ordem em que chegaram. Quem cabe no
// limite é o `seatPartners` que diz.
//
//	partners, limit := world.PartnersOf(druid) // [{Source: "Companheiro Animal", Types: [Guardião], Tier: "veterano", InLimit: true}], 2
func (r *Ruleset) PartnersOf(ch Character) (partners []Partner, limit int) {
	limit = PartnerLimit(ch.Level)
	partners = slices.Concat(r.powerPartners(ch), r.boughtAnimals(ch), r.spellPartners(ch))
	seatPartners(partners, limit)
	// O veredito da montaria pede a vaga (a que passou do limite não se monta), e o benefício pede a montaria.
	for i := range partners {
		p := &partners[i]
		r.settleTheMount(p, ch, limit)
		p.Modifiers, p.WhenMounted, p.Unmodeled = partnerBenefit(*p)
		p.Modifiers = withKeyAttribute(p.Modifiers, spellcastingAttributeFor(ch, p.class))
	}
	return partners, limit
}

// seatPartners dá as vagas do limite (p260), na ordem da lista: os parceiros dos poderes, na ordem em que a ficha
// os pegou, depois os animais comprados, na ordem da mochila, e por fim os das magias: o que passa do limite é o
// temporário que um efeito fornece (p260). O parceiro especial não ocupa vaga e sempre soma
// (p38, p54, p85); o animal que não serve ao personagem não ocupa vaga e não soma; os outros cabem até o limite, e
// quem chegou depois fica de fora (decisão do dono). O que o livro põe fora do limite sem ser especial (o Antigo
// Mestre, p94) também soma sem vaga, e o parceiro chamado que está ausente não ocupa vaga nem soma.
func seatPartners(partners []Partner, limit int) {
	taken := 0
	for i := range partners {
		p := &partners[i]
		switch {
		case p.Absent:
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

// powerPartners são os parceiros que os poderes dão, na ordem dos poderes e das escolhas, ainda sem vaga.
func (r *Ruleset) powerPartners(ch Character) []Partner {
	picks := parsePowerChoices(ch.PowerChoices)
	owned := r.ownedPowersOfEveryClass(ch)
	var out []Partner
	for _, source := range r.partnerSources(ch, owned) {
		// O poder sem patamares dá o PARCEIRO ESPECIAL, que não tem patamar (p38, p54, p85); o que tem patamares
		// ainda não deu nada antes do primeiro.
		tier := partnerTierAt(*source.grant, source.level)
		if tier == "" && len(source.grant.Tiers) > 0 {
			continue
		}
		// O PARCEIRO QUE VEM E VAI só soma enquanto o efeito que o chamou vive (decisão do dono).
		called, kept := source.grant.PresentWhile, ""
		if called != "" {
			kept = r.partnerKeptBy(ch, called)
		}
		absent := called != "" && kept == "" && !hasEffectOf(ch, called)
		for _, pick := range source.kinds(picks) {
			kind := r.book.partnerTypes[pick]
			if kind == nil {
				continue
			}
			partner := Partner{
				SourceID: source.id, Source: source.name, Types: []PartnerType{*kind}, Tier: tier,
				Special: kind.Special, OutsideLimit: source.grant.OutsideLimit, CalledBy: called, Absent: absent, KeptBy: kept,
				Sacrifice: source.grant.Sacrifice, Granted: source.granted,
				extra: source.extra(picks), class: source.class,
			}
			r.upgradePartner(&partner, owned, picks)
			r.shapePartner(ch, &partner, source.grant.Shape)
			out = append(out, partner)
		}
	}
	return out
}

// partnerSource é um poder que DÁ parceiro, com o nível que decide o patamar.
type partnerSource struct {
	id, name string
	// class é a classe do poder, vazia no poder geral: é ela que diz o atributo-chave (`KeyAttribute`).
	class string
	// pickedIsTheType diz que a escolha do poder é o TIPO do parceiro. No poder da origem com tipo fixo ela é a
	// perícia que o animal do Amigo Especial dá (p85); no sem tipo fixo, é o tipo (o Antigo Mestre, p94).
	pickedIsTheType bool
	// granted diz que o poder é concedido, e não de classe, geral ou da origem.
	granted bool
	grant   *PartnerGrant
	level   int
}

// partnerSources são os poderes que dão parceiro, na ordem em que a ficha os pegou: é a ordem em que eles
// disputam o limite, e quem chegou depois fica de fora (decisão do dono). A ordem de chegada é a da lista de
// poderes da ficha, e não a do catálogo, que é a do `ownedPowersOfEveryClass`; o poder que a classe dá sem
// escolha não está na lista e vem antes. O patamar do poder de classe conta o nível NA CLASSE; o do poder geral,
// o do personagem.
func (r *Ruleset) partnerSources(ch Character, owned []classPowerAtLevel) []partnerSource {
	var out []partnerSource
	for _, power := range owned {
		if power.Partner != nil && power.Partner.Upgrades == "" {
			out = append(out, partnerSource{
				id: power.ID, name: power.Name, class: power.ClassName, grant: power.Partner, level: power.ClassLevel,
				pickedIsTheType: true,
			})
		}
	}
	for _, id := range r.chosenGeneralPowers(ch).list {
		if power := r.getGeneralPower(id); power != nil && power.Partner != nil {
			out = append(out, partnerSource{id: power.ID, name: power.Name, grant: power.Partner, level: ch.Level, pickedIsTheType: true})
		}
	}
	// O poder CONCEDIDO conta o nível do personagem, como o geral: não há classe que o conceda.
	for _, power := range r.grantedPowersInForce(ch) {
		if power.Partner != nil {
			out = append(out, partnerSource{id: power.ID, name: power.Name, grant: power.Partner, level: ch.Level, pickedIsTheType: true, granted: true})
		}
	}
	if origin := r.getOrigin(ch.Origin); origin != nil && origin.UniquePower.Partner != nil &&
		slices.Contains(parseChoiceSet(ch.OriginChoices).list, origin.UniquePower.ID) {
		unique := origin.UniquePower
		out = append(out, partnerSource{
			id: unique.ID, name: unique.Name, grant: unique.Partner, level: ch.Level,
			pickedIsTheType: unique.Partner.Type == "",
		})
	}
	taken := parseChoiceSet(ch.ClassPowers).list
	slices.SortStableFunc(out, func(a, b partnerSource) int {
		return cmp.Compare(slices.Index(taken, a.id), slices.Index(taken, b.id))
	})
	return out
}

// kinds são os tipos do parceiro deste poder: a escolha, quando ela é o tipo, ou o tipo FIXO, que vale sem escolha —
// o Homúnculo não tem escolha, e o cavalo do cavaleiro é o cavalo até a ficha escolher outra espécie (p55).
func (s partnerSource) kinds(picks map[string][]string) []string {
	var kinds []string
	if s.pickedIsTheType {
		kinds = picks[s.id]
	}
	if len(kinds) == 0 && s.grant.Type != "" {
		kinds = []string{s.grant.Type}
	}
	return kinds
}

// extra é o bônus que o poder dá ao parceiro além do tipo, com a escolha do poder no alvo quando ela não é o tipo
// (a perícia do animal do Amigo Especial, p85).
func (s partnerSource) extra(picks map[string][]string) []Modifier {
	if s.pickedIsTheType {
		return slices.Clone(s.grant.Modifiers)
	}
	return expandChoiceModifiers(s.grant.Modifiers, picks[s.id], nil)
}

// upgradePartner aplica ao parceiro os aprimoramentos que apontam para ele: o poder que aprimora o que o deu, com
// a escolha no tipo original dele. O aprimoramento de um companheiro que a ficha não tem não acha ninguém.
func (r *Ruleset) upgradePartner(partner *Partner, owned []classPowerAtLevel, picks map[string][]string) {
	original := partner.Types[0].ID
	for _, power := range owned {
		if power.Partner == nil || power.Partner.Upgrades != partner.SourceID {
			continue
		}
		if power.Partner.Gives == PartnerBenefit {
			partner.extra = append(partner.extra, power.Partner.Modifiers...)
			continue
		}
		for _, pick := range picks[power.ID] {
			companion, second, _ := strings.Cut(pick, ":")
			if companion != original {
				continue
			}
			switch power.Partner.Gives {
			case PartnerDoubled:
				partner.Doubled = true
			case PartnerSecondType:
				if kind := r.book.partnerTypes[second]; kind != nil {
					partner.Types = append(partner.Types, *kind)
				}
			}
		}
	}
}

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
			if t.Tier != p.Tier {
				continue
			}
			for _, m := range t.Modifiers {
				if doubled {
					m.Amount *= 2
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

// partnerTierAt é o patamar do parceiro no nível que conta para ele: o último degrau alcançado, ou vazio antes do
// primeiro.
func partnerTierAt(grant PartnerGrant, level int) string {
	tier := ""
	for _, step := range grant.Tiers {
		if level >= step.Level {
			tier = step.Tier
		}
	}
	return tier
}

// partnerSourcePrefix abre o `SourceID` de um parceiro na coleta, para ele não se confundir com o poder que o dá.
const partnerSourcePrefix = "partner:"

// partnerActiveItems é a FONTE da coleta: um item por parceiro que cabe no limite, com o bônus do patamar dele, e a
// penalidade de PM do que a magia tornou permanente, que vale mesmo fora do limite. O que a montaria
// dá montada não está aqui: é de estar montado (`ridingAsAnItem`).
func (r *Ruleset) partnerActiveItems(ch Character) []ActiveItem {
	var out []ActiveItem
	partners, _ := r.PartnersOf(ch)
	for _, p := range partners {
		var mods []Modifier
		if p.InLimit {
			mods = append(mods, p.Modifiers...)
		}
		if p.MaxPmPenalty > 0 {
			mods = append(mods, Modifier{Target: ModifierTarget{K: "maxPm"}, Amount: -int(p.MaxPmPenalty), BonusType: "untyped"})
		}
		if len(mods) == 0 {
			continue
		}
		out = append(out, ActiveItem{
			SourceID:  partnerSourcePrefix + p.Key(),
			Source:    p.Source + ": " + p.Label(),
			Equipped:  &vestedWear,
			Modifiers: mods,
		})
	}
	return out
}
