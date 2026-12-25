package sheet

import (
	"cmp"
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
	// Allies é que personagem da campanha o parceiro de cada variedade ajuda, só dos que ajudam um.
	Allies map[string]int64
}

// PartnerPick é o que quem conjura escolhe para um parceiro da magia: o tipo, o segundo tipo do elemental Enorme e se
// ele ajuda um aliado. Com Raises, a chave de um parceiro da ficha, a magia o melhora em vez de trazer outro, e o Type é
// o tipo que muda. Na magia por variedade, a posição na lista é a da variedade no verbete.
type PartnerPick struct {
	Type       string
	SecondType string
	WithAlly   bool
	// AllyID é o personagem da campanha que ele ajuda, e zero quando ajuda quem conjura ou, com WithAlly, outra criatura.
	AllyID int64
	Raises string
	// OnlyObeys é o servo que não acompanha quem conjurou (p206): ele fica na linha sem ser parceiro.
	OnlyObeys bool
	// Count são quantos parceiros iguais, na magia que se escolhe pela quantidade: a posição na lista é a da linha do
	// grupo (`engine.CountedPartnersOf`).
	Count int
}

// partnersAsked é o que os aprimoramentos escolhidos pedem dos parceiros da magia, e a duração da linha.
type partnersAsked struct {
	engine.EffectPartner
	scope        string
	count        int
	typesEach    int
	everyVariety bool
	none         bool
	// halfLevelMost é o máximo desta magia na ficha: a metade do nível.
	halfLevelMost bool
}

