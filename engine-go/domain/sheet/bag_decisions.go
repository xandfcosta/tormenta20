package sheet

import (
	"errors"
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A MOCHILA, como regra da decisão do comando: o dinheiro, o item que entra, o que se edita, o que sai e o que se
// veste ou empunha. Quem chama diz QUAL item, pelo id; a regra confere que ele é desta ficha, sobre a ficha
// refeita, porque o id vem do endereço e o endereço se escreve à mão. O usar e o carregar dose moram no
// `bag_consume.go`.

// StackPastCeiling é a pilha que passaria do teto (`MaxItemQuantity`): é recusa de regra, e não falha, e quem a
// mostra como frase — a entrega do mestre — a reconhece pelo tipo.
type StackPastCeiling struct {
	Name  string
	Total int64
}

func (e StackPastCeiling) Error() string {
	return fmt.Sprintf("%s somaria %d, e o máximo são %d", e.Name, e.Total, MaxItemQuantity)
}

// ChangeMoney recebe, gasta ou corrige o dinheiro da ficha (`BalanceAfterMoneyGesture`). A conta parte do que
// está gravado, e não de um saldo que quem chama mande. O saldo que não muda não ganha fato.
func (d *Decision) ChangeMoney(mode string, value float64) error {
	row, err := d.sheet.character()
	if err != nil {
		return err
	}
	balance, refusal := BalanceAfterMoneyGesture(row.Tibar, mode, value)
	if refusal != "" {
		return errors.New(refusal)
	}
	if balance == row.Tibar {
		return nil
	}
	return d.add(TibarSet{Tibar: balance})
}

// AddCatalogItem põe na mochila um item do Capítulo 3, e devolve o id da linha: a nova, ou a pilha em que ele
// somou.
//
// O NOME e os ESPAÇOS saem do catálogo e não de quem chama, e isso é a regra e não zelo: são dado transcrito do
// livro, e deixar o navegador mandá-los abriria a porta para uma "Espada longa" de 0 espaços. Cada gesto põe um,
// e a quantidade maior é do Editar do item. O item que só o mestre entrega recusa (p333, p346), e o que não cabe
// no dobro da carga também (p141).
func (d *Decision) AddCatalogItem(catalogID string) (int64, error) {
	catalog := book.ItemByID(catalogID)
	if catalog == nil {
		return 0, fmt.Errorf("o item %q não existe no livro", catalogID)
	}
	if catalog.MasterOnly() {
		return 0, fmt.Errorf("%s só entra na mochila pela entrega do mestre, na sessão (p333, p346)", catalog.Name)
	}
	if err := d.refusePastTheDouble(catalog.Slots); err != nil {
		return 0, err
	}
	return d.PutItem(ItemRow{CatalogID: &catalog.ID, Name: catalog.Name, Quantity: 1, Slots: catalog.Slots},
		catalog.StacksInTheBag())
}

// PutItem põe a linha na mochila e devolve o id dela, que é o da decisão quando a linha é nova. Com `stacks`, o
// item do livro soma na primeira linha que ainda é só ele — fora do corpo, sem material nem melhoria, com o nome e
// os espaços do livro —, e a pilha que passaria do teto recusa com `StackPastCeiling`. Linha no corpo, melhorada
// ou editada não recebe a soma: a peça nova ganharia o lugar, as melhorias ou o nome da outra.
//
// É a mesma regra para o item que o jogador põe e o que o mestre entrega.
func (d *Decision) PutItem(item ItemRow, stacks bool) (int64, error) {
	if stacks && item.CatalogID != nil {
		lines, err := rowsOf[sqlcgen.CharacterItem](d.sheet, "character_items")
		if err != nil {
			return 0, err
		}
		for _, line := range lines {
			plain := !line.Equipped.Valid && !line.Material.Valid && line.Improvements == "[]"
			sameEntry := line.Catalogid.String == *item.CatalogID && line.Name == item.Name && line.Slots == item.Slots
			if !plain || !sameEntry {
				continue
			}
			total := line.Quantity + item.Quantity
			if total > MaxItemQuantity {
				return 0, StackPastCeiling{Name: item.Name, Total: total}
			}
			return line.ID, d.add(ItemQuantitySet{ItemID: line.ID, Quantity: total})
		}
	}
	item.ID, item.CreatedAt = d.newID(), dbvalue.NowISO()
	if item.Improvements == nil {
		item.Improvements = []string{}
	}
	return item.ID, d.add(ItemAdded{Item: item})
}

// AddCustomItem cria o item que o livro não tem — a lembrança de um NPC, a chave de um cofre —, e devolve o id da
// decisão da linha. Ele nunca soma: dois itens caseiros são diferentes, mesmo com o mesmo nome.
func (d *Decision) AddCustomItem(name string, amount int64, spaces float64) (int64, error) {
	if err := customItemRefusal(name, amount, spaces); err != nil {
		return 0, err
	}
	if err := d.refusePastTheDouble(float64(amount) * spaces); err != nil {
		return 0, err
	}
	return d.PutItem(ItemRow{Name: name, Quantity: amount, Slots: spaces}, false)
}

// EditItem grava nome, quantidade e espaços de um item da mochila. O que o item passa a ocupar a mais entra na
// conta do dobro da carga (p141).
func (d *Decision) EditItem(itemID int64, name string, amount int64, spaces float64) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	if err := customItemRefusal(name, amount, spaces); err != nil {
		return err
	}
	if err := d.refusePastTheDouble(float64(amount)*spaces - float64(item.Quantity)*item.Slots); err != nil {
		return err
	}
	return d.add(ItemEdited{ItemID: itemID, Name: name, Quantity: amount, Slots: spaces})
}

