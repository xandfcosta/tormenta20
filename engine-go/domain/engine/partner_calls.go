package engine

import "slices"

// O PARCEIRO QUE VEM E VAI: o que diz se o parceiro chamado está presente, o que a presença dele permite (a forma,
// o sacrifício) e quem o acha pela ativação que o chama. A montagem do parceiro é do `partners.go`.

// Sacrificable diz que o dono pode sacrificar este parceiro ao sofrer dano: ele se sacrifica, está presente, não ajuda outro, e quem o
// sustenta é o efeito do Usar, que o sacrifício leva. O que a regra da mesa mantém não sai com o efeito, e o
// sacrifício que não destrói o cadáver daria a metade de graça.
func (p Partner) Sacrificable() bool {
	return p.Sacrifice != "" && !p.Absent && !p.WithAlly && p.CalledBy != "" && p.KeptBy == ""
}

// PartnerCalledBy é o parceiro que a ativação `activationID` chama, presente ou não, e se há um: sem o tipo
// escolhido o poder não dá parceiro nenhum, e o gesto Usar cobraria o PM sem chamar ninguém.
//
//	partners, _ := world.PartnersOf(knight)
//	_, ok := engine.PartnerCalledBy(partners, "class.cavaleiro.autoridade-feudal") // false até a ficha escolher o tipo
func PartnerCalledBy(partners []Partner, activationID string) (Partner, bool) {
	i := slices.IndexFunc(partners, func(p Partner) bool { return p.CalledBy == activationID })
	if i < 0 {
		return Partner{}, false
	}
	return partners[i], true
}

// hasEffectOf diz se a ficha tem em vigor o efeito da ativação `activationID`.
func hasEffectOf(ch Character, activationID string) bool {
	return slices.ContainsFunc(ch.ActiveEffects, func(e ActiveEffectRow) bool { return e.CatalogID == activationID })
}

// shapePartner dá ao parceiro o tipo da forma enquanto o efeito que a deu vive (decisão do dono): é o mesmo
// parceiro, com um tipo a mais, e não um segundo que disputaria a vaga.
func (r *Ruleset) shapePartner(ch Character, partner *Partner, shape *PartnerShape) {
	if shape == nil || !hasEffectOf(ch, shape.While) {
		return
	}
	if kind := r.book.partnerTypes[shape.Type]; kind != nil {
		partner.Types = append(partner.Types, *kind)
	}
}
