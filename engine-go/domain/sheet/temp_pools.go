package sheet

import (
	"fmt"
	"sort"

	"t20engine/infra/db/sqlcgen"
)

// AS POÇAS TEMPORÁRIAS, de PV e de PM: qual esvazia primeiro, e o que sobra da
// poça vazia.
//
// UMA REGRA SÓ PARA OS DOIS VITAIS, e é o livro que os junta na mesma frase:
// *"Certos efeitos fornecem PV ou PM temporários. Eles são somados a seus
// pontos atuais, mesmo que ultrapassem o máximo. Pontos temporários são sempre
// os primeiros a serem gastos. Caso não seja especificado o contrário, pontos
// temporários desaparecem no fim do dia"* (p106). O que muda entre o PV e o PM
// é o ALVO do modificador e o que acontece com o que SOBRA do gasto — e é só
// isso que os dois invólucros no fim do arquivo carregam.
//
// AS POÇAS SOMAM: duas fontes convivem, e o que empilha os valores é o motor —
// os modificadores saem com `bonusType: untyped`, que é o tipo que acumula.
//
// O gasto drena a MAIOR poça primeiro. **A ORDEM não é do livro** — ele só diz
// que os temporários vêm antes, e cala sobre qual poça antes. A maior é
// escolha nossa, e o que ela protege é a poça pequena de cena, que expira
// sozinha.
//
// As poças vivem como modificadores nas linhas de efeito ativo, e a distinção
// que importa é entre poça PURA e MISTA: a pura (só modificadores daquele
// alvo) é APAGADA quando esvazia; a mista fica, zerada, porque os outros
// modificadores dela continuam valendo.
//
// Mora no `sheet` pela mesma razão do `equip.go`: é regra sobre a ficha, lida
// pela cena E pelo hospedeiro.

// Os dois alvos de modificador que fazem poça. Constantes e não literais
// espalhados: o casamento é por TEXTO, e um `"tempMP"` digitado assim não
// estoura — ele só não acha poça nenhuma.
const (
	TempHpTarget = "tempHp"
	TempMpTarget = "tempMp"
)

// As chaves das poças feitas à mão, na ficha. Cada vital tem a dele: elas nunca coincidem
// com uma poça de poder ou magia, que têm a chave do catálogo.
const (
	HandmadeTempHpID = "manual.temp-hp"
	HandmadeTempMpID = "manual.temp-mp"
)

// TempPool é uma poça de um dos dois vitais.
type TempPool struct {
	EffectID  int64
	CatalogID string
	Scope     string
	Amount    int
	Pure      bool
	Mods      []StoredModifier
}

// DamageDrain é uma poça drenada pelo dano, e quanto saiu dela.
type DamageDrain struct {
	EffectID  int64 `json:"effectId"`
	NewAmount int   `json:"newAmount"`
	Removed   bool  `json:"removed"`
}

// DamagePlan é o que o dano FAZ: quanto cada poça perde e quanto sobra no PV.
//
// Ele é exportado porque quem APLICA é o hospedeiro — a conta é regra e mora
// aqui, a escrita no banco é dele.
type DamagePlan struct {
	Drained         []DamageDrain
	Updates         []EffectModifierWrite
	DeleteIDs       []int64
	HpCurrent       int
	TempHpRemaining int
}

// EffectModifierWrite é uma reescrita de modificador que o hospedeiro aplica.
type EffectModifierWrite struct {
	EffectID  int64
	Modifiers []StoredModifier
}

// ParseTempPools lê as poças de UM alvo nas linhas de efeito ativo.
//
// Ela guarda os modificadores da linha inteiros, e não só o da poça: uma
// reescrita depois precisa devolver todos eles.
func ParseTempPools(target string, rows []sqlcgen.ListActiveEffectsByCharacterRow) []TempPool {
	pools := []TempPool{}
	for _, row := range rows {
		mods := StoredModifiersOf(row.Modifiers)
		amount, pure, ok := poolOf(target, mods)
		if !ok {
			continue
		}
		pools = append(pools, TempPool{
			EffectID: row.ID, CatalogID: row.Catalogid, Scope: row.Scope,
			Amount: amount, Pure: pure, Mods: mods,
		})
	}
	return pools
}

