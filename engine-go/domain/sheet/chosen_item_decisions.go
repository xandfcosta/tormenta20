package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/infra/db/sqlcgen"
)

// O ITEM ESCOLHIDO: o que se faz a UM item que já está na mochila — a melhoria e o material, o encanto, a
// categoria maior e a marca "feita por mim". A escolha que o item ou a melhoria pedem está em
// `item_choice_decisions.go`. A melhoria pode mover o PV máximo e o treino que uma escolha nomeia, e fecha como
// guardar o item (`withItemSettled`). O encanto fecha pelo mesmo caminho, por ser sobreposição como ela: nenhum do
// livro move o PV hoje, e a conta não pergunta de onde o PV veio. O resto só acrescenta o fato.

// ImproveItem troca as melhorias e o material do item pelo pedido inteiro, e o vazio é sem material. A escolha
// da melhoria que sai vai junto no fato: a melhoria mora num JSON, e a chave estrangeira não a alcança.
//
// A regra é a do livro, contando o que o verbete já traz, e a da mesa para a melhoria que o mestre
// escreveu. O ENCANTO NÃO PASSA POR AQUI: quem encanta é o mestre, pelo `EnchantItem`.
func (d *Decision) ImproveItem(itemID int64, improvements []string, material string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	catalog := catalogEntryOf(item)
	if twice := book.RepeatedImprovement(improvements); twice != "" {
		return fmt.Errorf("a melhoria %q veio duas vezes: cada melhoria entra uma vez no item", twice)
	}
	if err := improvementCountProblem(catalog, improvements, material); err != nil {
		return err
	}
	if err := itemTakesOverlays(catalog, len(improvements) > 0 || material != ""); err != nil {
		return err
	}
	fromBook, fromTable := splitImprovementIDs(improvements)
	if err := overlaysFitItem(*catalog, fromBook, "improvement"); err != nil {
		return err
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	if err := tableImprovementsFit(dto.Ruleset, dto.ID, *catalog, UnmarshalStrings(item.Improvements), fromTable); err != nil {
		return err
	}
	var materials []string
	if material != "" {
		materials = []string{material}
	}
	if err := overlaysFitItem(*catalog, materials, "material"); err != nil {
		return err
	}
	chosen, err := rowsOf[sqlcgen.CharacterItemImprovementChoice](d.sheet, "character_item_improvement_choices")
	if err != nil {
		return err
	}
	var dropped []string
	for _, choice := range chosen {
		if choice.Itemid == itemID && !slices.Contains(improvements, choice.Improvementid) {
			dropped = append(dropped, choice.Improvementid)
		}
	}
	return d.withItemSettled(ItemImproved{
		ItemID: itemID, Improvements: improvements, Material: optional(material), DroppedChoices: dropped,
	})
}

// EnchantItem troca os encantos do item pelo conjunto inteiro, com a escolha que cada um pede (o tipo da
// Anticriatura, p335), e o vazio limpa. As regras do conjunto — família, teto, pré-requisito — são do livro
// (`book.FitsItemEnchants`). QUEM pode encantar — o mestre (p333) — é de quem chama, que sabe quem pede.
//
//	d.EnchantItem(espada, []string{"encanto-anticriatura"}, map[string]string{"encanto-anticriatura": "morto-vivo"})
func (d *Decision) EnchantItem(itemID int64, enchants []string, choices map[string]string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	if err := book.FitsItemEnchants(catalogEntryOf(item), enchants); err != nil {
		return err
	}
	if err := book.FitsEnchantChoices(enchants, choices); err != nil {
		return err
	}
	return d.withItemSettled(ItemEnchanted{ItemID: itemID, Enchants: enchants, Choices: choices})
}

// ToggleOversizedWeapon marca ou desmarca a arma como feita para uma categoria de tamanho maior, e ajusta o
// espaço a mais que ela ocupa: um a mais ao marcar, um a menos ao desmarcar, com o mínimo de meio espaço (p106).
// Marcar é pôr peso na mochila, e o teto do dobro da carga vale (`RefusesPastTheDouble`); desmarcar sempre passa.
func (d *Decision) ToggleOversizedWeapon(itemID int64) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	if catalog := catalogEntryOf(item); catalog == nil || catalog.Weapon == nil {
		return fmt.Errorf("%s não é uma arma do livro, e só arma tem categoria de tamanho", item.Name)
	}
	marked, err := rowsOf[sqlcgen.CharacterOversizedWeapon](d.sheet, "character_oversized_weapons")
	if err != nil {
		return err
	}
	if slices.ContainsFunc(marked, func(m sqlcgen.CharacterOversizedWeapon) bool { return m.Itemid == itemID }) {
		return d.add(ItemResized{ItemID: itemID, Oversized: false, Slots: max(item.Slots-1, 0.5)})
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	if err := RefusesPastTheDouble(dto, float64(item.Quantity)); err != nil {
		return err
	}
	return d.add(ItemResized{ItemID: itemID, Oversized: true, Slots: item.Slots + 1})
}

// ToggleItemMadeByOwner põe a marca "feita por mim" no item que não a tem, e a tira do que tem: o app não sabe
// quem fabricou a arma, e o Ferreiro e o Cano Raiado valem na "arma feita por você mesmo" (p69). Quem diz é o
// jogador (decisão do dono).
func (d *Decision) ToggleItemMadeByOwner(itemID int64) error {
	if _, err := d.itemOfThisSheet(itemID); err != nil {
		return err
	}
	marked, err := rowsOf[sqlcgen.CharacterItemMadeByOwner](d.sheet, "character_item_made_by_owner")
	if err != nil {
		return err
	}
	made := slices.ContainsFunc(marked, func(m sqlcgen.CharacterItemMadeByOwner) bool { return m.Itemid == itemID })
	return d.add(ItemMadeByOwner{ItemID: itemID, Made: !made})
}

// catalogEntryOf é o verbete do livro de um item da mochila, ou nil no item próprio.
func catalogEntryOf(item sqlcgen.CharacterItem) *book.Item {
	if !item.Catalogid.Valid {
		return nil
	}
	return book.ItemByID(item.Catalogid.String)
}