func partnersAskedOf(onSheet SpellOnTheSheet, augments []AugmentPick) (partnersAsked, error) {
	spell := onSheet.Spell
	scope, err := engine.EffectScope(spell.Duration, spell.DurationNote, spell.Partner.Lasts)
	if err != nil {
		return partnersAsked{}, fmt.Errorf("a magia %q: %w", spell.ID, err)
	}
	asked := partnersAsked{EffectPartner: engine.EffectPartner{Tier: spell.Partner.Tier}, scope: scope, count: 1, typesEach: 1}
	if spell.Partner.PickedBy() == book.PickedByAugment {
		asked.Variety = spell.Partner.Varieties[0].ID
	}
	changedVariety := false
	for _, pick := range augments {
		change := spell.Augments[pick.AugmentIndex].Partner
		if change == nil || pick.Stacks <= 0 {
			continue
		}
		if change.Variety != "" {
			if changedVariety {
				return partnersAsked{}, fmt.Errorf("%s cria um morto-vivo por vez: escolha um aprimoramento só (p%d)", spell.Name, spell.BookPage)
			}
			asked.Variety, changedVariety = change.Variety, true
		}
		asked.none = asked.none || change.None
		asked.everyVariety = asked.everyVariety || change.EveryVariety
		asked.Tier = cmp.Or(change.Tier, asked.Tier)
		asked.count = cmp.Or(change.Count, asked.count)
		asked.typesEach = cmp.Or(change.TypesEach, asked.typesEach)
		asked.halfLevelMost = asked.halfLevelMost || change.HalfLevelMost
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
	called := partnersCalled{Scope: asked.scope, Allies: map[string]int64{}}
	for i, variety := range spell.Partner.Varieties {
		if asked.everyVariety && i < len(picks.Partners) && picks.Partners[i].AllyID != 0 {
			called.Allies[variety.ID] = picks.Partners[i].AllyID
		}
	}
	switch spell.Partner.PickedBy() {
	case book.PickedByCount:
		called.Partners, err = countedPicked(ec, spell, asked, picks)
	case book.PickedByVariety, book.PickedByAugment:
		called.Partners, err = varietiesPicked(world, spell, asked, picks)
	case book.PickedByType:
		if len(picks.Partners) > 0 && picks.Partners[0].Raises != "" {
			called.Partners, err = partnerRaisePicked(world, ec, spell, asked, picks.Partners[0])
		} else {
			called.Partners, err = partnersPicked(world, spell, asked, picks)
		}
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

// varietiesPicked são os parceiros da magia que os dá por variedade: o da variedade pedida, ou um de cada, cada um com um
// ou dois tipos dela. Só com um de cada quem conjura diz quem cada um ajuda.
func varietiesPicked(
	world *engine.Ruleset, spell book.Spell, asked partnersAsked, picks CastPicks,
) ([]engine.EffectPartner, error) {
	chosen := cmp.Or(asked.Variety, picks.Variety)
	var out []engine.EffectPartner
	for i, variety := range spell.Partner.Varieties {
		if !asked.everyVariety && variety.ID != chosen {
			continue
		}
		var pick PartnerPick
		if i < len(picks.Partners) {
			pick = picks.Partners[i]
		}
		partner := asked.EffectPartner
		partner.Variety, partner.Tier = variety.ID, cmp.Or(variety.Tier, asked.Tier)
		if pick.OnlyObeys && spell.Partner.MayOnlyObey {
			out = append(out, partner)
			continue
		}
		what := "o tipo d" + variety.Named
		if asked.typesEach > 1 {
			what = fmt.Sprintf("os %d tipos d%s", asked.typesEach, variety.Named)
		}
		types, err := partnerTypesPicked(world, spell, what, variety.Types, []string{pick.Type, pick.SecondType}, asked.typesEach)
		if err != nil {
			return nil, err
		}
		partner.Type, partner.WithAlly = types[0], asked.everyVariety && pick.WithAlly
		if len(types) > 1 {
			partner.SecondType = types[1]
		}
		out = append(out, partner)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("escolha o %s antes de conjurar %s (p%d)", spell.Partner.VarietyLabel, spell.Name, spell.BookPage)
	}
	return out, nil
}

// countedPicked são os parceiros da magia que se escolhe pela quantidade (o Animar Objetos, p179): o grupo, e quantos de
// cada linha dele, até o máximo do grupo e, no permanente, até a metade do nível com os que já estão na ficha.
func countedPicked(
	ec engine.Character, spell book.Spell, asked partnersAsked, picks CastPicks,
) ([]engine.EffectPartner, error) {
	at := slices.IndexFunc(spell.Partner.Groups, func(g book.PartnerGroup) bool { return g.ID == picks.Variety })
	if at < 0 {
		return nil, fmt.Errorf("escolha o %s antes de conjurar %s (p%d)", spell.Partner.VarietyLabel, spell.Name, spell.BookPage)
	}
	group := spell.Partner.Groups[at]
	lines := engine.CountedPartnersOf(*spell.Partner, group)
	total := 0
	for i, pick := range picks.Partners {
		if pick.Count < 0 {
			return nil, fmt.Errorf("%s: a quantidade %d não existe; diga zero ou mais", spell.Name, pick.Count)
		}
		if pick.Count > 0 && i >= len(lines) {
			return nil, fmt.Errorf("%s: a escolha %q não tem o %dº tipo", spell.Name, group.Name, i+1)
		}
		total += pick.Count
	}
	if total == 0 {
		return nil, fmt.Errorf("diga quantos de cada tipo antes de conjurar %s (p%d)", spell.Name, spell.BookPage)
	}
	if total > group.Most {
		return nil, fmt.Errorf("%s traz até %d nesta escolha (%s), e foram pedidos %d (p%d)", spell.Name, group.Most, group.Name, total, spell.BookPage)
	}
	if have, most := HalfLevelPartners(ec, spell.ID); asked.halfLevelMost && have+total > most {
		return nil, fmt.Errorf("permanentes, %s vai até a metade do seu nível, %d: você já tem %d, e pediu mais %d (p%d)",
			spell.Name, most, have, total, spell.BookPage)
	}
	var out []engine.EffectPartner
	for i, line := range lines {
		if i >= len(picks.Partners) {
			break
		}
		for range picks.Partners[i].Count {
			partner := asked.EffectPartner
			partner.Variety, partner.Tier, partner.Type = line.Variety.ID, line.Variety.Tier, line.Type
			out = append(out, partner)
		}
	}
	return out, nil
}

// HalfLevelPartners são quantos parceiros daquela magia estão na ficha, em todas as linhas dela, e o máximo deles quando
// ela o põe na metade do nível.
//
//	have, most := sheet.HalfLevelPartners(ec, "animar-objetos") // 4, 7 no 15º nível
func HalfLevelPartners(ec engine.Character, spellID string) (have, most int) {
	for _, effect := range ec.ActiveEffects {
		if effect.CatalogID == spellID {
			have += len(effect.Partners)
		}
	}
	return have, ec.Level / 2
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
