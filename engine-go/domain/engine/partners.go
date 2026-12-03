package engine

import "strings"

// OS PARCEIROS (p260-262): o NPC que se aventura com o grupo, não tem turno e dá ao personagem que ajuda o
// bônus do seu TIPO no seu PATAMAR. Hoje o parceiro vem só de um poder que o declara (`ClassPower.Partner`),
// o tipo sai da escolha do poder e o patamar, do nível NA CLASSE que o concede; e ele ajuda sempre o dono.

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

// PartnerGrant é o parceiro que um poder dá: os níveis na classe em que ele muda de patamar.
type PartnerGrant struct {
	Tiers []PartnerTierAt `json:"tiers"`
}

// PartnerTierAt é o nível na classe a partir do qual o parceiro tem o patamar.
type PartnerTierAt struct {
	ClassLevel int    `json:"classLevel"`
	Tier       string `json:"tier"`
}

// Partner é um parceiro que o personagem tem: de que poder ele vem, o tipo, o patamar e se ele cabe no limite.
// O que passa do limite continua na lista, para a ficha o mostrar marcado, e não soma nada.
type Partner struct {
	SourceID  string
	Source    string
	Type      PartnerType
	Tier      string
	InLimit   bool
	Modifiers []Modifier
	// Unmodeled é a parte do benefício que o motor ainda não soma, em palavras.
	Unmodeled string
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
//	partners, limit := world.PartnersOf(druid) // [{Source: "Companheiro Animal", Type: Guardião, Tier: "veterano", InLimit: true}], 2
func (r *Ruleset) PartnersOf(ch Character) (partners []Partner, limit int) {
	picks := parsePowerChoices(ch.PowerChoices)
	limit = PartnerLimit(ch.Level)
	var out []Partner
	for _, power := range r.ownedPowersOfEveryClass(ch) {
		if power.Partner == nil {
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
			partner := Partner{SourceID: power.ID, Source: power.Name, Type: *kind, Tier: tier, InLimit: len(out) < limit}
			for _, t := range kind.Tiers {
				if t.Tier == tier {
					partner.Modifiers, partner.Unmodeled = t.Modifiers, t.Unmodeled
				}
			}
			out = append(out, partner)
		}
	}
	return out, limit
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
			SourceID:  partnerSourcePrefix + p.SourceID + ":" + p.Type.ID,
			Source:    p.Source + ": " + strings.ToLower(p.Type.Name) + " " + p.Tier,
			Equipped:  &vestedWear,
			Modifiers: append([]Modifier(nil), p.Modifiers...),
		})
	}
	return out
}
