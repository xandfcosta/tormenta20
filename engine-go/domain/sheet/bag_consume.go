package sheet

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// O QUE SE GASTA da mochila, como regra da decisão do comando: usar um consumível e carregar a dose de um preparado
// na arma. Os dois tiram uma unidade do item, e o que sobra de cada um é o que o gasto deixa.

// ErrDailyPortion é a recusa da porção diária, RECONHECÍVEL em vez de texto. A decisão a acha na ficha refeita: o
// efeito do prato de hoje é o marcador de que a porção foi comida, e a mesma linha não abre duas vezes
// (`ErrEffectAlreadyOpen`). O UNIQUE (characterId, catalogId, scope) da tabela continua atrás dela, para duas
// decisões que corram juntas.
var ErrDailyPortion = errors.New("apenas uma porção por dia")

// UseItem gasta uma unidade do consumível `itemID`: a rolagem imediata presa no máximo, a linha de efeito de cena ou
// dia, e a baixa do item. `hpRolled` e `mpRolled` são o dado que a mesa rolou, e o nil é a média.
func (d *Decision) UseItem(itemID int64, hpRolled, mpRolled *int64) error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	item, err := d.itemOfThisSheet(itemID)
	if err != nil {
		return err
	}
	if !item.Catalogid.Valid {
		return fmt.Errorf("%q é um item custom e não tem o que usar", item.Name)
	}
	cat := book.ItemByID(item.Catalogid.String)
	if cat == nil || cat.Consumable == nil {
		return fmt.Errorf("%q não é um consumível", item.Name)
	}
	if item.Quantity < 1 {
		return fmt.Errorf("não sobrou nenhum uso de %q", item.Name)
	}
	if DoseEffectOf(cat.ID) != nil {
		return fmt.Errorf("%s só se usa carregando uma arma com %s; para gastar de outro jeito, remova da mochila",
			cat.Name, AlchemicalInjectionName)
	}
	spec := cat.Consumable

	hpGain, hasHp := rollGain(hpRolled, spec.Instant, true)
	mpGain, hasMp := rollGain(mpRolled, spec.Instant, false)
	if hasHp && IsMundaneCure(cat.ID) {
		// A CURA MUNDANA soma o que a ficha dá a ela (o Médico de Campo, p89). Sem a ficha calculada a cura sairia
		// sem a soma, e calada: recusa em vez de curar menos. Só ela calcula a ficha: a poção cura como sempre
		// curou, sem recusa nova.
		computed, err := Compute(dto)
		if err != nil {
			return fmt.Errorf("calcular a ficha para a cura de %q: %w", cat.Name, err)
		}
		bonus, _ := MundaneCureBonus(cat.ID, computed)
		hpGain += bonus
	}

	if wantsEffectRow(spec) {
		applied, err := appliedEffect(d.sheet, EffectLine{
			Source: "consumable", CatalogID: cat.ID, Scope: spec.Scope,
			Modifiers: ModifiersColumn(engine.ModifiersFromBook(spec.Modifiers)),
		}, false)
		if errors.Is(err, ErrEffectAlreadyOpen) {
			return ErrDailyPortion
		}
		if err != nil {
			return err
		}
		applied.Effect.ID, applied.Effect.CreatedAt = d.newID(), dbvalue.NowISO()
		if err := d.add(applied); err != nil {
			return err
		}
	}
	if err := d.spendOne(item); err != nil {
		return err
	}

	// O poço sai do funil mesmo quando o item não cura nada: a ficha que ele mede é a que ficou sem o item e com o
	// efeito, e é ela que diz o máximo.
	after, err := d.Sheet()
	if err != nil {
		return err
	}
	_, err = d.ApplyToPools(&after, func(pools Pools) (Pools, error) {
		if hasHp {
			pools.HpCurrent += int64(hpGain)
		}
		if hasMp {
			pools.MpCurrent += int64(mpGain)
		}
		return pools, nil
	})
	return err
}

