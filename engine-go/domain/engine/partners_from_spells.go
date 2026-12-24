package engine

import (
	"fmt"
	"slices"
)

// O PARCEIRO DA MAGIA (Aliado Animal, p178; Montaria Arcana, p199): ele existe enquanto a linha em vigor dela vive.
// O tipo é escolhido ao conjurar, e não numa escolha da ficha, e por isso a linha guarda a lista: conjurar de novo
// acrescenta um parceiro, porque o livro não diz que a nova conjuração encerra a anterior, e o limite diz quem soma
// (p260).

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
			kind, known := r.PartnerType(brought.Type)
			if !known {
				continue
			}
			out = append(out, Partner{
				SourceID: SpellPartnerSource(effect.ID, brought.Position), Source: effect.PartnerSource,
				Types: []PartnerType{grownMount(kind, brought.SizeSteps)}, Tier: brought.Tier,
				SpellID: effect.CatalogID, EffectID: effect.ID, EffectPosition: brought.Position, MaxPmPenalty: brought.MaxPmPenalty,
			})
		}
	}
	return out
}

// grownMount é a espécie `steps` categorias de tamanho maior, até o Colossal. O tipo que não é montaria não muda.
func grownMount(kind PartnerType, steps int64) PartnerType {
	if kind.Mount == nil || steps == 0 {
		return kind
	}
	mount := *kind.Mount
	mount.Sizes = make([]string, 0, len(kind.Mount.Sizes))
	for _, size := range kind.Mount.Sizes {
		rank := min(slices.Index(sizeKeysByRank, size)+int(steps), len(sizeKeysByRank)-1)
		mount.Sizes = append(mount.Sizes, sizeKeysByRank[rank])
	}
	kind.Mount = &mount
	return kind
}
