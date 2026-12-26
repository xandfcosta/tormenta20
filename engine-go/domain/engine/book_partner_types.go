package engine

import (
	"slices"

	"t20engine/domain/catalog/transcript"
)

// partnerTypesFromBook são os tipos de parceiro do livro (p260-262) na forma do motor.
func partnerTypesFromBook() []PartnerType {
	out := make([]PartnerType, len(transcript.PartnerTypes))
	for i, kind := range transcript.PartnerTypes {
		// A espécie que usa os números de outra (o pônei, p262) não tem patamar próprio, e fica nil como no livro.
		var tiers []PartnerTier
		for _, tier := range kind.Tiers {
			tiers = append(tiers, PartnerTier{
				Tier:       tier.Tier,
				Modifiers:  ModifiersFromBook(tier.Modifiers),
				Unmodeled:  tier.Unmodeled,
				LandMetres: tier.LandMetres,
				FlyMetres:  tier.FlyMetres,
				Unrideable: tier.Unrideable,

				WordedEffects: slices.Clone(tier.WordedEffects),
			})
		}
		out[i] = PartnerType{ID: kind.ID, Name: kind.Name, BookPage: kind.BookPage, Tiers: tiers, Special: kind.Special}
		if kind.Mount != nil {
			mount := *kind.Mount
			mount.Sizes = bookStrings(mount.Sizes)
			out[i].Mount = &mount
		}
	}
	return out
}

// partnerGrantFromBook é o parceiro que um poder dá, na forma do motor; nil quando o poder não dá parceiro.
func partnerGrantFromBook(grant *transcript.PartnerGrant) *PartnerGrant {
	if grant == nil {
		return nil
	}
	return &PartnerGrant{
		Tiers:     slices.Clone(grant.Tiers),
		Type:      grant.Type,
		Upgrades:  grant.Upgrades,
		Gives:     grant.Gives,
		Modifiers: ModifiersFromBook(grant.Modifiers),

		PresentWhile: grant.PresentWhile,
		OutsideLimit: grant.OutsideLimit,
		Shape:        CopyOf(grant.Shape),
		Sacrifice:    grant.Sacrifice,
		Animal:       grant.Animal,
	}
}
