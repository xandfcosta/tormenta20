package sheetui

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// OS DIÁLOGOS DA MOCHILA como dado.
//
// Cada item da ficha tem UMA ficha de item, e ela é o alvo de todo toque — o
// ladrilho da grade e o cartão da tira abrem a mesma caixa: as ações de um item
// são as mesmas onde quer que ele esteja, e dois caminhos diferentes para "usar
// a poção" seriam dois lugares para esquecer de consertar.

// itemSheet é a ficha de UM item, pronta para desenhar.
type itemSheet struct {
	ID       int64
	Name     string
	Quantity int64
	Slots    string
	// Total é quantidade × espaços, que é o que a carga conta.
	Total         string
	NoProficiency bool
	// Equip são os lugares ALCANÇÁVEIS, sem o atual: um item guardado não
	// oferece "Guardar", e um empunhado não oferece a mesma mão de novo.
	Equip []equipChoice
	// Consumable existe só para o que se usa, e diz se a mesa precisa rolar.
	Consumable *consumeChoice
	// Doses é o que o diálogo diz da Injeção alquímica, nulo no item que não a toca.
	Doses *itemSheetDoses
	// Poison é o que o diálogo diz do veneno (p161-162), nulo no item que não é veneno.
	Poison *itemSheetPoison
	Book   *bookInfo
	// InHand é o dano da arma NA MÃO desta ficha, com a conta da carta do Combate ("1d8+7 ·
	// 20/x2"), logo abaixo do que o livro diz. Vazio na arma guardada, que não tem carta.
	InHand string
	// Overlays são as melhorias e o material JÁ aplicados, com o que fazem.
	Overlays []overlayRow
	// Enchants são os encantos que o item CARREGA, para ler. Quem encanta é o
	// mestre, porque encanto não se compra — se acha ou se fabrica (p333) —, e
	// o diálogo dele é o `EnchantChoices`, que só a folha do mestre recebe.
	Enchants []overlayRow
	// Enchantable diz que a folha leva o mestre ao diálogo de encantos;
	// EnchantChoices são os encantos da família do item, e EnchantAgainst o
	// tipo já escolhido da Anticriatura (ver `bag_enchants.go`).
	Enchantable    bool
	EnchantChoices []enchantChoice
	EnchantAgainst string
	// EnchantBuiltIn são os encantos que o verbete do item específico já traz, e EnchantBase o peso deles, que o
	// teto conta (p337). EnchantUncapped é o artefato, que não tem teto (p346).
	EnchantBuiltIn  []string
	EnchantBase     int
	EnchantUncapped bool
	// School é a escolha de escola que o item pede a quem o tem — o tomo hermético (p160) —, nula no item
	// que não a pede. Ver `bag_item_choice.go`.
	School *itemSchool
	// God é o deus que o símbolo sagrado pede (p157), nil no item que não pede.
	God *itemGod
	// Partners são os parceiros que o animal comprado é, um por animal da linha (p162), e PartnerKind a escolha
	// do tipo dele, nil quando ele serve a um só. Ver `bag_item_partner.go`.
	Partners    []partnerLine
	PartnerKind *itemPartnerKind
	// Spell é a magia que o Harmonizado pede (p165), nil no item sem ele.
	Spell *improvementSpell
	// Ability é a habilidade que a arma Harmonizada pede (p165), nil no item sem ela.
	Ability *improvementAbility
	// MadeByOwner é a marca "feita por mim" (p69): nil quando a folha não a oferece, e o estado dela quando
	// oferece. Ver `madeByOwnerOnTheItemSheet`.
	MadeByOwner *bool
	// Weapon diz se a folha oferece a marca de arma de categoria maior, e Oversized
	// se ela está ligada.
	Weapon    bool
	Oversized bool
	// Overlayable diz se o item ACEITA melhoria: não se forja uma poção em
	// aço-rubi, e um diálogo com duas listas vazias é pior que botão nenhum.
	Overlayable bool
	// BuiltInSlots são as vagas de melhoria que o verbete já ocupa: o item específico vem com sobreposição.
	BuiltInSlots int
	Improvements []overlayChoice
	Materials    []overlayChoice
	// Command é o id como texto, para montar o `@post` sem conversão na tela.
	Command string
}

