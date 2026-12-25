package engine

import "slices"

// O PARCEIRO MELHORADO POR UMA MAGIA (Despertar Consciência, p190): um tipo dele sobe um patamar, ou, no que já é
// mestre, ele ganha outro tipo iniciante. Uma vez por parceiro, e enquanto a magia durar.

// partnerTiers são os patamares do menor ao maior (p260).
var partnerTiers = []string{"iniciante", "veterano", "mestre"}

// PartnerRaise é uma melhora que a magia pode fazer num parceiro da ficha: o parceiro, pela chave e pelo nome, o tipo e
// o patamar em que ele fica.
type PartnerRaise struct {
	Key     string
	Partner string
	Type    PartnerType
	Tier    string
	// Gains diz que o tipo é novo, o do parceiro que já era mestre.
	Gains bool
}

// PartnerRaises são as melhoras que a magia `spellID` pode fazer nos parceiros da ficha, com os tipos que ela dá ao
// mestre. Ficam de fora o que não tem patamar, o que não está presente, o que já foi melhorado ("apenas uma vez por
// parceiro") e o que a própria magia trouxe, porque o livro fala em OUTRO parceiro. Se o parceiro é um animal ou uma
// planta, quem diz é o mestre: a ficha não sabe.
//
//	world.PartnerRaises(druid, "despertar-consciencia", types) // [{Partner: "Companheiro Animal, guardião veterano", Tier: "mestre"}]
func (r *Ruleset) PartnerRaises(ch Character, spellID string, types []string) []PartnerRaise {
	partners, _ := r.PartnersOf(ch)
	var out []PartnerRaise
	for _, p := range partners {
		if p.Tier == "" || p.Absent || p.Idle != "" || p.WithAlly || p.LoanID != 0 || p.RaisedBy != "" || p.SpellID == spellID {
			continue
		}
		raise := PartnerRaise{Key: p.Key(), Partner: p.Source + ", " + p.Label(), Tier: tierAbove(p.Tier)}
		if raise.Tier != "" {
			for _, kind := range p.Types {
				raise.Type = kind
				out = append(out, raise)
			}
			continue
		}
		raise.Tier, raise.Gains = partnerTiers[0], true
		for _, id := range types {
			if kind, known := r.PartnerType(id); known && !hasPartnerType(p, id) {
				raise.Type = kind
				out = append(out, raise)
			}
		}
	}
	return out
}

// raiseThePartners aplica aos parceiros as melhoras das magias em vigor, uma por parceiro. A que aponta para um parceiro
// que a ficha não tem mais não acha ninguém.
func (r *Ruleset) raiseThePartners(partners []Partner, effects []ActiveEffectRow) {
	for _, effect := range effects {
		for _, up := range effect.Partners {
			at := slices.IndexFunc(partners, func(p Partner) bool { return up.Kind() == PartnerRaised && p.Key() == up.Raises && p.RaisedBy == "" })
			kind, known := r.PartnerType(up.Type)
			if at < 0 || !known {
				continue
			}
			p := &partners[at]
			switch {
			case !hasPartnerType(*p, up.Type):
				p.Types = append(slices.Clone(p.Types), kind)
				p.raisedTo = up.Tier
			case tierAbove(p.Tier) == "":
				// O parceiro subiu a mestre por conta própria depois da magia: não há patamar acima.
				continue
			default:
				p.raisedTo = tierAbove(p.Tier)
			}
			p.raisedType, p.RaisedBy = up.Type, effect.PartnerSource
		}
	}
}

// tierAbove é o patamar seguinte, ou vazio no mestre.
func tierAbove(tier string) string {
	at := slices.Index(partnerTiers, tier)
	if at < 0 || at == len(partnerTiers)-1 {
		return ""
	}
	return partnerTiers[at+1]
}

func hasPartnerType(p Partner, id string) bool {
	return slices.ContainsFunc(p.Types, func(kind PartnerType) bool { return kind.ID == id })
}
