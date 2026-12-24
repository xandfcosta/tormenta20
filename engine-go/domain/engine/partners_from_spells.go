package engine

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/catalog/transcript"
)

// O PARCEIRO DA MAGIA (Aliado Animal, p178; Montaria Arcana, p199; Conjurar Elemental, p185; Despertar Consciência,
// p190; Servo Morto-Vivo, p206): ele existe enquanto a linha em vigor dela vive. O tipo é escolhido ao conjurar, e não numa escolha da ficha, e
// por isso a linha guarda a lista: conjurar de novo acrescenta um parceiro, porque o livro não diz que a nova conjuração
// encerra a anterior, e o limite diz quem soma (p260). A sustentada é a exceção, e troca (p227).

// SpellPartner é o que o verbete da magia diz do parceiro dela — o `transcript.SpellPartner`.
type SpellPartner = transcript.SpellPartner

// PartnerNature é um morto-vivo do Servo Morto-Vivo — o `transcript.PartnerNature`.
type PartnerNature = transcript.PartnerNature

// NatureOfTheBrought é o morto-vivo que o parceiro da linha é, e se a magia os tem.
//
//	engine.NatureOfTheBrought(spell, brought) // {Nature: "carniçal", Named: "o carniçal", Tier: "veterano"}, true
func NatureOfTheBrought(spell SpellPartner, brought EffectPartner) (PartnerNature, bool) {
	at := slices.IndexFunc(spell.Natures, func(n PartnerNature) bool { return n.ID == brought.Nature })
	if at < 0 {
		return PartnerNature{}, false
	}
	return spell.Natures[at], true
}

// EffectPartner é um parceiro que a magia em vigor trouxe, como a linha dela o guarda.
type EffectPartner struct {
	// Position é o lugar dele na linha. Ela nunca se reaproveita enquanto a linha vive, porque a chave do parceiro
	// montado a leva.
	Position int64  `json:"position"`
	Type     string `json:"type"`
	Tier     string `json:"tier"`
	// SizeSteps são as categorias de tamanho a mais da montaria, e MaxPmPenalty a penalidade de PM do permanente.
	SizeSteps    int64 `json:"sizeSteps"`
	MaxPmPenalty int64 `json:"maxPmPenalty"`
	// SecondType é o segundo tipo escolhido, e Element o elemento do elemental, vazios nos outros. WithAlly é o parceiro
	// que ajuda um aliado: ele fica na lista, e o bônus é do outro.
	SecondType string `json:"secondType,omitempty"`
	Element    string `json:"element,omitempty"`
	WithAlly   bool   `json:"withAlly,omitempty"`
	// Raises é a chave do parceiro que a magia MELHOROU (`Partner.Key`), vazia na linha que trouxe um. Nela o Type é o
	// tipo que sobe um patamar, ou o que o parceiro mestre ganha.
	Raises string `json:"raises,omitempty"`
	// Nature é o morto-vivo do Servo Morto-Vivo (`SpellPartner.Natures`), vazia nos outros. O servo que só obedece tem o
	// Type vazio: ele está na linha, e não é parceiro.
	Nature string `json:"nature,omitempty"`
}

// SpellPartnerSource é a fonte do parceiro na posição `position` da linha em vigor `effectID`, que abre a chave dele
// (`Partner.Key`).
//
//	engine.SpellPartnerSource(41, 1) // "spell:41:1"
func SpellPartnerSource(effectID, position int64) string {
	return fmt.Sprintf("spell:%d:%d", effectID, position)
}

// PartnerType é o tipo de parceiro pelo id, com os patamares da espécie que ele copia, e se ele existe.
func (r *Ruleset) PartnerType(id string) (PartnerType, bool) {
	kind := r.book.partnerTypes[id]
	if kind == nil {
		return PartnerType{}, false
	}
	return *kind, true
}