type equipChoice struct {
	Slot  string
	Label string
}

// consumeChoice é o "Usar" de um consumível.
type consumeChoice struct {
	// Scope é imediato, 1 cena ou 1 dia, na palavra da mesa.
	Scope string
	// HpDice e MpDice são as rolagens que a MESA faz. A ficha não rola por
	// ninguém: o dado é da pessoa, e o servidor aceita o número que ela mandar.
	HpDice string
	MpDice string
	// HpBonus é o que se soma ao dado, dito junto dele: o bônus fixo do item e o que a ficha dá à
	// cura (" · +2 do item, +3 Origem: Curandeiro").
	HpBonus string
}

type overlayRow struct {
	Name   string
	Effect string
}

// overlayChoice é uma melhoria ou material que CABE neste item.
type overlayChoice struct {
	ID     string
	Name   string
	Effect string
	// Tibar é o preço do material neste item, e zero para o resto (`overlayTibar`).
	Tibar  int
	Active bool
	// FromTable é a melhoria que o mestre criou: ela não tem preço, e quem cobra, se cobrar, é ele.
	FromTable bool
}

// materialOption é o material no seletor, com o preço quando ele se vende para o item.
func materialOption(material overlayChoice) string {
	if material.Tibar == 0 {
		return material.Name
	}
	return material.Name + " · T$ " + strconv.Itoa(material.Tibar)
}

// catalogItemRow é uma linha do catálogo no diálogo de adicionar.
type catalogItemRow struct {
	ID       string
	Name     string
	Category string
	Slots    string
	Price    string
	Page     int
}

func itemSheetsOf(
	dto sheet.CharacterDTO, proficiencies engine.Proficiency, computed engine.ComputedSheet, armable bool,
	spellSearch string, cards []engine.WeaponCard,
) []itemSheet {
	sheets := make([]itemSheet, 0, len(dto.Items))
	// Sem a resposta, a folha só deixa de oferecer o Vestir da regra; o gesto, este sim, recusa com o erro.
	worn, _ := sheet.ItemsWornAsWielded(dto)
	partners, limit := partnersOf(dto)
	partnerLines := partnerLinesByHome(partners, limit, dto.Companions)
	for _, item := range dto.Items {
		entry := itemSheetOf(item, proficiencies)
		entry.Equip = append(entry.Equip, legChoice(armable, item)...)
		offerTableImprovements(&entry, dto, item)
		offerVesting(&entry, worn, item)
		entry.Doses = dosesOnTheItemSheet(dto, item, computed)
		entry.Poison = poisonOnTheItemSheet(dto, item, computed)
		offerCureBonus(&entry, item, computed)
		entry.School = schoolOnTheItemSheet(item)
		entry.God = godOnTheItemSheet(item, dto)
		entry.Partners = partnerLines[itemPartnerHome(item.ID)]
		entry.PartnerKind = partnerKindOnTheItemSheet(partners, item.ID)
		if entry.Spell = spellOnTheItemSheet(item, spellSearch); entry.Spell != nil && entry.Spell.Chosen != "" {
			chosenCutRow(entry.Overlays, entry.Spell.Improvement, "−1 PM no custo de "+book.SpellName(entry.Spell.Chosen))
		}
		entry.MadeByOwner = madeByOwnerOnTheItemSheet(dto, item)
		entry.InHand = inHandOf(cards, item.ID)
		if entry.Ability = abilityOnTheItemSheet(item); entry.Ability != nil && entry.Ability.ChosenName != "" {
			chosenCutRow(entry.Overlays, entry.Ability.Improvement, "−1 PM no custo de "+entry.Ability.ChosenName+" com esta arma")
		}
		sheets = append(sheets, entry)
	}
	return sheets
}