// RemoveItem tira o item da ficha, com o que pende dele.
func (d *Decision) RemoveItem(itemID int64) error {
	if _, err := d.itemOfThisSheet(itemID); err != nil {
		return err
	}
	return d.withItemSettled(ItemRemoved{ItemID: itemID})
}

// customItemRefusal é a recusa do item caseiro: o nome, a quantidade e os espaços, que contam de meio em meio
// (uma adaga ocupa 1, um bálsamo 0,5, p141).
func customItemRefusal(name string, amount int64, spaces float64) error {
	switch {
	case name == "":
		return fmt.Errorf("informe um nome para o item")
	case len([]rune(name)) > MaxItemNameLength:
		return fmt.Errorf("o nome tem %d letras, e o máximo são %d", len([]rune(name)), MaxItemNameLength)
	case amount < 1 || amount > MaxItemQuantity:
		return fmt.Errorf("a quantidade %d está fora de 1 a %d", amount, MaxItemQuantity)
	case spaces < 0 || SlotsNotMultiple(spaces):
		return fmt.Errorf("os espaços (%v) têm de ser múltiplos de 0,5", spaces)
	}
	return nil
}

// refusePastTheDouble recusa o que passaria do dobro do limite de carga (`RefusesPastTheDouble`).
func (d *Decision) refusePastTheDouble(added float64) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	return RefusesPastTheDouble(dto, added)
}

// RefusesPastTheDouble recusa os `added` espaços que fariam a ficha passar do dobro do limite de carga (p141).
// A conta é a da ficha com os situacionais ligados, a mesma da barra da Mochila, para a recusa e a barra não
// discordarem do limite; sem as regras carregadas, não há conta, e não há recusa.
//
// Só os gestos de item passam por aqui. O dinheiro também é carga, mas o mestre entrega o tesouro na voz, e
// recusá-lo deixaria a ficha mentindo sobre o que a mesa decidiu; a Mochila mostra o excesso no aviso.
func RefusesPastTheDouble(dto CharacterDTO, added float64) error {
	if dto.Ruleset == nil {
		return nil
	}
	ec, err := EngineCharacterFrom(dto)
	if err != nil {
		return nil
	}
	load := dto.Ruleset.ComputeSheet(ec, ToStringSet(dto.Conditionals)).Load
	if load.FitsAdding(added) {
		return nil
	}
	return fmt.Errorf("não cabe na mochila (p141): ficaria com %s espaços, e o máximo é o dobro do limite, %d",
		WithComma(load.Used+added), load.Max)
}

// itemOfThisSheet é a linha do item na ficha refeita; o que não está nela é de outra ficha, ou não existe mais.
func (d *Decision) itemOfThisSheet(itemID int64) (sqlcgen.CharacterItem, error) {
	item, err := d.sheet.item(itemID)
	if err != nil {
		return sqlcgen.CharacterItem{}, fmt.Errorf("o item %d não é desta ficha", itemID)
	}
	return item, nil
}

