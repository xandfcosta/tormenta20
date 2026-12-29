package sheetui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/a-h/templ"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// OS PARCEIROS NA FOLHA DA MAGIA (Aliado Animal, p178; Conjurar Elemental, p185; Despertar Consciência, p190; Montaria
// Arcana, p199; Servo Morto-Vivo, p206): quem conjura escolhe, e o Conjurar espera a escolha. Quem recusa é o servidor (`sheet.CastAskedOf`).

// spellPartnerChoice é a escolha dos parceiros da magia: a variedade, na que a pergunta, e um campo por parceiro.
type spellPartnerChoice struct {
	Varieties    []filterOption
	VarietyLabel string
	// VarietyShown é a expressão de quando a variedade se escolhe: com uma de cada, não há o que escolher.
	VarietyShown string
	Slots        []spellPartnerSlot
	// Counted é a escolha por quantidade: cada campo é um número, e TooMany a expressão de quando a soma passa do máximo.
	Counted bool
	TooMany string
	// Conflict é a expressão de quando os aprimoramentos ligados pedem dois mortos-vivos, vazia nas outras magias.
	Conflict string
	// Missing é o que a folha diz enquanto falta escolher.
	Missing string
}

// spellPartnerSlot é um parceiro da folha: os sinais dele, os tipos em grupos e, em expressões do Datastar, quando ele,
// o segundo tipo e o "quem ajuda" aparecem. As duas últimas são vazias na magia que não os tem.
type spellPartnerSlot struct {
	Label       string
	SecondLabel string
	AllyLabel   string
	Allies      []partnerTypeGroup
	Suffix      string
	// ID é o fim do id do campo na escolha por quantidade, em que campos de grupos diferentes dividem o sinal.
	ID          string
	Groups      []partnerTypeGroup
	Shown       string
	SecondShown string
	AllyShown   string
}

// partnerTypeGroup são opções de tipo sob um título, vazio na lista sem grupos.
type partnerTypeGroup struct {
	Title   string
	Options []filterOption
}

// allyOptionsOf é quem o elemental ajuda, quando não é quem conjura (p185): um personagem da campanha, que recebe o bônus na
// ficha, ou uma criatura sem ficha na mesa.
func allyOptionsOf(companions []sheet.Companion) []partnerTypeGroup {
	var options []filterOption
	for _, ally := range companions {
		options = append(options, filterOption{Value: strconv.FormatInt(ally.ID, 10), Label: ally.Name})
	}
	return []partnerTypeGroup{{Options: append(options, filterOption{Value: helpsAnAlly, Label: "Outra criatura"})}}
}

// spellPartnerSlots são quantos parceiros uma conjuração traz no máximo: um elemental de cada elemento (p185).
const spellPartnerSlots = 4

// slotSuffix é o fim do nome dos sinais de cada campo: "" no primeiro, "_2" no segundo.
func slotSuffix(slot int) string {
	if slot == 0 {
		return ""
	}
	return "_" + strconv.Itoa(slot+1)
}

// partnerSlotSignals é o que a folha mandou de um campo: o tipo, o segundo tipo do elemental Enorme e quem ele ajuda
// (o id do personagem, "aliado" para outra criatura, ou vazio para quem conjura), ou quantos
// parceiros iguais, na magia que se escolhe pela quantidade.
type partnerSlotSignals struct {
	Type   string
	Second string
	Ally   string
	Count  tableDie
}

// countSignal é o sinal de quantos parceiros iguais.
const countSignal = "spell_count"

// partnerSlotFields são os sinais de cada campo, e o lugar de cada um: a leitura, a declaração e a limpeza saem daqui.
var partnerSlotFields = []struct {
	signal string
	of     func(*partnerSlotSignals) any
}{
	{"spell_partner", func(s *partnerSlotSignals) any { return &s.Type }},
	{"spell_second", func(s *partnerSlotSignals) any { return &s.Second }},
	{"spell_ally", func(s *partnerSlotSignals) any { return &s.Ally }},
	{countSignal, func(s *partnerSlotSignals) any { return &s.Count }},
}

// spellPartnerSignals são os nomes dos sinais da escolha: a declaração no `<body>` e a limpeza de quem abre uma folha
// saem dela, e um campo novo não vaza de uma magia para a outra.
var spellPartnerSignals = func() []string {
	names := []string{"spell_variety"}
	for slot := range spellPartnerSlots {
		for _, field := range partnerSlotFields {
			names = append(names, field.signal+slotSuffix(slot))
		}
	}
	return names
}()