// poolOf lê UMA linha de efeito: quanto daquele vital ela carrega, e se ela é
// PURA.
//
// `ok` falso quer dizer "esta linha não é uma poça": nenhum modificador do
// alvo, ou um valor que não é positivo. Os dois são o mesmo caso para quem
// chama — não há poça —, e distingui-los daria dois ramos para uma decisão só.
//
// O PRIMEIRO modificador do alvo é o que vale. Uma linha com dois seria o
// catálogo dizendo duas coisas sobre a mesma poça, e somá-los inventaria um
// número que nenhuma fonte prometeu.
func poolOf(target string, mods []StoredModifier) (amount int, pure, ok bool) {
	found := false
	pure = true
	for _, m := range mods {
		if m.Target.K == target {
			if !found {
				amount, found = m.Amount, true
			}
			continue
		}
		pure = false
	}
	if !found || amount <= 0 {
		return 0, false, false
	}
	return amount, pure, true
}

// TempPoolAmount é quanto daquele vital uma linha de efeito carrega, ou zero
// quando ela não é poça.
func TempPoolAmount(target string, mods []StoredModifier) int {
	amount, _, _ := poolOf(target, mods)
	return amount
}

// TempTotal é quanto de um vital temporário um personagem tem, somando as
// linhas de efeito dele.
//
// SOMAR é a regra do livro: *"Certos efeitos fornecem PV ou PM temporários.
// Eles são somados a seus pontos atuais, mesmo que ultrapassem o máximo"*
// (**p106**). Duas fontes convivem — foi a ALE-347 que tirou daqui um
// "vale-o-maior" que o livro não tem.
//
// Ela recebe os MODIFICADORES de cada linha, e não as linhas, porque os dois
// chamadores têm formas diferentes na mão: a ficha lê o agregado já montado
// (`[]EffectDTO`) e a Mesa lê uma consulta de várias fichas de uma vez.
func TempTotal(target string, lines [][]StoredModifier) int {
	total := 0
	for _, mods := range lines {
		total += TempPoolAmount(target, mods)
	}
	return total
}

// DrainPlan é o que um gasto faz com as POÇAS, e nada sobre o vital.
//
// Ele para antes do vital de propósito: o que sobra do gasto significa coisas
// diferentes no PV e no PM — lá ele desce abaixo de zero até o limiar da morte,
// aqui ele é recusado antes de chegar. Um plano só que decidisse os dois teria
// de conhecer as duas regras.
type DrainPlan struct {
	Drained   []DamageDrain
	Updates   []EffectModifierWrite
	DeleteIDs []int64
	// Remaining é o que ficou nas poças depois do gasto.
	Remaining int
	// Left é o que o gasto NÃO conseguiu tirar das poças, e vai para o vital.
	Left int
}

// PlanDrain tira `amount` das poças daquele alvo, a maior primeiro.
func PlanDrain(target string, pools []TempPool, amount int) DrainPlan {
	plan := DrainPlan{Drained: []DamageDrain{}, Left: amount}
	sort.SliceStable(pools, func(i, j int) bool { return pools[i].Amount > pools[j].Amount })
	for _, pool := range pools {
		drained := min(plan.Left, pool.Amount)
		plan.Left -= drained
		newAmount := pool.Amount - drained
		plan.Remaining += newAmount
		if newAmount == pool.Amount {
			continue // intocada — não entra no delta
		}
		removed := newAmount == 0 && pool.Pure
		plan.Drained = append(plan.Drained, DamageDrain{EffectID: pool.EffectID, NewAmount: newAmount, Removed: removed})
		if removed {
			plan.DeleteIDs = append(plan.DeleteIDs, pool.EffectID)
			continue
		}
		plan.Updates = append(plan.Updates,
			EffectModifierWrite{pool.EffectID, withTempAmount(target, pool.Mods, newAmount)})
	}
	return plan
}

// ── os dois invólucros: o que muda é o que o SOBRANTE faz ───────────────────

// ParseTempHpPools lê as poças de PV das linhas de efeito ativo.
func ParseTempHpPools(rows []sqlcgen.ListActiveEffectsByCharacterRow) []TempPool {
	return ParseTempPools(TempHpTarget, rows)
}

// ParseTempMpPools lê as poças de PM das linhas de efeito ativo.
func ParseTempMpPools(rows []sqlcgen.ListActiveEffectsByCharacterRow) []TempPool {
	return ParseTempPools(TempMpTarget, rows)
}

// TempHpTotal é quanto de PV temporário um personagem tem.
func TempHpTotal(lines [][]StoredModifier) int { return TempTotal(TempHpTarget, lines) }

// TempMpTotal é quanto de PM temporário um personagem tem.
func TempMpTotal(lines [][]StoredModifier) int { return TempTotal(TempMpTarget, lines) }

