package sheet

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/engine"
)

// OS PARCEIROS QUE A MAGIA TRAZ (ver GLOSSARY, **parceiro da magia**): quem conjura escolhe o tipo, os aprimoramentos
// dizem o patamar, quantos e por quanto tempo, e a linha em vigor guarda a lista.

// partnersCalled são os parceiros de uma conjuração e a duração da linha que os guarda. A lista vazia é a magia que não
// traz parceiro, ou a que o aprimoramento usa para outra coisa.
type partnersCalled struct {
	Partners []engine.EffectPartner
	Scope    string
}

// partnersCalledBy confere os tipos escolhidos e monta os parceiros da conjuração. A recusa vem antes de cobrar o PM: a
// magia cobrada que não traz ninguém seria o gesto mentindo (decisão do dono).
func partnersCalledBy(
	world *engine.Ruleset, onSheet SpellOnTheSheet, picks CastPicks,
) (partnersCalled, error) {
	spell := onSheet.Spell
	if spell.Partner == nil {
		return partnersCalled{}, nil
	}
	scope, err := engine.EffectScope(spell.Duration, spell.DurationNote, "")
	if err != nil {
		return partnersCalled{}, fmt.Errorf("a magia %q: %w", spell.ID, err)
	}
	count, brought := 1, engine.EffectPartner{Tier: spell.Partner.Tier}
	for _, pick := range picks.Augments {
		change := spell.Augments[pick.AugmentIndex].Partner
		if change == nil || pick.Stacks <= 0 {
			continue
		}
		if change.None {
			return partnersCalled{}, nil
		}
		if change.Tier != "" {
			brought.Tier = change.Tier
		}
		if change.Count > 0 {
			count = change.Count
		}
		if change.Permanent {
			scope = engine.Duration{Kind: engine.DurationPermanent}.Stored()
		}
		brought.SizeSteps += int64(change.SizeSteps * pick.Stacks)
		brought.MaxPmPenalty += int64(change.MaxPmPenalty)
	}
	types, err := partnerTypesPicked(world, onSheet, picks.PartnerTypes, count)
	if err != nil {
		return partnersCalled{}, err
	}
	called := partnersCalled{Scope: scope}
	for _, id := range types {
		partner := brought
		partner.Type = id
		called.Partners = append(called.Partners, partner)
	}
	return called, nil
}

// partnerTypesPicked são os `count` tipos escolhidos, ou a recusa: o que falta, o que a magia não dá e o repetido. Duas
// espécies de montaria são o MESMO tipo, o "montaria" da p260.
func partnerTypesPicked(
	world *engine.Ruleset, onSheet SpellOnTheSheet, picked []string, count int,
) ([]string, error) {
	spell := onSheet.Spell
	picked = slices.DeleteFunc(slices.Clone(picked), func(id string) bool { return id == "" })
	if len(picked) < count {
		if count == 1 {
			return nil, fmt.Errorf("escolha o tipo do parceiro antes de conjurar %s (p%d)", spell.Name, spell.BookPage)
		}
		return nil, fmt.Errorf("escolha o tipo dos %d parceiros antes de conjurar %s (p%d)", count, spell.Name, spell.BookPage)
	}
	// A folha manda também o segundo campo que o aprimoramento desligado escondeu: só contam os que a conjuração traz.
	picked = picked[:count]
	kinds := map[string]bool{}
	for _, id := range picked {
		kind, known := world.PartnerType(id)
		if !known || !slices.Contains(spell.Partner.Types, id) {
			return nil, fmt.Errorf("%s não traz um parceiro %q; os tipos dela são %s (p%d)",
				spell.Name, id, strings.Join(spell.Partner.Types, ", "), spell.BookPage)
		}
		if kind.Mount != nil {
			id = "montaria"
		}
		kinds[id] = true
	}
	if len(kinds) < count {
		return nil, fmt.Errorf("os %d parceiros de %s são de tipos diferentes, e as montarias são um tipo só (p%d)",
			count, spell.Name, spell.BookPage)
	}
	return picked, nil
}

// withPartners são os parceiros da linha com os da conjuração nova no fim, cada um na posição seguinte: conjurar de
// novo acrescenta (o livro não encerra a conjuração anterior), e quem diz quantos somam é o limite (p260).
func withPartners(kept, called []engine.EffectPartner) []engine.EffectPartner {
	out := slices.Clone(kept)
	next := int64(1)
	for _, partner := range kept {
		next = max(next, partner.Position+1)
	}
	for i, partner := range called {
		partner.Position = next + int64(i)
		out = append(out, partner)
	}
	return out
}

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
	at := slices.IndexFunc(d.sheet.Effects, func(e ActiveEffect) bool { return e.ID == effectID })
	if at < 0 || !slices.ContainsFunc(d.sheet.Effects[at].Partners, func(p engine.EffectPartner) bool { return p.Position == position }) {
		return errors.New("este parceiro não está mais na ficha")
	}
	if len(d.sheet.Effects[at].Partners) == 1 {
		return d.EndEffects(effectID)
	}
	if riding := d.sheet.Riding; riding != nil && strings.HasPrefix(riding.Partner, engine.SpellPartnerSource(effectID, position)+":") {
		if err := d.Dismount(); err != nil {
			return err
		}
	}
	return d.add(PartnerDismissed{EffectID: effectID, Position: position})
}
