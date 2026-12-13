package character

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// ErrDailyPortion é a recusa da porção diária, RECONHECÍVEL em vez de texto. Quem
// a decide é o UNIQUE (characterId, catalogId, scope) do efeito ativo: o marcador
// do dia colide no meio da transação, e ela volta inteira. Houve uma segunda porta,
// que varria os efeitos da ficha antes da transação; ela só recusava junto com o
// UNIQUE, em todo estado que o app produz, e saiu por não ter o que provar.
var ErrDailyPortion = errors.New("apenas uma porção por dia")

// ConsumedItem é o que um consumo MUDOU: o item, o efeito que ela deixou e os
// poços depois dela.
type ConsumedItem struct {
	Name      string
	ItemID    int64
	Quantity  int64
	Removed   bool
	Effect    *sheet.EffectDTO
	HpCurrent int64
	MpCurrent int64
}

// Consume é o consumo INTEIRO: a rolagem imediata presa no máximo, a linha de
// efeito de cena ou dia, e a baixa do item — tudo numa transação.
//
// Ela tem dois chamadores, e é por isso que mora aqui: a Mochila da ficha e o
// gerador da seed. Reescrita numa delas, daria DUAS respostas para "posso beber
// esta poção?". É a mesma razão do `Cast`.
//
// A TRANSAÇÃO é o caso inteiro desta fatia: três escritas — o efeito, o item e
// os poços — que ou acontecem juntas ou não acontecem. Consumo gravado pela metade é uma
// poção que sumiu do inventário sem curar ninguém.
func (p Plays) Consume(
	ctx context.Context, row sqlcgen.Character, itemID int64, hpRolled, mpRolled *int64,
) (ConsumedItem, error) {
	dto, err := sheet.Load(ctx, p.queries, p.catalogs, row)
	if err != nil {
		return ConsumedItem{}, err
	}
	item := findItemDTO(dto.Items, itemID)
	if item == nil {
		return ConsumedItem{}, fmt.Errorf("o item %d não está nesta ficha", itemID)
	}
	if item.CatalogID == nil {
		return ConsumedItem{}, fmt.Errorf("%q é um item custom e não tem o que usar", item.Name)
	}
	cat := book.ItemByID(*item.CatalogID)
	if cat == nil || cat.Consumable == nil {
		return ConsumedItem{}, fmt.Errorf("%q não é um consumível", item.Name)
	}
	if item.Quantity < 1 {
		return ConsumedItem{}, fmt.Errorf("não sobrou nenhum uso de %q", item.Name)
	}
	if sheet.DoseEffectOf(cat.ID) != nil {
		return ConsumedItem{}, fmt.Errorf("%s só se usa carregando uma arma com %s; para gastar de outro jeito, remova da mochila",
			cat.Name, sheet.AlchemicalInjectionName)
	}
	spec := cat.Consumable

	hpGain, hasHp := rollGain(hpRolled, spec.Instant, true)
	mpGain, hasMp := rollGain(mpRolled, spec.Instant, false)
	if hasHp && sheet.IsMundaneCure(cat.ID) {
		// A CURA MUNDANA soma o que a ficha dá a ela (o Médico de Campo, p89). Sem a ficha calculada
		// a cura sairia sem a soma, e calada: recusa em vez de curar menos. Só ela calcula a ficha: a
		// poção cura como sempre curou, sem recusa nova.
		computed, err := sheet.Compute(dto)
		if err != nil {
			return ConsumedItem{}, fmt.Errorf("calcular a ficha para a cura de %q: %w", cat.Name, err)
		}
		bonus, _ := sheet.MundaneCureBonus(cat.ID, computed)
		hpGain += bonus
	}

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return ConsumedItem{}, fmt.Errorf("abrir a transação do consumo de %q: %w", cat.Name, err)
	}
	defer func() { _ = tx.Rollback() }()
	q := p.queries.WithTx(tx)
	now := dbvalue.NowISO()

	var effect *sheet.EffectDTO
	if wantsEffectRow(spec) {
		modifiers, err := effectModifiers(spec)
		if err != nil {
			return ConsumedItem{}, fmt.Errorf("os modificadores de %q não se serializam: %w", cat.Name, err)
		}
		eff, err := q.CreateActiveEffect(ctx, sqlcgen.CreateActiveEffectParams{
			Characterid: row.ID, Catalogid: cat.ID, Scope: spec.Scope,
			Modifiers: modifiers, Createdat: now,
		})
		if db.IsUniqueViolation(err) {
			return ConsumedItem{Name: cat.Name}, ErrDailyPortion
		}
		if err != nil {
			return ConsumedItem{}, fmt.Errorf("gravar o efeito de %q: %w", cat.Name, err)
		}
		effect = &sheet.EffectDTO{
			ID: eff.ID, CatalogID: eff.Catalogid, Scope: eff.Scope,
			Modifiers: sheet.StoredModifiersOf(eff.Modifiers), CreatedAt: eff.Createdat,
		}
	}

	removed := false
	newQty := item.Quantity - 1
	if item.Quantity > 1 {
		if err := q.SetItemQuantity(ctx, sqlcgen.SetItemQuantityParams{Quantity: newQty, ID: itemID}); err != nil {
			return ConsumedItem{}, fmt.Errorf("dar baixa em uma unidade de %q: %w", cat.Name, err)
		}
	} else {
		if err := q.DeleteItem(ctx, itemID); err != nil {
			return ConsumedItem{}, fmt.Errorf("tirar %q da mochila: %w", cat.Name, err)
		}
		removed, newQty = true, 0
	}

	// O poço tem de sair do funil mesmo quando o item não cura nada: ele é o que
	// a cena redesenha, e devolver a coluna crua aqui traria o número velho.
	pools, err := sheet.ApplyToPools(ctx, q, p.catalogs, row,
		func(poolMap sheet.Pools) (sheet.Pools, error) {
			if hasHp {
				poolMap.HpCurrent += int64(hpGain)
			}
			if hasMp {
				poolMap.MpCurrent += int64(mpGain)
			}
			return poolMap, nil
		})
	if err != nil {
		return ConsumedItem{}, fmt.Errorf("gravar os poços da ficha %d: %w", row.ID, err)
	}
	hpCurrent, mpCurrent := pools.HpCurrent, pools.MpCurrent
	if err := tx.Commit(); err != nil {
		return ConsumedItem{}, fmt.Errorf("fechar a transação do consumo de %q: %w", cat.Name, err)
	}
	return ConsumedItem{
		Name: cat.Name, ItemID: itemID, Quantity: newQty, Removed: removed,
		Effect: effect, HpCurrent: hpCurrent, MpCurrent: mpCurrent,
	}, nil
}