// spellPartnersDeclared é a declaração dos sinais no `<body>`, todos vazios.
func spellPartnersDeclared() string {
	return strings.Join(spellPartnerSignals, ": '', ") + ": ''"
}

// spellPartnersReset limpa a escolha, para a de uma magia não reaparecer na próxima.
func spellPartnersReset() string {
	return "$" + strings.Join(spellPartnerSignals, " = ''; $") + " = ''; "
}

// spellPartners são as escolhas da folha, na ordem dos campos.
func (s Signals) spellPartners() []sheet.PartnerPick {
	picks := make([]sheet.PartnerPick, 0, len(s.SpellPartnerSlots))
	for _, slot := range s.SpellPartnerSlots {
		picks = append(picks, partnerPickOf(slot))
	}
	return picks
}

// raiseMark separa, no valor da opção, a chave do parceiro a melhorar do tipo que muda. Só o seletor junta os dois,
// porque um `<select>` tem um valor só: a regra recebe cada um no seu campo.
const raiseMark = "|"

func raiseOptionValue(raise engine.PartnerRaise) string { return raise.Key + raiseMark + raise.Type.ID }

// onlyObeysOption é o valor da opção do servo que não acompanha quem conjurou (p206).
const onlyObeysOption = "so-obedece"

// partnerPickOf lê a escolha de um campo da folha.
//
//	partnerPickOf(partnerSlotSignals{Type: "class.druida.companheiro-animal:guardiao|guardiao"}) // {Type: "guardiao", Raises: "class.druida…"}
func partnerPickOf(slot partnerSlotSignals) sheet.PartnerPick {
	pick := sheet.PartnerPick{Type: slot.Type, SecondType: slot.Second, WithAlly: slot.Ally == helpsAnAlly, Count: int(slot.Count)}
	if slot.Ally != "" && !pick.WithAlly {
		// O valor que não é um id vira −1, que nenhum personagem tem, e a regra o recusa em vez de o elemental ficar com quem
		// conjurou.
		ally, err := strconv.ParseInt(slot.Ally, 10, 64)
		if err != nil {
			ally = -1
		}
		pick.AllyID = ally
	}
	if key, kind, raises := strings.Cut(slot.Type, raiseMark); raises {
		pick.Raises, pick.Type = key, kind
	}
	if slot.Type == onlyObeysOption {
		pick.Type, pick.OnlyObeys = "", true
	}
	return pick
}

// spellPartnerChoiceOf é a escolha da magia, ou nil na que não traz parceiro.
func spellPartnerChoiceOf(spell book.Spell, dto sheet.CharacterDTO) *spellPartnerChoice {
	if spell.Partner == nil || dto.Ruleset == nil {
		return nil
	}
	// O que cada aprimoramento liga, como expressão; vazio na magia que não tem o aprimoramento.
	var messenger, second, twoTypes, everyVariety string
	varietyOn := map[string]string{}
	for i, augment := range spell.Augments {
		on := augmentSignal(i) + " > 0"
		switch change := augment.Partner; {
		case change == nil:
		case change.None:
			messenger = on
		case change.Count > 1:
			second = on
		case change.TypesEach > 1:
			twoTypes = on
		case change.EveryVariety:
			everyVariety = on
		case change.Variety != "":
			varietyOn[change.Variety] = on
		}
	}
	switch spell.Partner.PickedBy() {
	case book.PickedByCount:
		return countedPartnerChoice(spell, dto)
	case book.PickedByVariety:
		return pickedVarietyChoice(spell, dto, twoTypes, everyVariety)
	case book.PickedByAugment:
		return augmentVarietyChoice(spell, dto.Ruleset, varietyOn)
	}
	shown := "true"
	if messenger != "" {
		shown = "!(" + messenger + ")"
	}
	groups := []partnerTypeGroup{{Options: partnerTypeOptionsOf(dto.Ruleset, spell.Partner.Types)}}
	if raises := partnerRaiseOptions(spell, dto); len(raises) > 0 {
		groups[0].Title = "Parceiro novo, " + spell.Partner.Tier
		groups = append(groups, partnerTypeGroup{Title: "Melhorar um parceiro seu", Options: raises})
	}
	choice := &spellPartnerChoice{
		Slots:   []spellPartnerSlot{{Label: "Tipo do parceiro", Groups: groups, Shown: shown}},
		Missing: "Falta escolher o tipo do parceiro.",
	}
	if second != "" {
		choice.Slots = append(choice.Slots, spellPartnerSlot{
			Label: "Tipo do segundo parceiro", Suffix: slotSuffix(1), Groups: groups, Shown: shown + " && " + second,
		})
	}
	return choice
}

