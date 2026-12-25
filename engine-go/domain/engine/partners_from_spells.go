package engine

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"t20engine/domain/catalog/transcript"
)

// O PARCEIRO DA MAGIA (Aliado Animal, p178; Montaria Arcana, p199; Conjurar Elemental, p185; Despertar Consciência,
// p190; Servo Morto-Vivo, p206): ele existe enquanto a linha em vigor dela vive. O tipo é escolhido ao conjurar, e não numa escolha da ficha, e
// por isso a linha guarda a lista: conjurar de novo acrescenta um parceiro, porque o livro não diz que a nova conjuração
// encerra a anterior, e o limite diz quem soma (p260). A sustentada é a exceção, e troca (p227).

// SpellPartner é o que o verbete da magia diz do parceiro dela — o `transcript.SpellPartner`.
type SpellPartner = transcript.SpellPartner

// PartnerVariety é uma variedade do parceiro da magia — o `transcript.PartnerVariety`.
type PartnerVariety = transcript.PartnerVariety

// VarietyOfTheBrought é a variedade do parceiro da linha, vazia na magia que não as tem.
//
//	engine.VarietyOfTheBrought(spell, brought) // {Nature: "carniçal", Named: "o carniçal", Tier: "veterano"}
func VarietyOfTheBrought(spell SpellPartner, brought EffectPartner) PartnerVariety {
	at := slices.IndexFunc(spell.Varieties, func(v PartnerVariety) bool { return v.ID == brought.Variety })
	if at < 0 {
		return PartnerVariety{}
	}
	return spell.Varieties[at]
}

// CountedPartner é uma linha da escolha por quantidade: a variedade e um tipo dela.
type CountedPartner struct {
	Variety PartnerVariety
	Type    string
}

// CountedPartnersOf são as linhas do grupo, na ordem do verbete. A folha desenha um campo por linha e a regra lê a
// quantidade na mesma posição, e por isso as duas perguntam aqui.
//
//	engine.CountedPartnersOf(spell, group) // Minúsculo assassino, Minúsculo combatente, Pequeno combatente, Pequeno guardião
func CountedPartnersOf(spell SpellPartner, group transcript.PartnerGroup) []CountedPartner {
	var out []CountedPartner
	for _, variety := range spell.Varieties {
		if !slices.Contains(group.Varieties, variety.ID) {
			continue
		}
		for _, kind := range variety.Types {
			out = append(out, CountedPartner{Variety: variety, Type: kind})
		}
	}
	return out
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
	// SecondType é o segundo tipo escolhido, e Variety a variedade (`SpellPartner.Varieties`), vazios nos outros. WithAlly
	// é o parceiro que ajuda uma criatura sem ficha na mesa: ele fica na lista, e o bônus é dela.
	SecondType string `json:"secondType,omitempty"`
	Variety    string `json:"variety,omitempty"`
	WithAlly   bool   `json:"withAlly,omitempty"`
	// Raises é a chave do parceiro que a magia MELHOROU (`Partner.Key`), vazia na linha que trouxe um. Nela o Type é o
	// tipo que sobe um patamar, ou o que o parceiro mestre ganha.
	Raises string `json:"raises,omitempty"`
}

// EffectPartnerKind é o que a linha do parceiro da magia diz. Quem a lê pergunta aqui (`EffectPartner.Kind`), em vez de
// deduzir do campo vazio.
type EffectPartnerKind int

const (
	// PartnerBrought é o parceiro que a magia trouxe, e PartnerRaised a melhora num que a ficha já tinha.
	PartnerBrought EffectPartnerKind = iota
	PartnerRaised
	// PartnerOnlyObeys é o servo que não acompanha quem conjurou (p206): está na linha, e não é parceiro.
	PartnerOnlyObeys
)

// Kind é o sentido da linha.
//
//	engine.EffectPartner{Variety: "zumbi"}.Kind() // PartnerOnlyObeys: o servo sem tipo
func (p EffectPartner) Kind() EffectPartnerKind {
	switch {
	case p.Raises != "":
		return PartnerRaised
	case p.Type == "":
		return PartnerOnlyObeys
	}
	return PartnerBrought
}

// SpellPartnerSource é a fonte do parceiro na posição `position` da linha em vigor `effectID`, que abre a chave dele
// (`Partner.Key`).
//
//	engine.SpellPartnerSource(41, 1) // "spell:41:1"
func SpellPartnerSource(effectID, position int64) string {
	return spellPartnerOf(effectID) + strconv.FormatInt(position, 10)
}

func spellPartnerOf(effectID int64) string { return fmt.Sprintf("spell:%d:", effectID) }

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
			if brought.Kind() != PartnerBrought {
				continue
			}
			variety := VarietyOfTheBrought(effect.PartnerSpell, brought)
			types := r.typesOfTheBrought(effect.PartnerSpell, variety, brought)
			if len(types) == 0 {
				continue
			}
			out = append(out, Partner{
				SourceID: SpellPartnerSource(effect.ID, brought.Position), Source: effect.PartnerSource,
				Types: types, Tier: brought.Tier, Nature: variety.Nature, Stats: variety.Stats, Commanded: effect.PartnerSpell.Commanded,
				OutsideLimit: effect.PartnerSpell.OutsideLimit, WithAlly: brought.WithAlly, Animal: effect.PartnerSpell.Animal,
				SpellID: effect.CatalogID, EffectID: effect.ID, EffectPosition: brought.Position, MaxPmPenalty: brought.MaxPmPenalty,
			})
		}
	}
	return out
}

// typesOfTheBrought são os tipos do parceiro da magia — o que vem sempre, com o que ele dá nela, e os escolhidos, a
// montaria no porte da variedade ou da magia.
func (r *Ruleset) typesOfTheBrought(spell SpellPartner, variety PartnerVariety, brought EffectPartner) (types []PartnerType) {
	if always, known := r.PartnerType(spell.Always); known {
		always.Tiers = slices.Clone(always.Tiers)
		for i := range always.Tiers {
			always.Tiers[i].Unmodeled = strings.ReplaceAll(spell.AlwaysGives, "{dano}", variety.Damage)
		}
		types = append(types, always)
	}
	for _, id := range []string{brought.Type, brought.SecondType} {
		if kind, known := r.PartnerType(id); known {
			types = append(types, mountOfSize(kind, cmp.Or(variety.Size, spell.Size), brought.SizeSteps))
		}
	}
	return types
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
