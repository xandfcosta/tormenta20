package engine

import "strings"

// OS PARCEIROS (p260-262): o NPC que se aventura com o grupo, não tem turno e dá ao personagem que ajuda o
// bônus do seu TIPO no seu PATAMAR. Hoje o parceiro vem só de um poder que o declara (`ClassPower.Partner`),
// o tipo sai da escolha do poder e o patamar, do nível NA CLASSE que o concede; e ele ajuda sempre o dono. Outro
// poder pode APRIMORAR um parceiro já dado: um segundo tipo, ou o dobro do tipo original (p62).

// PartnerType é um tipo de parceiro, com o que ele dá em cada patamar — o `transcript.PartnerType`.
type PartnerType struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	BookPage int           `json:"bookPage"`
	Tiers    []PartnerTier `json:"tiers"`
}

// PartnerTier é o que o tipo dá num patamar.
type PartnerTier struct {
	Tier      string     `json:"tier"`
	Modifiers []Modifier `json:"modifiers"`
	Unmodeled string     `json:"unmodeled"`
}

// PartnerGrant é o que um poder faz com parceiros. O que DÁ um traz os níveis na classe em que ele muda de
// patamar (`Tiers`). O que APRIMORA um que outro poder deu traz esse poder (`Upgrades`) e o que dá a ele
// (`Gives`): `PartnerSecondType`, com a escolha no par "companheiro:tipo", ou `PartnerDoubled`, com a escolha no
// companheiro.
type PartnerGrant struct {
	Tiers    []PartnerTierAt `json:"tiers"`
	Upgrades string          `json:"upgrades"`
	Gives    string          `json:"gives"`
}

// O que um aprimoramento dá ao parceiro (`PartnerGrant.Gives`).
const (
	PartnerSecondType = "second-type"
	PartnerDoubled    = "doubled"
)

// PartnerTierAt é o nível na classe a partir do qual o parceiro tem o patamar.
type PartnerTierAt struct {
	ClassLevel int    `json:"classLevel"`
	Tier       string `json:"tier"`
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

// PartnersOf são os parceiros do personagem, na ordem dos poderes e das escolhas, e o limite dele. Os primeiros,
// até o limite, cabem nele; quem chegou depois fica de fora (decisão do dono).
//
//	partners, limit := world.PartnersOf(druid) // [{Source: "Companheiro Animal", Types: [Guardião], Tier: "veterano", InLimit: true}], 2
func (r *Ruleset) PartnersOf(ch Character) (partners []Partner, limit int) {
	picks := parsePowerChoices(ch.PowerChoices)
	limit = PartnerLimit(ch.Level)
	owned := r.ownedPowersOfEveryClass(ch)
	var out []Partner
	for _, power := range owned {
		if power.Partner == nil || power.Partner.Upgrades != "" {
			continue
		}
		tier := partnerTierAt(*power.Partner, power.ClassLevel)
		if tier == "" {
			continue
		}
		for _, pick := range picks[power.ID] {
			kind := r.book.partnerTypes[pick]
			if kind == nil {
				continue
			}
			partner := Partner{SourceID: power.ID, Source: power.Name, Types: []PartnerType{*kind}, Tier: tier, InLimit: len(out) < limit}
			r.upgradePartner(&partner, owned, picks)
			partner.Modifiers, partner.Unmodeled = partnerBenefit(partner)
			out = append(out, partner)
		}
	}
	return out, limit
}

// upgradePartner aplica ao parceiro os aprimoramentos que apontam para ele: o poder que aprimora o que o deu, com
// a escolha no tipo original dele. O aprimoramento de um companheiro que a ficha não tem não acha ninguém.
func (r *Ruleset) upgradePartner(partner *Partner, owned []classPowerAtLevel, picks map[string][]string) {
	original := partner.Types[0].ID
	for _, power := range owned {
		if power.Partner == nil || power.Partner.Upgrades != partner.SourceID {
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
// quando o parceiro é `Doubled`, e o resto em palavras.
func partnerBenefit(p Partner) ([]Modifier, string) {
	var mods []Modifier
	var words []string
	for i, kind := range p.Types {
		doubled := p.Doubled && i == 0
		for _, t := range kind.Tiers {
			if t.Tier != p.Tier {
				continue
			}
			for _, m := range t.Modifiers {
				if doubled {
					m.Amount *= 2
				}
				mods = append(mods, m)
			}
			if t.Unmodeled == "" {
				continue
			}
			if doubled {
				words = append(words, "em dobro: "+t.Unmodeled)
			} else {
				words = append(words, t.Unmodeled)
			}
		}
	}
	return mods, strings.Join(words, " · ")
}

// partnerTypesByID são os tipos de parceiro da p260-261 pelo id, que é o da opção na escolha do poder.
func partnerTypesByID(types []PartnerType) map[string]*PartnerType {
	out := make(map[string]*PartnerType, len(types))
	for i := range types {
		out[types[i].ID] = &types[i]
	}
	return out
}

// partnerTierAt é o patamar do parceiro no nível na classe: o último degrau alcançado, ou vazio antes do primeiro.
func partnerTierAt(grant PartnerGrant, classLevel int) string {
	tier := ""
	for _, step := range grant.Tiers {
		if classLevel >= step.ClassLevel {
			tier = step.Tier
		}
	}
	return tier
}

// partnerSourcePrefix abre o `SourceID` de um parceiro na coleta, para ele não se confundir com o poder que o dá.
const partnerSourcePrefix = "partner:"

// partnerActiveItems é a FONTE da coleta: um item por parceiro que cabe no limite, com o bônus do patamar dele.
func (r *Ruleset) partnerActiveItems(ch Character) []ActiveItem {
	var out []ActiveItem
	partners, _ := r.PartnersOf(ch)
	for _, p := range partners {
		if !p.InLimit || len(p.Modifiers) == 0 {
			continue
		}
		out = append(out, ActiveItem{
			SourceID:  partnerSourcePrefix + p.SourceID + ":" + p.Types[0].ID,
			Source:    p.Source + ": " + strings.ToLower(p.Name()) + " " + p.Tier,
			Equipped:  &vestedWear,
			Modifiers: append([]Modifier(nil), p.Modifiers...),
		})
	}
	return out
}
