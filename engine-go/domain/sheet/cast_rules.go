package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/engine"
)

// ShapeSilence é a recusa e o aviso da forma que não conjura (p62), uma frase para a tela e o servidor.
const ShapeSilence = "Na Forma Selvagem você não lança magias (p62); a Magia Natural libera."

// CastPicks é o que quem conjura escolhe no diálogo: os aprimoramentos da magia, os poderes que são aprimoramento
// (p131), os parceiros que ela traz (`PartnerPick`), com o elemento do elemental, e o catalisador que ela gasta.
type CastPicks struct {
	Augments      []AugmentPick
	PowerAugments []PowerAugmentPick
	Variety       string
	Partners      []PartnerPick
	// CatalystItem é o id da linha do catalisador na mochila, e zero sem ele.
	CatalystItem int64
}

// CastAsked é a conjuração pedida e já conferida contra o livro: a magia como a ficha a lança, os aprimoramentos
// escolhidos e o PM que ela custa. Sai do `CastAskedOf`; o `app/` rola o dado da magia, e a decisão a grava pelo
// `Decision.SpendTheCast`.
type CastAsked struct {
	SpellID  string
	OnSheet  SpellOnTheSheet
	Augments []AugmentPick
	Pm       int
	// Catalyst é o catalisador que esta conjuração gasta, nil sem ele.
	Catalyst *Catalyst
	partners partnersCalled
}

// CastAskedOf confere a conjuração de `catalogSpellID` contra o livro, sem escrever nada: a magia no grimório, a
// recusa do conjurador, o preço dos aprimoramentos, a forma que não conjura, o limite de PM por magia e o mana
// disponível. A recusa volta como uma FRASE para um humano ler numa tela.
//
//	asked, err := sheet.CastAskedOf(dto, "bola-de-fogo", sheet.CastPicks{})
func CastAskedOf(dto CharacterDTO, catalogSpellID string, picks CastPicks) (CastAsked, error) {
	onSheet := CasterOf(dto).Spell(catalogSpellID)
	if !onSheet.Known {
		return CastAsked{}, fmt.Errorf("a magia %q não existe no livro", catalogSpellID)
	}
	spell := onSheet.Spell
	if findSpell(dto.Spells, catalogSpellID) == nil {
		return CastAsked{}, fmt.Errorf("%q não está no grimório desta ficha", catalogSpellID)
	}
	// A RECUSA QUE A FICHA RESPONDE SOZINHA é do conjurador, a mesma que tranca o
	// Conjurar nas abas: a magia acima do círculo — a gravada antes da regra fica no
	// grimório, e quem joga a esquece e aprende outra —, a do mago não memorizada e a
	// segunda sustentada, que depende do aprimoramento escolhido (p227).
	if refusal := onSheet.CastRefusal(picks.Augments); refusal != "" {
		return CastAsked{}, errors.New(refusal)
	}
	// O APRIMORAMENTO é do conjurador, o da magia e o poder que é aprimoramento (p131): o preço e a recusa do
	// livro (p170-171), a mesma resposta que tranca o cadeado da folha.
	augmentPm, augErr := onSheet.AugmentPrice(picks.Augments, picks.PowerAugments)
	if augErr != "" {
		return CastAsked{}, fmt.Errorf("%s", augErr)
	}
	ec, err := EngineCharacterFrom(dto)
	if err != nil {
		return CastAsked{}, err
	}
	partners, err := partnersCalledBy(dto.Ruleset, ec, onSheet, picks)
	if err != nil {
		return CastAsked{}, err
	}
	if !engine.CastsInTheShape(ec) {
		return CastAsked{}, fmt.Errorf("%s", ShapeSilence)
	}
	catalyst, err := catalystChosen(dto, spell, picks.CatalystItem)
	if err != nil {
		return CastAsked{}, err
	}
	basePm := SpellBasePmCost[spell.Circle]
	// O TRUQUE zera a conjuração INTEIRA e não só a parte dele: "reduz seu custo
	// em PM para zero" (p171). Tratado como um aprimoramento de +0 PM, o custo
	// base ficava de pé e a versão mais simples da magia saía pelo preço da
	// normal.
	//
	// O `augmentPm` também vai a zero, e não por precaução: o truque é
	// `Exclusive`, então o `AugmentPrice` já recusou qualquer companhia e não
	// há segunda parcela — zerar aqui diz isso em voz alta em vez de depender de
	// uma invariante que mora noutra função.
	if onSheet.ChoosesTheCantrip(picks.Augments) {
		basePm, augmentPm = 0, 0
	}
	// OS CONDICIONAIS LIGADOS entram nas três contas. Aqui iam três conjuntos
	// VAZIOS, e o custo, o mínimo e o teto saíam de um personagem que não é o
	// que está conjurando.
	active := ToStringSet(dto.Conditionals)
	// QUEM LANÇA a magia é a pergunta das duas contas, e não a lista do verbete: o bardo de evocação lança a
	// Bola de Fogo, que lista só o Arcanista (p44).
	at := onSheet.At()
	totalPm := dto.Ruleset.SpellPmCostFor(ec, basePm, augmentPm, active, at)
	if catalyst != nil && catalyst.Effect.PMCost != 0 {
		withoutTheCut := totalPm
		at.CatalystCut = catalyst.Effect.PMCost
		totalPm = dto.Ruleset.SpellPmCostFor(ec, basePm, augmentPm, active, at)
		// O CORTE QUE NÃO CORTA gastaria o item à toa: a magia já sai pelo piso de 1 PM (p226), ou de graça no truque.
		if totalPm == withoutTheCut {
			return CastAsked{}, fmt.Errorf("%s não baixa o custo de %s: ela já sai por %d PM", catalyst.Name, spell.Name, totalPm)
		}
	}
	minPm := dto.Ruleset.SpellPmCostFor(ec, basePm, 0, active, at)
	limit := dto.Ruleset.SpellPmLimitFor(ec, active, onSheet.Casting, at)
	if spell.Circle > 0 && totalPm > limit && totalPm > minPm {
		return CastAsked{}, fmt.Errorf("o custo de %d PM passa do limite de %d por magia", totalPm, limit)
	}
	// O MANA DISPONÍVEL inclui a poça temporária, e as duas metades da p106
	// andam juntas: se o gasto drena a poça primeiro, a poça CONTA para decidir
	// se o gasto cabe. Com `dto.MpCurrent` aqui, o bardo de poço vazio e poça
	// cheia seria recusado — a poça existiria só para ser ignorada.
	if available := dto.ManaAvailable(); int64(totalPm) > available {
		return CastAsked{}, fmt.Errorf("faltam PM: a magia custa %d e restam %d", totalPm, available)
	}
	return CastAsked{
		SpellID: catalogSpellID, OnSheet: onSheet, Augments: picks.Augments, Pm: totalPm, Catalyst: catalyst, partners: partners,
	}, nil
}