// countedPartnerChoice é a escolha da magia que se escolhe pela quantidade (o Animar Objetos, p179): o grupo, e um número por
// linha dele. Os grupos usam os mesmos sinais, e trocar de grupo os limpa (`countsReset`).
func countedPartnerChoice(spell book.Spell, dto sheet.CharacterDTO) *spellPartnerChoice {
	choice := &spellPartnerChoice{
		Counted: true, VarietyLabel: spell.Partner.VarietyLabel, VarietyShown: "true",
		Missing: "Escolha o " + spell.Partner.VarietyLabel + " e quantos de cada tipo, até o máximo dele.",
	}
	total := countsTotal()
	var most []string
	for _, group := range spell.Partner.Groups {
		shown := "$spell_variety == '" + group.ID + "'"
		choice.Varieties = append(choice.Varieties, filterOption{Value: group.ID, Label: group.Name})
		most = append(most, "("+shown+" && "+total+" > "+strconv.Itoa(group.Most)+")")
		for i, line := range engine.CountedPartnersOf(*spell.Partner, group) {
			kind, _ := dto.Ruleset.PartnerType(line.Type)
			label := line.Variety.Name + ": " + strings.ToLower(kind.Name)
			if kind.Mount != nil {
				label += " (montaria)"
			}
			choice.Slots = append(choice.Slots, spellPartnerSlot{Label: label, Suffix: slotSuffix(i), Shown: shown, ID: group.ID + slotSuffix(i)})
		}
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	for i, augment := range spell.Augments {
		if err != nil || augment.Partner == nil || !augment.Partner.HalfLevelMost {
			continue
		}
		have, half := sheet.HalfLevelPartners(ec, spell.ID)
		most = append(most, "("+augmentSignal(i)+" > 0 && "+total+" > "+strconv.Itoa(half-have)+")")
		choice.Missing += fmt.Sprintf(" Permanentes, no máximo %d, a metade do seu nível, e você já tem %d.", half, have)
	}
	choice.TooMany = strings.Join(most, " || ")
	return choice
}

// countsTotal é a soma dos campos de quantidade, como expressão: o campo vazio vale zero.
func countsTotal() string {
	var counts []string
	for slot := range spellPartnerSlots {
		counts = append(counts, "Number($"+countSignal+slotSuffix(slot)+")")
	}
	return "(" + strings.Join(counts, " + ") + ")"
}

// countsReset limpa as quantidades, para a de um grupo não valer no outro.
func countsReset() string {
	var resets []string
	for slot := range spellPartnerSlots {
		resets = append(resets, "$"+countSignal+slotSuffix(slot)+" = ''")
	}
	return strings.Join(resets, "; ")
}

// pickedVarietyChoice é a escolha da magia em que quem conjura diz a variedade (o elemento do Conjurar Elemental, p185),
// e o tipo entre os dela.
func pickedVarietyChoice(spell book.Spell, dto sheet.CharacterDTO, twoTypes, everyVariety string) *spellPartnerChoice {
	choice := &spellPartnerChoice{
		VarietyLabel: spell.Partner.VarietyLabel, VarietyShown: "!(" + everyVariety + ")",
		Missing: "Falta escolher o elemental, ou um deles tem o mesmo tipo duas vezes.",
	}
	for i, variety := range spell.Partner.Varieties {
		shown := "(" + everyVariety + " || $spell_variety == '" + variety.ID + "')"
		choice.Varieties = append(choice.Varieties, filterOption{Value: variety.ID, Label: variety.Name})
		choice.Slots = append(choice.Slots, spellPartnerSlot{
			Label: "Tipo d" + variety.Named, SecondLabel: "Segundo tipo d" + variety.Named,
			AllyLabel: capitalized(variety.Named) + " ajuda", Suffix: slotSuffix(i),
			Groups: []partnerTypeGroup{{Options: partnerTypeOptionsOf(dto.Ruleset, variety.Types)}}, Allies: allyOptionsOf(dto.Companions),
			Shown: shown, SecondShown: shown + " && " + twoTypes, AllyShown: everyVariety,
		})
	}
	return choice
}

// augmentVarietyChoice é a escolha da magia em que o aprimoramento diz a variedade (o Servo Morto-Vivo, p206): um campo
// por variedade, e aparece o do aprimoramento ligado, ou o primeiro sem nenhum. `varietyOn` é a expressão do
// aprimoramento que traz cada uma.
func augmentVarietyChoice(spell book.Spell, world *engine.Ruleset, varietyOn map[string]string) *spellPartnerChoice {
	choice := &spellPartnerChoice{Missing: "Escolha um morto-vivo só, e o tipo dele."}
	var others []string
	for i, variety := range spell.Partner.Varieties {
		options := partnerTypeOptionsOf(world, variety.Types)
		if spell.Partner.MayOnlyObey {
			options = append(options, filterOption{Value: onlyObeysOption, Label: "Só obedece, não me acompanha"})
		}
		on := varietyOn[variety.ID]
		if on != "" {
			others = append(others, "("+on+")")
		}
		choice.Slots = append(choice.Slots, spellPartnerSlot{
			Label: "Tipo d" + variety.Named, Suffix: slotSuffix(i), Groups: []partnerTypeGroup{{Options: options}}, Shown: on,
		})
	}
	choice.Slots[0].Shown = "!(" + strings.Join(others, " || ") + ")"
	choice.Conflict = "(" + strings.Join(others, " + ") + ") > 1"
	return choice
}

func partnerTypeOptionsOf(world *engine.Ruleset, types []string) []filterOption {
	var options []filterOption
	for _, id := range types {
		kind, known := world.PartnerType(id)
		if !known {
			continue
		}
		label := kind.Name
		if kind.Mount != nil {
			label = "Montaria: " + strings.ToLower(kind.Name)
		}
		options = append(options, filterOption{Value: id, Label: label})
	}
	return options
}

// partnerRaiseOptions são os parceiros da ficha que a magia pode melhorar: "Guardião vira mestre: Companheiro Animal,
// guardião veterano". O ganho vem primeiro porque o campo fechado corta o fim da opção no celular.
func partnerRaiseOptions(spell book.Spell, dto sheet.CharacterDTO) []filterOption {
	if !spell.Partner.Raises {
		return nil
	}
	ec, err := sheet.EngineCharacterFrom(dto)
	if err != nil {
		return nil
	}
	var options []filterOption
	for _, raise := range dto.Ruleset.PartnerRaises(ec, spell.ID, spell.Partner.Types) {
		label := raise.Type.Name + " vira " + raise.Tier + ": " + raise.Partner
		if raise.Gains {
			label = "Ganha " + strings.ToLower(raise.Type.Name) + " " + raise.Tier + ": " + raise.Partner
		}
		options = append(options, filterOption{Value: raiseOptionValue(raise), Label: label})
	}
	return options
}

// missing é a expressão de quando falta escolher, ou o segundo tipo repete o primeiro.
//
//	choice.missing() // "(true && $spell_partner == '')"
func (c spellPartnerChoice) missing() string {
	var parts []string
	if c.VarietyShown != "" {
		parts = append(parts, "("+c.VarietyShown+" && $spell_variety == '')")
	}
	if c.Conflict != "" {
		parts = append(parts, "("+c.Conflict+")")
	}
	if c.Counted {
		return strings.Join(append(parts, countsTotal()+" < 1", c.TooMany), " || ")
	}
	for _, slot := range c.Slots {
		kind, second := "$spell_partner"+slot.Suffix, "$spell_second"+slot.Suffix
		parts = append(parts, "("+slot.Shown+" && "+kind+" == '')")
		if slot.SecondShown != "" {
			parts = append(parts, "("+slot.SecondShown+" && ("+second+" == '' || "+second+" == "+kind+"))")
		}
	}
	return strings.Join(parts, " || ")
}

// castConfirmAttrs são os atributos do Conjurar da folha: trancado pela recusa do livro, enquanto a prévia recusa a escolha,
// ou, na magia que traz parceiro, enquanto o tipo não foi escolhido — o clique fecha a folha, e a recusa do servidor
// jogaria fora os aprimoramentos já marcados.
func castConfirmAttrs(v View, spell learnedSpellRow) templ.Attributes {
	locked := v.Spells.ShapeSilence != "" || spell.CastLock != ""
	attrs := templ.Attributes{
		"type": "button", "aria-label": "Confirmar " + spell.Name, "commandfor": spellSheetID(spell), "command": "close",
		"data-on:click": sheetPost(v, "/magias/conjura/"+spell.Command), "disabled": locked,
	}
	if !locked {
		blocked := "!(" + spell.Preview.priced() + ")"
		if spell.Partner != nil {
			blocked += " || " + spell.Partner.missing()
		}
		attrs["data-attr:disabled"] = blocked
	}
	return attrs
}
