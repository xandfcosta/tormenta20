package sheet

import (
	"slices"

	"t20engine/domain/engine"
)

// OS FATOS DOS EFEITOS ATIVOS: o efeito que um gesto aplica, as cargas dele, e o efeito que sai da ficha — por
// alguém (encerrado) ou pela duração (expirado). A montaria entra aqui porque a chamada aponta para o efeito que a
// mantém: o efeito que sai a leva, e quem decide isso grava o desmontar.

// EffectRow é a linha de um efeito ativo, como o fato a guarda.
type EffectRow struct {
	ID        int64  `json:"id"`
	Source    string `json:"source"`
	CatalogID string `json:"catalogId"`
	Scope     string `json:"scope"`
	Modifiers string `json:"modifiers"`
	CreatedAt string `json:"createdAt"`
}

// EffectApplied é um efeito posto na ficha, ou reescrito: a linha inteira como ficou. O da magia conjurada leva
// junto os aprimoramentos escolhidos, em JSON, o id do catalisador gasto, as cargas com que ela abre, quando as conta, e a lista dos parceiros
// que ela tem depois da conjuração, quando os traz.
type EffectApplied struct {
	Effect   EffectRow `json:"effect"`
	Augments *string   `json:"augments,omitempty"`
	Catalyst *string   `json:"catalyst,omitempty"`
	Charges  *int64    `json:"charges,omitempty"`

	Partners []engine.EffectPartner `json:"partners,omitempty"`
}

func (EffectApplied) FactKind() string { return "effect-applied" }

func (f EffectApplied) applyTo(s *CharacterState) error {
	s.putEffect(f.Effect)
	return s.changeEffect(f.Effect.ID, func(e *ActiveEffect) {
		if f.Augments != nil {
			// A CONJURAÇÃO NOVA troca as duas escolhas da anterior: sem catalisador, o de antes sai.
			e.Augments, e.Catalyst = f.Augments, f.Catalyst
		}
		if f.Charges != nil {
			e.Charges = f.Charges
		}
		if f.Partners != nil {
			e.Partners = f.Partners
		}
	})
}

// EffectChargesSet são as cargas que a magia em vigor ainda tem, depois de uma ser gasta.
type EffectChargesSet struct {
	EffectID  int64 `json:"effectId"`
	Remaining int64 `json:"remaining"`
}

func (EffectChargesSet) FactKind() string { return "effect-charges-set" }

func (f EffectChargesSet) applyTo(s *CharacterState) error {
	return s.changeEffect(f.EffectID, func(e *ActiveEffect) { e.Charges = &f.Remaining })
}

// EffectsEnded são os efeitos que alguém tirou da ficha: o jogador na aba Efeitos, a postura encerrada, o
// sustentado que não foi pago, o parceiro sacrificado.
type EffectsEnded struct {
	IDs []int64 `json:"ids"`
}

func (EffectsEnded) FactKind() string { return "effects-ended" }

func (f EffectsEnded) applyTo(s *CharacterState) error {
	s.dropEffects(f.IDs)
	return nil
}

// EffectsExpired são os efeitos cuja duração acabou — a vez, a cena, o dia —, com as durações que acabaram.
type EffectsExpired struct {
	Scopes []string `json:"scopes"`
	IDs    []int64  `json:"ids"`
}

func (EffectsExpired) FactKind() string { return "effects-expired" }

func (f EffectsExpired) applyTo(s *CharacterState) error {
	s.dropEffects(f.IDs)
	return nil
}

// Mounted é o personagem montado no parceiro. A montaria chamada por um poder aponta para o efeito que a mantém.
type Mounted struct {
	Partner          string `json:"partner"`
	PresenceEffectID *int64 `json:"presenceEffectId,omitempty"`
}

func (Mounted) FactKind() string { return "mounted" }

func (f Mounted) applyTo(s *CharacterState) error {
	s.Riding = &f
	return nil
}

// Dismounted é o personagem a pé: ele desceu, ou o efeito que mantinha a montaria saiu.
type Dismounted struct{}

func (Dismounted) FactKind() string { return "dismounted" }

func (Dismounted) applyTo(s *CharacterState) error {
	s.Riding = nil
	return nil
}

// dropEffects tira os efeitos `ids`, com as cargas e os aprimoramentos deles. A montaria que um
// deles mantém não sai aqui: quem decide o fim dele grava antes o desmontar.
func (s *CharacterState) dropEffects(ids []int64) {
	s.Effects = without(s.Effects, func(e ActiveEffect) bool { return slices.Contains(ids, e.ID) })
}