// SpendTheCast grava a conjuração conferida pelo `CastAskedOf`: o PM, o catalisador e o ritual gastos e a linha em
// vigor da magia que se sustenta, rola de novo, tem ações ou traz parceiro, tudo na mesma decisão.
//
//	err := d.SpendTheCast(&dto, asked)
func (d *Decision) SpendTheCast(dto *CharacterDTO, asked CastAsked) error {
	ritual := ToStringSet(dto.Conditionals)[RitualSwitch]
	if asked.Pm > 0 {
		if _, _, err := d.SpendMana(dto, asked.Pm); err != nil {
			return err
		}
	}
	if asked.Catalyst != nil {
		item, err := d.itemOfThisSheet(asked.Catalyst.ItemID)
		if err != nil {
			return err
		}
		if err := d.spendOne(item); err != nil {
			return fmt.Errorf("gastar %s da ficha %d: %w", asked.Catalyst.Name, dto.ID, err)
		}
	}
	// O RITUAL e A SUSTENTADA valem para esta conjuração: é aqui e não no gesto porque ela pode ser recusada
	// (`CastAskedOf`), e a recusa não gasta o interruptor nem abre a manutenção. E saem na mesma decisão que o PM: se
	// a segunda escrita falhasse com o PM já cobrado, a tela diria erro, e tentar de novo cobraria outra vez.
	if ritual {
		if err := d.TurnConditionalOff(RitualSwitch); err != nil {
			return fmt.Errorf("desligar o ritual da ficha %d: %w", dto.ID, err)
		}
	}
	write, stays := asked.effectLeft()
	if !stays {
		return nil
	}
	effectID, err := d.ApplySpellEffect(asked.SpellID, write)
	if err != nil {
		return fmt.Errorf("gravar %q (%s) na ficha %d: %w", asked.SpellID, write.Scope, dto.ID, err)
	}
	return d.lendTheCalled(effectID, asked.partners.Allies)
}

// effectLeft é a linha em vigor que a conjuração deixa na ficha de quem conjurou, e se ela deixa uma. É UMA escrita, com
// tudo o que a magia traz: a sustentada pode trazer parceiro (o Conjurar Elemental, p185).
//
// O DADO DA VEZ e AS AÇÕES DA MAGIA rolam depois com os aprimoramentos e o catalisador desta conjuração (ver GLOSSARY, **dado da vez** e
// **ação da magia**): elas abrem a linha mesmo sem manutenção (a Poeira da Podridão dura a cena), e os dardos da Lança
// Ígnea vão com as cargas contadas.
func (asked CastAsked) effectLeft() (SpellEffectWrite, bool) {
	turns, acts := asked.OnSheet.Spell.TurnRoll != nil, asked.OnSheet.Actions(asked.Augments) != nil
	write := SpellEffectWrite{
		Cast: true, Augments: asked.Augments, Charges: asked.OnSheet.Charges(asked.Augments), Partners: asked.partners.Partners,
	}
	// O CORTE DE PM acabou na conjuração: só o que mexe no dado ou na CD segue com a magia.
	if asked.Catalyst != nil && asked.Catalyst.Effect.PMCost == 0 {
		write.Catalyst = asked.Catalyst.CatalogID
	}
	switch {
	case asked.OnSheet.Sustains(asked.Augments):
		write.Scope = engine.Duration{Kind: engine.DurationSustained}.Stored()
	case len(write.Partners) > 0:
		write.Scope = asked.partners.Scope
	case turns || acts:
		write.Scope = engine.Duration{Kind: engine.DurationScene}.Stored()
	default:
		return SpellEffectWrite{}, false
	}
	return write, true
}

func findSpell(spells []SpellDTO, catalogSpellID string) *SpellDTO {
	for i := range spells {
		if spells[i].CatalogSpellID == catalogSpellID {
			return &spells[i]
		}
	}
	return nil
}
