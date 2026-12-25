package sheet

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// OS GESTOS SOBRE O PARCEIRO DA MAGIA EM VIGOR: mandá-lo embora, mandá-lo ajudar outra criatura, e descer dele.

// PartnerDismissed é um parceiro da magia mandado embora, com os outros dela ainda na ficha.
type PartnerDismissed struct {
	EffectID int64 `json:"effectId"`
	Position int64 `json:"position"`
}

func (PartnerDismissed) FactKind() string { return "partner-dismissed" }

func (f PartnerDismissed) applyTo(s *CharacterState) error {
	return s.changeEffect(f.EffectID, func(e *ActiveEffect) {
		e.Partners = without(e.Partners, func(p engine.EffectPartner) bool { return p.Position == f.Position })
	})
}

// DismissPartner manda embora um parceiro da magia, e desmonta quem estava nele. O último encerra a magia, que sem ele
// não faz nada.
//
//	err := d.DismissPartner(41, 2)
func (d *Decision) DismissPartner(effectID, position int64) error {
	effect, _, err := d.effectPartner(effectID, position)
	if err != nil {
		return err
	}
	if len(effect.Partners) == 1 {
		return d.EndEffects(effectID)
	}
	if err := d.leavesTheSheet(effectID, position); err != nil {
		return err
	}
	return d.add(PartnerDismissed{EffectID: effectID, Position: position})
}

// PartnerHelpSet é quem o parceiro da magia ajuda agora: uma criatura sem ficha na mesa, ou quem o conjurou.
type PartnerHelpSet struct {
	EffectID int64 `json:"effectId"`
	Position int64 `json:"position"`
	WithAlly bool  `json:"withAlly"`
}

func (PartnerHelpSet) FactKind() string { return "partner-help-set" }

func (f PartnerHelpSet) applyTo(s *CharacterState) error {
	return s.changeEffect(f.EffectID, func(e *ActiveEffect) {
		partners := slices.Clone(e.Partners)
		for i := range partners {
			if partners[i].Position == f.Position {
				partners[i].WithAlly = f.WithAlly
			}
		}
		e.Partners = partners
	})
}

// SetPartnerHelp manda o parceiro da magia ajudar uma criatura sem ficha na mesa, ou voltar a ajudar quem o conjurou, na
// magia que deixa comandá-lo (p179). O passado a um personagem volta antes. Quem estava montado nele desce. Pedir o que já vale não faz nada.
//
//	err := d.SetPartnerHelp(41, 2, true)
func (d *Decision) SetPartnerHelp(effectID, position int64, withAlly bool) error {
	effect, partner, err := d.effectPartner(effectID, position)
	if err != nil {
		return err
	}
	spell, known := book.SpellByID(effect.CatalogID)
	if !known || spell.Partner == nil || !spell.Partner.Commanded {
		return fmt.Errorf("%s não deixa mandar o parceiro ajudar outro", cmp.Or(spell.Name, effect.CatalogID))
	}
	if err := d.returnTheLentFrom(effectID, position); err != nil {
		return err
	}
	if partner.WithAlly == withAlly {
		return nil
	}
	if withAlly {
		if err := d.dismountFrom(effectID, position); err != nil {
			return err
		}
	}
	return d.add(PartnerHelpSet{EffectID: effectID, Position: position, WithAlly: withAlly})
}

// effectPartner é a linha em vigor e o parceiro daquele lugar dela, ou a recusa de quem não está mais na ficha.
func (d *Decision) effectPartner(effectID, position int64) (ActiveEffect, engine.EffectPartner, error) {
	for _, effect := range d.sheet.Effects {
		for _, partner := range effect.Partners {
			if effect.ID == effectID && partner.Position == position {
				return effect, partner, nil
			}
		}
	}
	return ActiveEffect{}, engine.EffectPartner{}, errors.New("este parceiro não está mais na ficha")
}

// partsWithTheReplaced desmonta e traz de volta os parceiros que a conjuração nova trocou.
func (d *Decision) partsWithTheReplaced(applied EffectApplied) error {
	at := slices.IndexFunc(d.sheet.Effects, func(e ActiveEffect) bool { return e.ID == applied.Effect.ID })
	if at < 0 || applied.Partners == nil {
		return nil
	}
	for _, old := range d.sheet.Effects[at].Partners {
		if slices.ContainsFunc(applied.Partners, func(p engine.EffectPartner) bool { return p.Position == old.Position }) {
			continue
		}
		if err := d.leavesTheSheet(applied.Effect.ID, old.Position); err != nil {
			return err
		}
	}
	return nil
}

// leavesTheSheet é o que acontece com o parceiro daquele lugar antes de ele ir embora: quem o montava desce, e quem o
// recebeu o devolve.
func (d *Decision) leavesTheSheet(effectID, position int64) error {
	if err := d.dismountFrom(effectID, position); err != nil {
		return err
	}
	return d.returnTheLentFrom(effectID, position)
}

func (d *Decision) returnTheLentFrom(effectID, position int64) error {
	return d.returnTheLent(func(l engine.PartnerLoan) bool { return l.EffectID == effectID && l.Position == position })
}

// dismountFrom desmonta quem está no parceiro daquele lugar da linha, e não faz nada nos outros.
func (d *Decision) dismountFrom(effectID, position int64) error {
	riding := d.sheet.Riding
	if riding == nil || !strings.HasPrefix(riding.Partner, engine.SpellPartnerSource(effectID, position)+":") {
		return nil
	}
	return d.Dismount()
}