func findItemDTO(items []sheet.ItemDTO, itemID int64) *sheet.ItemDTO {
	for i := range items {
		if items[i].ID == itemID {
			return &items[i]
		}
	}
	return nil
}

// rollGain é o que o item devolve: o dado que a mesa rolou MAIS o bônus fixo do item (a Poção de
// Curar Ferimentos cura 2d8+2, p341). O campo pergunta só o dado e diz o bônus à parte: somado só na
// média, o +2 sumia sempre que alguém digitava a rolagem.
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

// wantsEffectRow decide se o consumo deixa LINHA de efeito. A linha é duas coisas
// ao mesmo tempo: o que a ficha mostra em "Efeitos ativos" e o MARCADOR de que
// a porção do dia já foi consumida — é ela que o `OncePerDay` lá em cima
// procura, e é ela que o UNIQUE (characterId, catalogId, scope) protege.
//
// Exigir modificadores para criá-la mata a regra da porção diária inteira: há
// prato de `oncePerDay` sem modificador nenhum (a batata valkariana, o prato do
// aventureiro), e sem a linha não haveria marcador para achar — a mesa comeria o
// mesmo prato a manhã inteira.
func wantsEffectRow(spec *book.Consumable) bool {
	return spec.Scope != "instant" && (spec.OncePerDay || len(spec.Modifiers) > 0)
}

// effectModifiers é o que a linha do efeito grava. A coluna é NOT NULL e a ficha
// faz JSON.parse nela: o marcador sem modificador guarda "[]" e não "".
func effectModifiers(spec *book.Consumable) (string, error) {
	if len(spec.Modifiers) == 0 {
		return "[]", nil
	}
	modifiers, err := json.Marshal(spec.Modifiers)
	return string(modifiers), err
}

var diceRe = regexp.MustCompile(`^(\d+)d(\d+)$`)

// rollAverage é a média de uma rolagem: NdF vira `floor(N*(F+1)/2)`, um
// inteiro pelado vale como bônus fixo, e "" ou "0" devolvem só o bônus.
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
