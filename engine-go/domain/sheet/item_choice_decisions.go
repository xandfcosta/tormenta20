package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/infra/db/sqlcgen"
)

// A ESCOLHA QUE O ITEM PEDE, e a que a MELHORIA pede. Quem escolhe é o jogador, e trocar é escolher de novo
// (decisão do dono). Cada uma confere que o item pede aquela escolha e que a resposta existe no livro.

// ChooseItemSchool escolhe a escola do tomo hermético, que dá +2 na CD "das magias arcanas dessa escola" (p160).
//
//	d.ChooseItemSchool(tomo, "evocacao")
func (d *Decision) ChooseItemSchool(itemID int64, school string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	if entry := catalogEntryOf(item); entry == nil || !entry.AsksFor("school") {
		return fmt.Errorf("%s não pede escola; quem pede é o tomo hermético (p160)", item.Name)
	}
	if !slices.ContainsFunc(book.SpellSchools(), func(s book.SpellSchool) bool { return s.ID == school }) {
		return fmt.Errorf("%q não é uma escola de magia; esperava uma das oito escolas, como \"evocacao\"", school)
	}
	return d.add(ItemChoiceSet{ItemID: itemID, Choice: school})
}

// ChooseItemGod escolhe o deus do símbolo sagrado: o +1 em resistência é do "símbolo sagrado de um deus do qual
// é devoto" (p157), e o −1 PM do Símbolo abençoado é de quem "for devoto do deus" (p345).
//
//	d.ChooseItemGod(simbolo, "wynna")
func (d *Decision) ChooseItemGod(itemID int64, god string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	if entry := catalogEntryOf(item); entry == nil || !entry.AsksFor("god") {
		return fmt.Errorf("%s não pede deus; quem pede é o símbolo sagrado (p157) e o abençoado (p345)", item.Name)
	}
	if !slices.ContainsFunc(book.CatalogGods(), func(g book.God) bool { return g.ID == god }) {
		return fmt.Errorf("%q não é um deus do Panteão; esperava o id de um dos vinte, como \"wynna\"", god)
	}
	return d.add(ItemChoiceSet{ItemID: itemID, Choice: god})
}

// ChooseItemPartner escolhe o tipo que o animal comprado serve, quando o livro dá dois: o cão de caça é
// perseguidor para quem é treinado em Adestramento ou montaria para quem é menor que ele (p162). Aqui se confere
// só que o tipo é um dos do animal; se ele serve à ficha, quem decide é o motor, a cada conta, porque o treino e
// a raça mudam depois da escolha.
//
//	d.ChooseItemPartner(cao, "cao-de-caca")
func (d *Decision) ChooseItemPartner(itemID int64, kind string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	entry := catalogEntryOf(item)
	if entry == nil || entry.Partner == nil || len(entry.Partner.Types) < 2 {
		return fmt.Errorf("%s não tem escolha de tipo de parceiro; quem tem é o cão de caça (p162)", item.Name)
	}
	known := false
	for _, option := range entry.Partner.Types {
		known = known || option.Type == kind
	}
	if !known {
		return fmt.Errorf("o %s não é parceiro do tipo %q; esperava um dos tipos dele, como %q",
			entry.Name, kind, entry.Partner.Types[0].Type)
	}
	return d.add(ItemChoiceSet{ItemID: itemID, Choice: kind})
}

// ChooseImprovementSpell escolhe a magia que a melhoria pede: o Harmonizado diz "escolha uma magia. Seu custo
// diminui em –1 PM" (p165). A lista é o livro inteiro, e não só o grimório (decisão do dono): o livro não prende
// a escolha ao que a ficha sabe. O ritual de um dia e T$ 100 que a troca pede é com o mestre.
//
//	d.ChooseImprovementSpell(cajado, "melhoria-harmonizado-esoterico", "bola-de-fogo")
func (d *Decision) ChooseImprovementSpell(itemID int64, improvement, spell string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	entry := book.ItemByID(improvement)
	if entry == nil || !entry.AsksFor("spell") {
		return fmt.Errorf("%q não pede magia; quem pede é o Harmonizado (p165)", improvement)
	}
	if !slices.Contains(UnmarshalStrings(item.Improvements), improvement) {
		return fmt.Errorf("%s não tem a melhoria %s; aplique-a pelas Melhorias antes de escolher a magia",
			item.Name, entry.Name)
	}
	if _, found := book.SpellByID(spell); !found {
		return fmt.Errorf("%q não é uma magia do livro; esperava o id de uma delas, como \"bola-de-fogo\"", spell)
	}
	return d.add(ImprovementChoiceSet{ItemID: itemID, ImprovementID: improvement, Choice: spell})
}

// ChooseImprovementAbility escolhe a habilidade que a arma Harmonizada corta: "Escolha uma habilidade ativada ao
// se fazer um ataque […] e que custe pontos de mana" (p165). Valem os poderes do livro que se pagam no golpe —
// a lista é a do livro, pela mesma razão da magia do Harmonizado — e o gasto de um encanto DESTA arma (decisão
// do dono), que é o único que sai com ela.
//
//	d.ChooseImprovementAbility(espada, "melhoria-harmonizada-arma", "class.paladino.golpe-divino-1d8")
func (d *Decision) ChooseImprovementAbility(itemID int64, improvement, power string) error {
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	entry := book.ItemByID(improvement)
	if entry == nil || !entry.AsksFor("boost") {
		return fmt.Errorf("%q não pede habilidade; quem pede é a Harmonizada (p165)", improvement)
	}
	if !slices.Contains(UnmarshalStrings(item.Improvements), improvement) {
		return fmt.Errorf("%s não tem a melhoria %s; aplique-a pelas Melhorias antes de escolher a habilidade",
			item.Name, entry.Name)
	}
	paid, err := d.paidOnAttackWith(itemID, power)
	if err != nil {
		return err
	}
	if !paid {
		return fmt.Errorf("%q não é uma habilidade que se paga no ataque com %s; esperava um poder como %q, ou o "+
			"encanto desta arma que se paga no golpe", power, item.Name, "class.paladino.golpe-divino-1d8")
	}
	return d.add(ImprovementChoiceSet{ItemID: itemID, ImprovementID: improvement, Choice: power})
}

// paidOnAttackWith diz se `power` se paga no golpe com o item: um poder de classe com impulso, ou um encanto
// do item com gasto (p335-336).
func (d *Decision) paidOnAttackWith(itemID int64, power string) (bool, error) {
	if found, ok := book.ClassPowers()[power]; ok {
		return found.Boost != nil, nil
	}
	enchants, err := rowsOf[sqlcgen.CharacterItemEnchant](d.sheet, "character_item_enchants")
	if err != nil {
		return false, err
	}
	carried := slices.ContainsFunc(enchants, func(e sqlcgen.CharacterItemEnchant) bool {
		return e.Itemid == itemID && e.Enchantid == power
	})
	entry := book.ItemByID(power)
	return carried && entry != nil && entry.Boost != nil, nil
}