// LoadDose carrega um item da mochila na Injeção alquímica de uma arma da mesma ficha (p165): "carregá-la exige
// uma ação completa e o gasto dos itens". A ação é da mesa, como a de usar um item; o gasto é daqui, na mesma
// decisão que põe a dose.
func (d *Decision) LoadDose(doseItemID, weaponItemID int64) error {
	dose, err := d.itemOfThisSheet(doseItemID)
	if err != nil {
		return err
	}
	weapon, err := d.itemOfThisSheet(weaponItemID)
	if err != nil {
		return err
	}
	if !dose.Catalogid.Valid || DoseEffectOf(dose.Catalogid.String) == nil {
		return fmt.Errorf("%s não carrega na %s", dose.Name, AlchemicalInjectionName)
	}
	catalog := book.ItemByID(weapon.Catalogid.String)
	if catalog == nil || catalog.Weapon == nil || !HoldsDoses(weapon.Improvements) {
		return fmt.Errorf("%s não tem a melhoria %s", weapon.Name, AlchemicalInjectionName)
	}
	doses, err := rowsOf[sqlcgen.CharacterItemDose](d.sheet, "character_item_doses")
	if err != nil {
		return err
	}
	held := 0
	for _, loaded := range doses {
		if loaded.Itemid == weapon.ID {
			held++
		}
	}
	if held >= MaxDoses {
		return fmt.Errorf("a %s guarda %d doses, e %s já tem %d", AlchemicalInjectionName, MaxDoses, weapon.Name, held)
	}
	if err := d.add(DoseLoaded{ItemID: weapon.ID, DoseID: d.newID(), CatalogID: dose.Catalogid.String}); err != nil {
		return err
	}
	return d.spendOne(dose)
}

// spendOne tira uma unidade da linha: a pilha encolhe, e a última sai da ficha.
func (d *Decision) spendOne(item sqlcgen.CharacterItem) error {
	if item.Quantity > 1 {
		return d.add(ItemQuantitySet{ItemID: item.ID, Quantity: item.Quantity - 1})
	}
	return d.add(ItemRemoved{ItemID: item.ID})
}

// rollGain é o que o item devolve: o dado que a mesa rolou MAIS o bônus fixo do item (a Poção de Curar Ferimentos
// cura 2d8+2, p341). O campo pergunta só o dado e diz o bônus à parte: somado só na média, o +2 sumia sempre que
// alguém digitava a rolagem.
func rollGain(rolled *int64, instant *book.ImmediateGain, isHp bool) (int, bool) {
	if instant == nil {
		return 0, false
	}
	g := instant.MP
	if isHp {
		g = instant.HP
	}
	if g == nil {
		return 0, false
	}
	if rolled != nil {
		return int(*rolled) + g.Bonus, true
	}
	return rollAverage(g.Dice, g.Bonus), true
}

// wantsEffectRow decide se o consumo deixa LINHA de efeito. A linha é duas coisas ao mesmo tempo: o que a ficha
// mostra em "Efeitos ativos" e o MARCADOR de que a porção do dia já foi consumida — é ela que o `UseItem` acha, e é
// ela que o UNIQUE (characterId, catalogId, scope) protege.
//
// Exigir modificadores para criá-la mata a regra da porção diária inteira: há prato de `oncePerDay` sem modificador
// nenhum (a batata valkariana, o prato do aventureiro), e sem a linha não haveria marcador para achar — a mesa
// comeria o mesmo prato a manhã inteira.
func wantsEffectRow(spec *book.Consumable) bool {
	return spec.Scope != "instant" && (spec.OncePerDay || len(spec.Modifiers) > 0)
}

var diceRe = regexp.MustCompile(`^(\d+)d(\d+)$`)

// rollAverage é a média de uma rolagem: NdF vira `floor(N*(F+1)/2)`, um inteiro pelado vale como bônus fixo, e ""
// ou "0" devolvem só o bônus.
func rollAverage(dice string, bonus int) int {
	t := strings.TrimSpace(dice)
	if t == "" || t == "0" {
		return bonus
	}
	if flat, err := strconv.Atoi(t); err == nil {
		return flat + bonus
	}
	m := diceRe.FindStringSubmatch(strings.ToLower(t))
	if m == nil {
		return bonus
	}
	n, _ := strconv.Atoi(m[1])
	f, _ := strconv.Atoi(m[2])
	return (n*(f+1))/2 + bonus
}