func itemSheetOf(item sheet.ItemDTO, proficiencies engine.Proficiency) itemSheet {
	catalog := catalogItem(item)
	character := itemSheet{
		ID: item.ID, Name: item.Name, Quantity: item.Quantity,
		Slots:         sheet.WithComma(item.Slots),
		Total:         sheet.WithComma(float64(item.Quantity) * item.Slots),
		NoProficiency: !proficienteEh(item, proficiencies),
		Equip:         reachablePlaces(item, catalog),
		Overlays:      appliedImprovements(item),
		Enchants:      appliedEnchants(item),
		Command:       strconv.FormatInt(item.ID, 10),
		Oversized:     item.Oversized,
	}
	if catalog == nil {
		return character
	}
	character.Weapon = catalog.Weapon != nil
	character.Book = thatSaysBook(*catalog)
	character.Consumable = consumableUse(*catalog)
	character.Overlayable = catalog.TakesImprovements()
	if character.Overlayable {
		applied := savedImprovements(item.Improvements)
		builtIn, builtInMaterial := book.BuiltInOverlays(catalog)
		character.Improvements = slices.DeleteFunc(thatFitOverlays("improvement", *catalog, applied), func(choice overlayChoice) bool {
			return slices.Contains(builtIn, choice.ID) && !choice.Active
		})
		character.Materials = thatFitOverlays("material", *catalog, appliedMaterial(item))
		if builtInMaterial != "" {
			character.Materials = slices.DeleteFunc(character.Materials, func(choice overlayChoice) bool { return !choice.Active })
		}
		character.BuiltInSlots = len(builtIn)
		if builtInMaterial != "" {
			character.BuiltInSlots++
		}
	}
	return character
}

// appliedMaterial é o material como lista, para a comparação ser uma só.
func appliedMaterial(item sheet.ItemDTO) []string {
	if item.Material == nil || *item.Material == "" {
		return nil
	}
	return []string{*item.Material}
}

// reachablePlaces são os estados de equipar que fazem sentido, MENOS o
// atual — oferecer "Guardar" a um item já guardado é um botão que não faz nada.
//
// Item custom não tem eixo no catálogo, então ele aceita os três: não há o que
// saber sobre uma coisa que a pessoa inventou, e recusar por precaução tiraria
// dela a única forma de equipar o que ela criou.
func reachablePlaces(item sheet.ItemDTO, catalog *book.Item) []equipChoice {
	current := equippedSlotOf(item)
	outside := []equipChoice{}
	for _, choice := range itemPlaces(catalog) {
		if choice.Slot != current {
			outside = append(outside, choice)
		}
	}
	return outside
}

// itemPlaces lê o EIXO do livro — `vested`, `wielded` ou `either` — e
// devolve o que cabe, incluindo o guardar.
//
// As duas mãos só aparecem quando são OBRIGATÓRIAS (`hands: 2`) ou quando
// mudam alguma coisa: uma arma adaptável dá mais dano empunhada com as duas
// (p143). Numa arma de uma mão só, ocupar as duas não ganha nada.
func itemPlaces(catalog *book.Item) []equipChoice {
	save := equipChoice{Slot: "", Label: "Guardar"}
	if catalog == nil {
		return []equipChoice{save, {Slot: "vested", Label: "Vestir"},
			{Slot: "wielded", Label: "Empunhar (1 mão)"}, {Slot: "wielded2", Label: "Empunhar (2 mãos)"}}
	}
	// O que se consome não se veste, e o animal comprado também não: ele é parceiro, e se monta pela folha (p162).
	if catalog.Category == "consumable" || catalog.Category == "meal" || catalog.Category == "animal" {
		return []equipChoice{save}
	}
	if catalog.Equip == "vested" {
		return []equipChoice{save, {Slot: "vested", Label: "Vestir"}}
	}
	hands := itemHands(*catalog)
	if catalog.Equip == "wielded" {
		return append([]equipChoice{save}, hands...)
	}
	return append([]equipChoice{save, {Slot: "vested", Label: "Vestir"}}, hands...)
}

func itemHands(catalog book.Item) []equipChoice {
	two := equipChoice{Slot: "wielded2", Label: "Empunhar (2 mãos)"}
	if catalog.Hands == 2 {
		return []equipChoice{two}
	}
	one := equipChoice{Slot: "wielded", Label: "Empunhar (1 mão)"}
	if catalog.Weapon != nil && contemTraco(catalog.Weapon.Traits, engine.AdaptableTrait) {
		return []equipChoice{one, two}
	}
	return []equipChoice{one}
}