// PlanDamage drena as poças de PV e derrama o resto no PV.
func PlanDamage(pools []TempPool, hpCurrent, amount int) DamagePlan {
	drain := PlanDrain(TempHpTarget, pools, amount)
	return DamagePlan{
		Drained: drain.Drained, Updates: drain.Updates, DeleteIDs: drain.DeleteIDs,
		// SEM PISO aqui: o PV desce abaixo de zero até o limiar da morte (p236),
		// e quem prende é o funil (`WithinHitPoints`). Um piso a mais neste passo
		// foi a terceira grafia do "piso zero", e o guarda de grafia única não a
		// via porque ela não tinha a forma `min(max(…))` (ALE-366).
		HpCurrent: hpCurrent - drain.Left, TempHpRemaining: drain.Remaining,
	}
}

// SpendPlan é o gasto de PM depois de a poça temporária pagar a parte dela.
type SpendPlan struct {
	Drained   []DamageDrain
	Updates   []EffectModifierWrite
	DeleteIDs []int64
	// MpCurrent é o poço de verdade depois do gasto, e ele NÃO desce abaixo de
	// zero: PM que falta é gesto recusado, e a recusa é de quem chama. Um poço
	// negativo gravado desenharia uma barra para trás.
	MpCurrent       int
	TempMpRemaining int
}

// PlanSpend gasta a poça temporária ANTES do poço — *"pontos temporários são
// sempre os primeiros a serem gastos"* (p106).
func PlanSpend(pools []TempPool, mpCurrent, amount int) SpendPlan {
	drain := PlanDrain(TempMpTarget, pools, amount)
	return SpendPlan{
		Drained: drain.Drained, Updates: drain.Updates, DeleteIDs: drain.DeleteIDs,
		MpCurrent: max(0, mpCurrent-drain.Left), TempMpRemaining: drain.Remaining,
	}
}

// withTempAmount reescreve o valor do modificador daquele alvo e recodifica a
// linha, com todos os outros modificadores e campos dela.
func withTempAmount(target string, mods []StoredModifier, amount int) []StoredModifier {
	for i := range mods {
		if mods[i].Target.K == target {
			mods[i].Amount = amount
		}
	}
	return mods
}

// ── o MANA DISPONÍVEL, que é a pergunta de quem vai pagar ───────────────────

// ManaOf é quanto de PM um personagem pode gastar AGORA: o poço mais a poça.
//
// Ela existe porque *"pontos temporários são sempre os primeiros a serem
// gastos"* (p106) tem duas metades, e a segunda é fácil de esquecer: se o
// gasto drena a poça primeiro, então a poça também CONTA para decidir se o
// gasto cabe. Sem isso, o bardo com 0 PM no poço e 4 na poça seria recusado ao
// conjurar — a poça existiria só para ser ignorada.
//
// Ela recebe os modificadores de cada linha pelo mesmo motivo do `TempTotal`.
func ManaOf(mpCurrent int64, lines [][]StoredModifier) int64 {
	return mpCurrent + int64(TempMpTotal(lines))
}

// ModifierListsOf são os modificadores de cada efeito em curso.
func ModifierListsOf(effects []EffectDTO) [][]StoredModifier {
	lines := make([][]StoredModifier, 0, len(effects))
	for _, e := range effects {
		lines = append(lines, e.Modifiers)
	}
	return lines
}

// ManaAvailable é o mana que ESTA ficha pode gastar agora.
func (c CharacterDTO) ManaAvailable() int64 {
	return ManaOf(c.MpCurrent, ModifierListsOf(c.ActiveEffects))
}

// TempMp é a poça de PM desta ficha, para quem precisa dela separada do poço —
// a tela, que mostra as duas parcelas.
func (c CharacterDTO) TempMp() int {
	return TempMpTotal(ModifierListsOf(c.ActiveEffects))
}

// TouchTempPool soma à poça feita à mão do alvo (`TempHpTarget` ou `TempMpTarget`), ou tira das poças dele, sobre a
// decisão do comando.
//
// Somar não reescreve a poça de um poder ou magia, que tem duração própria, e a feita à mão dura até o fim do dia,
// o padrão do livro (p106). Tirar segue a ordem do gasto, a maior primeiro, e prende no zero: o que sobra não sai do
// poço, porque o gesto é sobre o temporário.
func (d *Decision) TouchTempPool(target, handmadeID string, step int) error {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return fmt.Errorf("ler as poças da ficha %d: %w", d.CharacterID(), err)
	}
	pools := ParseTempPools(target, effects)
	if step < 0 {
		plan := PlanDrain(target, pools, -step)
		return d.drain(plan.Updates, plan.DeleteIDs)
	}
	amount := step
	for _, pool := range pools {
		if pool.CatalogID == handmadeID {
			amount += pool.Amount
		}
	}
	return d.ApplyEffect(EffectLine{
		Source: "rule", CatalogID: handmadeID, Scope: "day", Modifiers: TempPoolColumn(target, amount, ""),
	})
}