// spellPartners são os parceiros que as magias em vigor trouxeram, na ordem das linhas e das conjurações, ainda sem
// vaga.
func (r *Ruleset) spellPartners(ch Character) []Partner {
	var out []Partner
	for _, effect := range ch.ActiveEffects {
		for _, brought := range effect.Partners {
			if brought.Raises != "" {
				continue
			}
			types, nature := r.typesOfTheBrought(effect.PartnerSpell, brought)
			if len(types) == 0 {
				continue
			}
			out = append(out, Partner{
				SourceID: SpellPartnerSource(effect.ID, brought.Position), Source: effect.PartnerSource,
				Types: types, Tier: brought.Tier, Nature: nature,
				OutsideLimit: effect.PartnerSpell.OutsideLimit, WithAlly: brought.WithAlly,
				SpellID: effect.CatalogID, EffectID: effect.ID, EffectPosition: brought.Position, MaxPmPenalty: brought.MaxPmPenalty,
			})
		}
	}
	return out
}

// typesOfTheBrought são os tipos do parceiro da magia — o que vem sempre, com o que ele dá nela, e os escolhidos, a
// montaria no porte da magia — e a natureza dele ("elemental do fogo", "carniçal").
func (r *Ruleset) typesOfTheBrought(spell SpellPartner, brought EffectPartner) (types []PartnerType, nature string) {
	damage := ""
	if at := slices.IndexFunc(spell.Elements, func(e transcript.PartnerElement) bool { return e.ID == brought.Element }); at >= 0 {
		nature, damage = spell.Elements[at].Nature, spell.Elements[at].Damage
	}
	if undead, known := NatureOfTheBrought(spell, brought); known {
		nature = undead.Nature
	}
	if always, known := r.PartnerType(spell.Always); known {
		always.Tiers = slices.Clone(always.Tiers)
		for i := range always.Tiers {
			always.Tiers[i].Unmodeled = strings.ReplaceAll(spell.AlwaysGives, "{dano}", damage)
		}
		types = append(types, always)
	}
	for _, id := range []string{brought.Type, brought.SecondType} {
		if kind, known := r.PartnerType(id); known {
			types = append(types, mountOfSize(kind, spell.Size, brought.SizeSteps))
		}
	}
	return types, nature
}

// mountOfSize é a espécie no porte que a magia dá (`size`, vazio no que mantém o da espécie), `steps` categorias maior,
// até o Colossal. O tipo que não é montaria não muda.
func mountOfSize(kind PartnerType, size string, steps int64) PartnerType {
	if kind.Mount == nil {
		return kind
	}
	mount := *kind.Mount
	if size != "" {
		mount.Sizes = []string{size}
	}
	grown := make([]string, 0, len(mount.Sizes))
	for _, own := range mount.Sizes {
		rank := min(slices.Index(sizeKeysByRank, own)+int(steps), len(sizeKeysByRank)-1)
		grown = append(grown, sizeKeysByRank[rank])
	}
	mount.Sizes = grown
	kind.Mount = &mount
	return kind
}

// permanentPartnerItems são as penalidades de PM das magias que o personagem tornou permanentes sobre um parceiro: elas
// valem enquanto a magia durar, com ou sem vaga, e mesmo que o parceiro melhorado não esteja mais lá (p224).
func permanentPartnerItems(ch Character) []ActiveItem {
	var out []ActiveItem
	for _, effect := range ch.ActiveEffects {
		for _, brought := range effect.Partners {
			if brought.MaxPmPenalty == 0 {
				continue
			}
			out = append(out, ActiveItem{
				SourceID: partnerSourcePrefix + SpellPartnerSource(effect.ID, brought.Position),
				Source:   effect.PartnerSource + " permanente", Equipped: &vestedWear,
				Modifiers: []Modifier{{Target: ModifierTarget{K: "maxPm"}, Amount: -int(brought.MaxPmPenalty), BonusType: "untyped"}},
			})
		}
	}
	return out
}
