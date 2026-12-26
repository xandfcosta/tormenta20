package sheet

import (
	"slices"
	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// O ACERVO DE PODERES: o que o personagem TEM, nas seis procedências.
//
// Ele morava em `serve/web/sheetui` como função privada, e isso tinha preço: a
// POSSE também é pergunta do CASO DE USO — usar um poder que não é seu, receber
// a concessão de um poder que não é seu —, e o `app/` não alcança o `serve/`
// (ALE-426). Aqui ele tem dois leitores e uma resposta só.
//
// O TEXTO continua sendo do catálogo e a decoração é da tela: esta lista diz o
// que o personagem tem e de onde veio; "Classe · Bárbaro" é frase, e frase mora
// na cena.

// PowerSource é de onde o poder vem.
type PowerSource string

const (
	PowerFromRace     PowerSource = "race"
	PowerFromOrigin   PowerSource = "origin"
	PowerFromClass    PowerSource = "class"
	PowerFromGeneral  PowerSource = "general"
	PowerFromTormenta PowerSource = "tormenta"
	PowerFromGod      PowerSource = "god"
	// PowerFromItem é a SEXTA, e ela entrou com os itens mágicos (ALE-433): o
	// encanto ATIVÁVEL de um item equipado é uma coisa que se faz, e o lugar
	// onde se procura o que fazer é este acervo.
	PowerFromItem PowerSource = "item"
)

// OwnedPower é um poder que o personagem tem.
type OwnedPower struct {
	ID     string
	Name   string
	Detail string
	Source PowerSource
	// Owner é quem concede, quando isso tem nome: a raça, a origem ou a classe.
	// Vazio no poder geral e no da Tormenta, que não pertencem a ninguém, e no
	// divino, cuja fonte já vem escrita no catálogo.
	Owner string
	Page  int
	// WordedEffects são os sentidos e as imunidades que ele dá — quem os junta é o `SensesAndImmunities`.
	WordedEffects []book.WordedEffect
}

// OwnedPowers junta as procedências na ordem em que a ficha as mostra.
//
// @example OwnedPowers(dto) // [{ID: "dahllan-armadura-de-allihanna", Source: "race", …}, …]
func OwnedPowers(dto CharacterDTO) []OwnedPower {
	outside := []OwnedPower{}
	outside = append(outside, raceAbilitiesOf(dto)...)
	outside = append(outside, raceHeldPowersOf(dto)...)
	outside = append(outside, borrowedAbilitiesOf(dto)...)
	outside = append(outside, chosenOriginBenefitsOf(dto)...)
	outside = append(outside, originPickedPowersOf(dto)...)
	outside = append(outside, automaticClassPowersOf(dto)...)
	outside = append(outside, chosenPowersOf(dto)...)
	outside = append(outside, godPowerOf(dto)...)
	return append(outside, itemEnchantActivationsOf(dto)...)
}

// As montagens por verbete: a raça, a classe e o poder geral chegam à ficha por mais de um caminho, e o campo novo do
// `OwnedPower` se escreve aqui uma vez. O benefício de origem, o poder do deus e o encanto têm um caminho só.

func ownedRaceAbility(ability book.RaceAbility, owner string) OwnedPower {
	return OwnedPower{
		ID: ability.ID, Name: ability.Name, Detail: ability.Description,
		Source: PowerFromRace, Owner: owner, Page: ability.BookPage, WordedEffects: ability.WordedEffects,
	}
}

func ownedClassPower(power book.ClassPower) OwnedPower {
	return OwnedPower{
		ID: power.ID, Name: power.Name, Detail: power.Description,
		Source: PowerFromClass, Owner: power.ClassName, Page: power.BookPage, WordedEffects: power.WordedEffects,
	}
}

func ownedGeneralPower(power book.GeneralPower, source PowerSource, owner string) OwnedPower {
	return OwnedPower{
		ID: power.ID, Name: power.Name, Detail: power.Description,
		Source: source, Owner: owner, Page: power.BookPage, WordedEffects: power.WordedEffects,
	}
}

// sourceOfGeneral separa o poder da Tormenta dos outros gerais: os dois moram no mesmo catálogo do `book`.
func sourceOfGeneral(power book.GeneralPower) PowerSource {
	if power.Kind == "tormenta" {
		return PowerFromTormenta
	}
	return PowerFromGeneral
}

// itemEnchantActivationsOf são os encantos ATIVÁVEIS dos itens EQUIPADOS.
//
// As duas restrições são regra, e cada uma responde uma pergunta diferente:
//
//   - ATIVÁVEL: o acervo é o que a pessoa pode FAZER, e um encanto passivo não
//     se faz — a Flamejante soma +1d6 de fogo sozinha, e ela já aparece no
//     cartão da arma e na Mochila. Listá-la aqui seria a mesma coisa duas
//     vezes. Quem responde "este tem gesto?" é o registro de ativações;
//   - EQUIPADO: espada guardada na mochila não dança. O gesto pede o item na
//     mão ou vestido, e é o mesmo critério que os modificadores do encanto já
//     usam (`condition: wielded`).
//
// O ENCANTO É DO ITEM, e por isso o `Owner` é o nome dele: duas espadas
// encantadas com a mesma coisa viram duas linhas, e sem o dono elas seriam
// iguais na tela.
func itemEnchantActivationsOf(dto CharacterDTO) []OwnedPower {
	outside := []OwnedPower{}
	for _, item := range dto.Items {
		if item.Equipped == nil || *item.Equipped == "" {
			continue
		}
		// O ITEM COMPOSTO tem gesto PRÓPRIO, e ele não é de encanto nenhum: a
		// Avalanche (p337) diz "gaste uma ação padrão e 6 PM para invocar uma
		// tempestade de gelo", e isso é do verbete.
		if catalog := catalogOf(item); catalog != nil && catalog.ComposedOf != nil {
			outside = append(outside, activationsOfItem(item, *catalog)...)
		}
		for _, id := range enchantsOf(item) {
			enchant := book.ItemByID(id)
			if enchant == nil {
				continue
			}
			outside = append(outside, activationsOfItem(item, *enchant)...)
		}
	}
	return outside
}

// catalogOf é o verbete do item da ficha, ou nil para o item caseiro.
func catalogOf(item ItemDTO) *book.Item {
	if item.CatalogID == nil || *item.CatalogID == "" {
		return nil
	}
	return book.ItemByID(*item.CatalogID)
}

// enchantsOf são os encantos EFETIVOS: os que o mestre pôs na ficha mais os que
// o verbete já traz (p337, p340).
//
// Os dois na mesma lista porque, para quem joga, não há diferença: a arma está
// encantada, e o gesto que o encanto oferece se faz do mesmo jeito.
func enchantsOf(item ItemDTO) []string {
	catalog := catalogOf(item)
	if catalog == nil || catalog.ComposedOf == nil {
		return item.Enchants
	}
	return append(append([]string{}, catalog.ComposedOf.Enchants...), item.Enchants...)
}

// activationsOfItem é o gesto que um verbete oferece, se ele tiver um.
//
// O `Owner` é o nome do ITEM da ficha, sempre: duas espadas com o mesmo encanto
// viram duas linhas, e sem o dono elas seriam iguais na tela.
func activationsOfItem(item ItemDTO, entry book.Item) []OwnedPower {
	spec := book.ActivationOf("item."+entry.ID, entry.Name)
	if spec == nil {
		return nil
	}
	return []OwnedPower{{
		ID: entry.ID, Name: spec.Name, Detail: entry.Description,
		Source: PowerFromItem, Owner: item.Name, Page: entry.BookPage,
	}}
}

// OwnsActivation diz se a ficha tem o poder daquela ativação — pelo id ou pelo nome, pela regra única do
// `book` (ver `book.OwnerIndex`).
func OwnsActivation(dto CharacterDTO, spec book.Activation) bool {
	return OwnedIndexOf(dto).Owns(spec)
}

// OwnedIndexOf são os poderes da ficha montados UMA vez, para perguntar várias ativações em seguida. Remontar o
// `OwnedPowers` a cada pergunta, num laço sobre o registro de ativações e outro sobre as perícias, custava ~46% da
// página de Perícias (ALE-520).
//
//	owned := sheet.OwnedIndexOf(dto)
//	for _, a := range book.Activations() { if owned.Owns(a) { … } }
func OwnedIndexOf(dto CharacterDTO) book.OwnerIndex {
	powers := OwnedPowers(dto)
	refs := make([]book.PowerRef, 0, len(powers))
	for _, owned := range powers {
		refs = append(refs, book.PowerRef{ID: owned.ID, Name: owned.Name})
	}
	return book.OwnerIndexOf(refs)
}

// borrowedAbilitiesOf são as habilidades que a Memória Póstuma tomou de outra
// raça (p29, ALE-504): da ficha, com a raça de origem como dona.
func borrowedAbilitiesOf(dto CharacterDTO) []OwnedPower {
	outside := []OwnedPower{}
	for _, b := range borrowedAbilities(dto) {
		outside = append(outside, ownedRaceAbility(b.ability, b.from.Name+" (Memória Póstuma)"))
	}
	book.SortByName(outside, func(p OwnedPower) string { return p.Name })
	return outside
}

// raceHeldPowersOf são os poderes que uma habilidade de raça deu: o da Tormenta
// que a Deformidade trocou por um bônus (p24, ALE-493), o geral da Memória
// Póstuma (p29, ALE-502). A ficha os TEM, e o dono é a habilidade.
func raceHeldPowersOf(dto CharacterDTO) []OwnedPower {
	outside := []OwnedPower{}
	abilities := raceAbilitiesWithChoice(dto)
	for id, picks := range RaceAbilityPicks(dto) {
		ability, known := abilities[id]
		if !known {
			continue
		}
		for _, pick := range picks {
			power, found := book.GeneralPowers()[pick]
			if !found {
				continue
			}
			outside = append(outside, ownedGeneralPower(power, sourceOfGeneral(power), ability.Name))
		}
	}
	return outside
}

// raceAbilitiesOf são as habilidades de cada raça da ficha.
//
// Quem lê o catálogo é o `RaceTraitsByKey`, indexado por id E por nome, porque
// o personagem guarda a raça por um dos dois.
func raceAbilitiesOf(dto CharacterDTO) []OwnedPower {
	outside := []OwnedPower{}
	for i, r := range dto.Races {
		race, found := book.RaceTraitsByKey()[r.Race]
		if !found {
			continue
		}
		ancestry := raceAncestry(dto, i, r.Race)
		for _, ability := range race.Abilities {
			// A habilidade da OUTRA ascendência não é da ficha (p31, ALE-505).
			if ability.Ancestry != "" && ability.Ancestry != ancestry {
				continue
			}
			outside = append(outside, ownedRaceAbility(ability, race.Name))
		}
	}
	return outside
}

// chosenOriginBenefitsOf são só os ESCOLHIDOS: a origem oferece mais do que o
// personagem leva, então listar todos daria como possuído o que ninguém pegou.
func chosenOriginBenefitsOf(dto CharacterDTO) []OwnedPower {
	origin, found := book.Origins()[dto.Origin]
	if !found {
		return nil
	}
	chosen := map[string]bool{}
	for _, id := range UnmarshalStrings(dto.OriginChoices) {
		chosen[id] = true
	}
	outside := []OwnedPower{}
	for _, b := range OriginBenefitsOf(origin) {
		if !chosen[b.ID] {
			continue
		}
		outside = append(outside, OwnedPower{
			ID: b.ID, Name: b.Name, Detail: b.Description,
			Source: PowerFromOrigin, Owner: origin.Name, Page: origin.BookPage, WordedEffects: b.WordedEffects,
		})
	}
	return outside
}

// originPickedPowersOf são os poderes escolhidos DENTRO de um benefício de origem ("um
// poder de combate a sua escolha", p91). O benefício já sai no `chosenOriginBenefitsOf`,
// mas o poder escolhido nele é outro poder, com o gesto dele: sem esta lista, o motor
// somava os modificadores do Bloqueio com Escudo e o Usar recusava dizendo que a ficha
// não o tinha. Quem diz quais são é o motor (`OriginPickedPowerIDs`), a mesma resposta
// que a derivação usa.
func originPickedPowersOf(dto CharacterDTO) []OwnedPower {
	if dto.Ruleset == nil {
		return nil
	}
	ch, err := EngineCharacterFrom(dto)
	if err != nil {
		return nil
	}
	owner := ""
	if origin, found := book.Origins()[dto.Origin]; found {
		owner = origin.Name
	}
	outside := []OwnedPower{}
	for _, id := range dto.Ruleset.OriginPickedPowerIDs(ch) {
		power, found := book.GeneralPowers()[id]
		if !found {
			continue
		}
		// A PROCEDÊNCIA É A ORIGEM, e não "poder geral": é ela que o dá, e ele não
		// ocupa vaga — o `FreePicks` conta como grátis o que não vem da classe nem
		// das vagas de poder geral.
		outside = append(outside, ownedGeneralPower(power, PowerFromOrigin, owner))
	}
	return outside
}

// automaticClassPowersOf são as que o NÍVEL concede, sem escolha.
//
// Quem decide a posse é o MOTOR, com a mesma regra que a derivação usa para
// somar os modificadores. A lista de ESCOLHIDOS entra vazia de propósito: quem
// escolheu já sai em `chosenPowersOf`, e passá-la aqui daria o poder duas vezes.
func automaticClassPowersOf(dto CharacterDTO) []OwnedPower {
	choices := ClassChoiceSelections(dto)
	outside := []OwnedPower{}
	for _, class := range dto.Classes {
		for _, power := range book.ClassPowers() {
			if power.ClassName != class.ClassName {
				continue
			}
			if !engine.OwnsClassPower(power.ForEngine(), int(class.Level), nil, choices[class.ClassName]) {
				continue
			}
			outside = append(outside, ownedClassPower(power))
		}
	}
	book.SortByName(outside, func(p OwnedPower) string { return p.Name })
	return outside
}

// chosenPowersOf são os ids da coluna `classPowers` — poder de classe, poder
// geral ou poder da Tormenta, nessa ordem de busca.
//
// Blob torto vira lista vazia: a ficha não pode deixar de abrir porque uma linha
// do banco está errada.
func chosenPowersOf(dto CharacterDTO) []OwnedPower {
	outside := []OwnedPower{}
	chosen := map[string]bool{}
	for _, id := range UnmarshalStrings(dto.ClassPowers) {
		chosen[id] = true
	}
	choices := ClassChoiceSelections(dto)
	for _, id := range UnmarshalStrings(dto.ClassPowers) {
		if power, found := book.ClassPowers()[id]; found {
			// A REGRA DE POSSE é do motor, classe por classe: o poder é de UMA, e o nível
			// que o concede é o NAQUELA classe (um bárbaro 3/ladino 2 tem as vagas das duas).
			if !ownsChosenClassPower(dto, power, chosen, choices) {
				continue
			}
			outside = append(outside, ownedClassPower(power))
			continue
		}
		if power, found := book.GeneralPowers()[id]; found {
			outside = append(outside, ownedGeneralPower(power, sourceOfGeneral(power), ""))
		}
	}
	return outside
}

// ownsChosenClassPower diz se a ficha tem o poder de classe escolhido, pela regra do
// motor (`engine.OwnsClassPower`) com o nível na classe dele.
func ownsChosenClassPower(
	dto CharacterDTO, power book.ClassPower, chosen map[string]bool, choices map[string]engine.ClassChoiceSelections,
) bool {
	for _, class := range dto.Classes {
		if class.ClassName != power.ClassName {
			continue
		}
		if engine.OwnsClassPower(power.ForEngine(), int(class.Level), chosen, choices[class.ClassName]) {
			return true
		}
	}
	return false
}

// OwnsPower diz se a ficha tem o poder de id dado, de QUALQUER procedência: é a mesma
// lista que a aba Poderes mostra e que o Usar consulta (`OwnsActivation`). Quem pergunta
// "eu tenho este poder?" fora da tela pergunta aqui, e não a uma resposta por procedência.
//
//	sheet.OwnsPower(dto, engine.WildTierPowerID(engine.WildTierNormal))
func OwnsPower(dto CharacterDTO, id string) bool {
	if slices.ContainsFunc(OwnedPowers(dto), func(owned OwnedPower) bool { return owned.ID == id }) {
		return true
	}
	// O benefício de origem que DÁ um poder pelo nome está na lista com o id do benefício: quem sabe que ele é o Ginete é o motor.
	if dto.Ruleset == nil {
		return false
	}
	ch, err := EngineCharacterFrom(dto)
	return err == nil && dto.Ruleset.HoldsGeneralPower(ch, id)
}

// godPowerOf são os poderes que a devoção concede, pelo id do catálogo que a ficha guarda. Um id que o livro não
// tem não entra no acervo.
//
// Eles não apareciam no acervo da tela, e a falta ficava calada: o Dom da Verdade
// (p133) está na ficha de quem é devoto de Khalmyr e não estava na lista que diz
// o que o personagem tem.
func godPowerOf(dto CharacterDTO) []OwnedPower {
	var owned []OwnedPower
	for _, id := range dto.GodPowers {
		power, ok := book.DivinePowerOf(id)
		if !ok {
			continue
		}
		owned = append(owned, OwnedPower{
			ID: power.ID, Name: power.Name, Detail: power.Description,
			Source: PowerFromGod, Owner: power.Source, Page: power.BookPage, WordedEffects: power.WordedEffects,
		})
	}
	return owned
}
