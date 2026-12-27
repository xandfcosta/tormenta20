package sheet

import "t20engine/domain/engine"

// CampaignLeft é a cópia que saiu da campanha: ela vira um rascunho, a ficha solta de quem a joga, com tudo o que viveu na
// mesa. O vínculo com o rascunho de que ela nasceu sai junto, porque é ele que diz que a ficha é uma cópia.
type CampaignLeft struct{}

func (CampaignLeft) FactKind() string { return "campaign-left" }

func (CampaignLeft) applyTo(s *CharacterState) error {
	s.CampaignID, s.SourceCharacterID = nil, nil
	return nil
}

// LeaveCampaign solta a ficha da campanha. Os parceiros que ela passou voltam: só se passa um a quem é da mesma mesa.
//
//	err := decision.LeaveCampaign()
func (d *Decision) LeaveCampaign() error {
	if err := d.returnTheLent(func(engine.PartnerLoan) bool { return true }); err != nil {
		return err
	}
	return d.add(CampaignLeft{})
}
