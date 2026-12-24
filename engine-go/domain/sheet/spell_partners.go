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

// OS PARCEIROS QUE A MAGIA TRAZ (ver GLOSSARY, **parceiro da magia**): quem conjura escolhe o tipo, os aprimoramentos
// dizem o patamar, quantos e por quanto tempo, e a linha em vigor guarda a lista.

// partnersCalled são os parceiros de uma conjuração e a duração da linha que os guarda. A lista vazia é a magia que não
// traz parceiro, ou a que o aprimoramento usa para outra coisa.
type partnersCalled struct {
	Partners []engine.EffectPartner
	Scope    string
}

// PartnerPick é o que quem conjura escolhe para um parceiro da magia: o tipo, o segundo tipo do elemental Enorme e se
// ele ajuda um aliado. Com Raises, a chave de um parceiro da ficha, a magia o melhora em vez de trazer outro, e o Type é
// o tipo que muda. Na magia por elemento e na dos mortos-vivos, a posição na lista é a deles no verbete.
type PartnerPick struct {
	Type       string
	SecondType string
	WithAlly   bool
	Raises     string
	// OnlyObeys é o servo que não acompanha quem conjurou (p206): ele fica na linha sem ser parceiro.
	OnlyObeys bool
}

// partnersAsked é o que os aprimoramentos escolhidos pedem dos parceiros da magia, e a duração da linha.
type partnersAsked struct {
	engine.EffectPartner
	scope        string
	count        int
	typesEach    int
	everyElement bool
	none         bool
}

func partnersAskedOf(onSheet SpellOnTheSheet, augments []AugmentPick) (partnersAsked, error) {
	spell := onSheet.Spell
	scope, err := engine.EffectScope(spell.Duration, spell.DurationNote, spell.Partner.Lasts)
	if err != nil {
		return partnersAsked{}, fmt.Errorf("a magia %q: %w", spell.ID, err)
	}
	asked := partnersAsked{EffectPartner: engine.EffectPartner{Tier: spell.Partner.Tier}, scope: scope, count: 1, typesEach: 1}
	if natures := spell.Partner.Natures; len(natures) > 0 {
		asked.Nature = natures[0].ID
	}
	changedNature := false
	for _, pick := range augments {
		change := spell.Augments[pick.AugmentIndex].Partner
		if change == nil || pick.Stacks <= 0 {
			continue
		}
		if change.Nature != "" {
			if changedNature {
				return partnersAsked{}, fmt.Errorf("%s cria um morto-vivo por vez: escolha um aprimoramento só (p%d)", spell.Name, spell.BookPage)
			}
			asked.Nature, changedNature = change.Nature, true
		}
		asked.none = asked.none || change.None
		asked.everyElement = asked.everyElement || change.EveryElement
		asked.Tier = cmp.Or(change.Tier, asked.Tier)
		asked.count = cmp.Or(change.Count, asked.count)
		asked.typesEach = cmp.Or(change.TypesEach, asked.typesEach)
		if change.Permanent {
			asked.scope = engine.Duration{Kind: engine.DurationPermanent}.Stored()
		}
		asked.SizeSteps += int64(change.SizeSteps * pick.Stacks)
		asked.MaxPmPenalty += int64(change.MaxPmPenalty)
	}
	return asked, nil
}

// partnersCalledBy confere as escolhas e monta os parceiros da conjuração. A recusa vem antes de cobrar o PM: a magia
// cobrada que não traz ninguém seria o gesto mentindo (decisão do dono).
func partnersCalledBy(
	world *engine.Ruleset, ec engine.Character, onSheet SpellOnTheSheet, picks CastPicks,
) (partnersCalled, error) {
	spell := onSheet.Spell
	if spell.Partner == nil {
		return partnersCalled{}, nil
	}
	asked, err := partnersAskedOf(onSheet, picks.Augments)
	if err != nil || asked.none {
		return partnersCalled{}, err
	}
	called := partnersCalled{Scope: asked.scope}
	switch {
	case len(spell.Partner.Elements) > 0:
		called.Partners, err = elementalsPicked(world, spell, asked, picks)
	case len(spell.Partner.Natures) > 0:
		called.Partners, err = servantPicked(world, spell, asked, picks)
	case len(picks.Partners) > 0 && picks.Partners[0].Raises != "":
		called.Partners, err = partnerRaisePicked(world, ec, spell, asked, picks.Partners[0])
	default:
		called.Partners, err = partnersPicked(world, spell, asked, picks)
	}
	return called, err
}

// partnersPicked são os `count` parceiros escolhidos na lista da magia, cada um de um tipo.
func partnersPicked(
	world *engine.Ruleset, spell book.Spell, asked partnersAsked, picks CastPicks,
) ([]engine.EffectPartner, error) {
	what := "o tipo do parceiro"
	if asked.count > 1 {
		what = fmt.Sprintf("o tipo dos %d parceiros", asked.count)
	}
	ids := make([]string, 0, len(picks.Partners))
	for _, pick := range picks.Partners {
		ids = append(ids, pick.Type)
	}
	types, err := partnerTypesPicked(world, spell, what, spell.Partner.Types, ids, asked.count)
	if err != nil {
		return nil, err
	}
	var out []engine.EffectPartner
	for _, id := range types {
		partner := asked.EffectPartner
		partner.Type = id
		out = append(out, partner)
	}
	return out, nil
}