func contemTraco(traits []string, target string) bool {
	for _, t := range traits {
		if t == target {
			return true
		}
	}
	return false
}

// inHandOf é o dano da carta da arma `itemID`, escrito como o Combate o escreve.
func inHandOf(cards []engine.WeaponCard, itemID int64) string {
	for _, card := range cards {
		if card.ItemID == itemID {
			return damageLabel(card) + " · " + critLabel(card)
		}
	}
	return ""
}

// appliedImprovements são as sobreposições em vigor, com o que elas fazem.
func appliedImprovements(item sheet.ItemDTO) []overlayRow {
	rows := []overlayRow{}
	host := catalogItem(item)
	if host == nil {
		return rows
	}
	for _, entry := range sortedImprovements(item) {
		rows = append(rows, overlayRow{Name: entry.Name, Effect: overlaySummary(entry, *host)})
	}
	return rows
}

// overlaySummary é o que a sobreposição faz NESTE item: as notas das linhas que valem no tipo dele, numa frase só e SEM
// repetir. O adamante diz RD 2 na armadura leve, e não a lista dos quatro tipos.
//
// A Equilibrada carrega quatro modificadores de manobra que dividem a mesma
// nota "+2 em manobras"; juntá-las cruas escrevia a frase quatro vezes.
func overlaySummary(entry, host book.Item) string {
	if entry.Category == "material" && host.Esoteric {
		return book.EsotericMaterialEffect(entry.ID)
	}
	// A Injeção não muda número nenhum da ficha: o que ela faz mora nas doses.
	if entry.ID == sheet.AlchemicalInjection {
		return "guarda " + strconv.Itoa(sheet.MaxDoses) + " doses, e o golpe que acerta libera uma"
	}
	if summary := notesOnHost(entry, host); summary != "" {
		return summary
	}
	// Todo material faz alguma coisa em todo tipo de item; o que não vira número é do mestre.
	if entry.Category == "material" {
		return "o que ele faz neste item fica fora da conta da ficha (p" + strconv.Itoa(entry.BookPage) + ")"
	}
	return "sem efeito mecânico"
}

// notesOnHost são as notas da sobreposição que valem no tipo do item, numa linha, sem repetir, ou vazio. O filtro é o da
// conta (`engine.OverlayModifiers`).
func notesOnHost(entry, host book.Item) string {
	modifiers := engine.OverlayModifiers(engine.OverlayHost(host.Category, host.Esoteric), "", entry.Modifiers)
	notes := []string{}
	for _, m := range modifiers {
		if m.Note != "" {
			notes = append(notes, m.Note)
		}
	}
	return strings.Join(repetidosSem(notes), ", ")
}

// catalogItemRowsOf são as entradas do catálogo que o diálogo de adicionar
// mostra, já filtradas pela busca e pela categoria.
func catalogItemRowsOf(query, category string) []catalogItemRow {
	rows := []catalogItemRow{}
	for _, entry := range book.CarriedItemsMatching(query) {
		if entry.MasterOnly() {
			continue
		}
		if category != "" && entry.Category != category {
			continue
		}
		rows = append(rows, catalogItemRow{
			ID: entry.ID, Name: entry.Name, Category: book.CategoryName(entry.Category),
			Slots: sheet.WithComma(entry.Slots), Price: sheet.WithComma(entry.Price), Page: entry.BookPage,
		})
	}
	return rows
}

// catalogCategories são as opções do seletor do diálogo de adicionar,
// lidas do próprio catálogo — uma lista escrita à mão envelheceria calada.
func catalogCategories(active string) []filterOption {
	seen := map[string]bool{}
	options := []filterOption{{Value: "", Label: "Todas as categorias", Active: active == ""}}
	ids := []string{}
	for _, entry := range book.Catalogs().Items {
		if !entry.Carried() || seen[entry.Category] {
			continue
		}
		seen[entry.Category] = true
		ids = append(ids, entry.Category)
	}
	sort.Strings(ids)
	for _, id := range ids {
		options = append(options, filterOption{Value: id, Label: book.CategoryName(id), Active: id == active})
	}
	return options
}