// withItemSettled decide o fato que muda o que a ficha carrega com o que ele pede depois. Guardar um item de +Int
// pode tirar a ficha de uma escolha que nomeia perícia, e a recusa é a do `ChosenExpertisesFit`; o item pode dar PV
// (os anéis, p342) ou Constituição, e o PV segue o máximo (`FollowMaximumChange`) — guardá-lo com pouca vida pode
// derrubar. Ficha sem escolhas que nomeiam perícia não paga a conta delas.
func (d *Decision) withItemSettled(change characterFact) error {
	before, err := d.Sheet()
	if err != nil {
		return err
	}
	if err := d.add(change); err != nil {
		return err
	}
	after, err := d.Sheet()
	if err != nil {
		return err
	}
	if HasExpertiseChoice(before.PowerChoices) || HasRaceAbilityPicks(before.RaceAttributeChoices, before.SecondaryRaceChoices) {
		if err := ChosenExpertisesFit(after); err != nil {
			return err
		}
	}
	return d.FollowMaximumChange(before, after)
}

// EquipPlaces são os lugares do livro: os três do corpo e a pata da Membros Extras (p137). O vazio guarda.
var EquipPlaces = []string{"vested", "wielded", "wielded2", engine.LegSlot}

// EquipItem põe o item num lugar do corpo, e o vazio o guarda na mochila.
//
// O EIXO sai do catálogo EMBUTIDO (`book.ItemByID`), que existe sempre que o binário existe: uma regra que se
// desligasse com o catálogo vazio de uma bancada deixaria o escudo vestível. A regra da mesa empresta o vestir ao
// item que ela faz empunhado (`ItemsWornAsWielded`), e a pata tem a recusa dela (p137).
func (d *Decision) EquipItem(itemID int64, place string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	if place == "" {
		return d.withItemSettled(ItemEquipped{ItemID: itemID})
	}
	if !contains(EquipPlaces, place) {
		return fmt.Errorf("%q não é um lugar de equipar", place)
	}
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	catalog := book.ItemByID(item.Catalogid.String)
	if place == engine.LegSlot {
		if err := legRefusal(dto, item.Name, catalog); err != nil {
			return err
		}
	} else if _, refusal := EquipAxisError(engineItemOf(catalog), place); refusal != "" {
		lent, err := ItemsWornAsWielded(dto)
		if err != nil {
			return err
		}
		if place != "vested" || !lent[itemID] {
			return errors.New(refusal)
		}
	}
	items, err := rowsOf[sqlcgen.CharacterItem](d.sheet, "character_items")
	if err != nil {
		return err
	}
	if refusal := EquipLimitErrorOver(items, itemID, place); refusal != "" {
		return errors.New(refusal)
	}
	return d.withItemSettled(ItemEquipped{ItemID: itemID, Place: &place})
}

// legRefusal confere a pata: a ficha arma as patas, e a arma é leve corpo a corpo (p137).
func legRefusal(dto CharacterDTO, name string, catalog *book.Item) error {
	if !ArmsTheLegs(dto) {
		return fmt.Errorf("a pata insetoide só empunha arma com a Membros Extras e, junto, a Ambidestria ou o Estilo de Duas Armas (p137)")
	}
	if catalog == nil || catalog.Weapon == nil || !engine.FitsALeg(catalog.Weapon.Purpose, catalog.Weapon.Hand) {
		return fmt.Errorf("a pata insetoide empunha só arma leve corpo a corpo (p137), e %q não é", name)
	}
	return nil
}

// ArmsTheLegs diz se a ficha arma as patas da Membros Extras (p137). Sem regras carregadas, a resposta é não.
func ArmsTheLegs(dto CharacterDTO) bool {
	if dto.Ruleset == nil {
		return false
	}
	ec, err := EngineCharacterFrom(dto)
	return err == nil && dto.Ruleset.CanArmTheLegs(ec)
}

// engineItemOf é o verbete do livro na forma que o eixo de equipar pergunta; nil sem verbete.
func engineItemOf(catalog *book.Item) *engine.CatalogItem {
	if catalog == nil {
		return nil
	}
	return &engine.CatalogItem{
		ID: catalog.ID, Name: catalog.Name, Category: catalog.Category, Equip: catalog.Equip, Slots: catalog.Slots,
	}
}