// elementalsPicked são os elementais do Conjurar Elemental (p185): o do elemento escolhido, ou um de cada, cada um com
// um ou dois tipos do elemento dele. Só com um de cada quem conjura diz quem cada um ajuda.
func elementalsPicked(
	world *engine.Ruleset, spell book.Spell, asked partnersAsked, picks CastPicks,
) ([]engine.EffectPartner, error) {
	var out []engine.EffectPartner
	for i, element := range spell.Partner.Elements {
		if !asked.everyElement && element.ID != picks.Element {
			continue
		}
		var pick PartnerPick
		if i < len(picks.Partners) {
			pick = picks.Partners[i]
		}
		what := "o tipo do " + element.Nature
		if asked.typesEach > 1 {
			what = fmt.Sprintf("os %d tipos do %s", asked.typesEach, element.Nature)
		}
		types, err := partnerTypesPicked(world, spell, what, element.Types, []string{pick.Type, pick.SecondType}, asked.typesEach)
		if err != nil {
			return nil, err
		}
		partner := asked.EffectPartner
		partner.Element, partner.Type, partner.WithAlly = element.ID, types[0], asked.everyElement && pick.WithAlly
		if len(types) > 1 {
			partner.SecondType = types[1]
		}
		out = append(out, partner)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("escolha o elemento antes de conjurar %s (p%d)", spell.Name, spell.BookPage)
	}
	return out, nil
}

// servantPicked é o morto-vivo da conjuração (p206), do tipo escolhido entre os dele, ou o que só obedece.
func servantPicked(
	world *engine.Ruleset, spell book.Spell, asked partnersAsked, picks CastPicks,
) ([]engine.EffectPartner, error) {
	at := slices.IndexFunc(spell.Partner.Natures, func(n engine.PartnerNature) bool { return n.ID == asked.Nature })
	if at < 0 {
		return nil, fmt.Errorf("%s não cria o morto-vivo %q", spell.Name, asked.Nature)
	}
	undead := spell.Partner.Natures[at]
	var pick PartnerPick
	if at < len(picks.Partners) {
		pick = picks.Partners[at]
	}
	servant := asked.EffectPartner
	servant.Tier = undead.Tier
	if pick.OnlyObeys && spell.Partner.MayOnlyObey {
		return []engine.EffectPartner{servant}, nil
	}
	types, err := partnerTypesPicked(world, spell, "o tipo d"+undead.Named, undead.Types, []string{pick.Type}, 1)
	if err != nil {
		return nil, err
	}
	servant.Type = types[0]
	return []engine.EffectPartner{servant}, nil
}

// partnerRaisePicked é a melhora escolhida, se a magia pode fazê-la nesta ficha.
func partnerRaisePicked(
	world *engine.Ruleset, ec engine.Character, spell book.Spell, asked partnersAsked, picked PartnerPick,
) ([]engine.EffectPartner, error) {
	if spell.Partner.Raises {
		for _, raise := range world.PartnerRaises(ec, spell.ID, spell.Partner.Types) {
			if raise.Key == picked.Raises && raise.Type.ID == picked.Type {
				up := asked.EffectPartner
				up.Type, up.Tier, up.Raises = raise.Type.ID, raise.Tier, raise.Key
				return []engine.EffectPartner{up}, nil
			}
		}
	}
	return nil, fmt.Errorf("%s não melhora o parceiro %q: ele tem de estar com você, e a magia só melhora uma vez por parceiro (p%d)",
		spell.Name, picked.Raises, spell.BookPage)
}

// partnerTypesPicked são os `count` tipos escolhidos entre os `offered`, ou a recusa: o que falta (`what`), o que a
// magia não dá e o repetido. Duas espécies de montaria são o MESMO tipo, o "montaria" da p260.
func partnerTypesPicked(
	world *engine.Ruleset, spell book.Spell, what string, offered, picked []string, count int,
) ([]string, error) {
	picked = slices.DeleteFunc(slices.Clone(picked), func(id string) bool { return id == "" })
	if len(picked) < count {
		return nil, fmt.Errorf("escolha %s antes de conjurar %s (p%d)", what, spell.Name, spell.BookPage)
	}
	// A folha manda também o segundo campo que o aprimoramento desligado escondeu: só contam os que a conjuração traz.
	picked = picked[:count]
	kinds := map[string]bool{}
	for _, id := range picked {
		kind, known := world.PartnerType(id)
		if !known || !slices.Contains(offered, id) {
			return nil, fmt.Errorf("%s não dá o tipo %q aqui; os tipos são %s (p%d)",
				spell.Name, id, strings.Join(offered, ", "), spell.BookPage)
		}
		if kind.Mount != nil {
			id = "montaria"
		}
		kinds[id] = true
	}
	if len(kinds) < count {
		return nil, fmt.Errorf("%s pede %d tipos diferentes, e as montarias são um tipo só (p%d)", spell.Name, count, spell.BookPage)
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
	if err := d.dismountFrom(effectID, position); err != nil {
		return err
	}
	return d.add(PartnerDismissed{EffectID: effectID, Position: position})
}

// dismountTheReplaced desmonta quem estava num parceiro que a conjuração nova trocou.
func (d *Decision) dismountTheReplaced(applied EffectApplied) error {
	at := slices.IndexFunc(d.sheet.Effects, func(e ActiveEffect) bool { return e.ID == applied.Effect.ID })
	if at < 0 || applied.Partners == nil {
		return nil
	}
	for _, old := range d.sheet.Effects[at].Partners {
		if slices.ContainsFunc(applied.Partners, func(p engine.EffectPartner) bool { return p.Position == old.Position }) {
			continue
		}
		if err := d.dismountFrom(applied.Effect.ID, old.Position); err != nil {
			return err
		}
	}
	return nil
}

// dismountFrom desmonta quem está no parceiro daquele lugar da linha, e não faz nada nos outros.
func (d *Decision) dismountFrom(effectID, position int64) error {
	riding := d.sheet.Riding
	if riding == nil || !strings.HasPrefix(riding.Partner, engine.SpellPartnerSource(effectID, position)+":") {
		return nil
	}
	return d.Dismount()
}
