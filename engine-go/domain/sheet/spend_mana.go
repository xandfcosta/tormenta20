package sheet

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// O GASTO DE PM, com a poça temporária na frente.
//
//	"Pontos temporários são sempre os primeiros a serem gastos." (p106)
//
// ELE É UM FUNIL, e é essa a razão de existir em vez de cada gesto drenar por
// conta: são TRÊS que cobram PM — ativar um poder, conjurar e sustentar no giro
// da vez — e a regra escrita três vezes é a que a próxima correção acerta em
// duas. O ±PM dos botões NÃO passa por aqui de propósito: ele é CORREÇÃO e não
// gasto, e mexe no poço de verdade (decisão do dono).

// SpendMana cobra `amount` de PM da ficha, drenando a poça temporária primeiro.
//
// A ORDEM DAS DUAS ESCRITAS é a poça antes do poço. As duas acontecem dentro da
// transação do gesto, então o par é atômico para quem chama de lá; a ordem só
// decide qual metade sobrevive a um estrago fora dela, e perder pontos que iam
// expirar sozinhos é mais barato que perder PM do poço.
//
// AMOUNT NÃO POSITIVO não cobra nada e não é erro: o gesto de custo zero existe
// (o truque, a postura gratuita), e recusá-lo aqui obrigaria cada chamador a um
// `if` antes. Ele ainda ATRAVESSA o funil, porque quem chama espelha o poço de
// volta e precisa do número mesmo quando nada mudou.
func SpendMana(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs,
	row sqlcgen.Character, amount int,
) (Pools, error) {
	pools, _, err := SpendManaKeepingReceipt(ctx, q, cat, row, amount)
	return pools, err
}

// SpendManaKeepingReceipt é o mesmo gasto, para quem pode ter de desfazê-lo
// (`GiveManaBack`).
//
//	pools, receipt, err := sheet.SpendManaKeepingReceipt(ctx, q, catalogs, row, 2)
func SpendManaKeepingReceipt(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs,
	row sqlcgen.Character, amount int,
) (Pools, PoolReceipt, error) {
	dto, err := LoadRebuilt(ctx, q, cat, row.ID)
	if err != nil {
		return Pools{}, PoolReceipt{}, fmt.Errorf("carregar a ficha %d para cobrar PM: %w", row.ID, err)
	}
	var pools Pools
	var receipt PoolReceipt
	err = decideAndRecord(ctx, q, row.ID, func(d *Decision) (err error) {
		pools, receipt, err = d.SpendMana(&dto, amount)
		return err
	})
	return pools, receipt, err
}

// SpendMana é o gasto sobre a decisão do comando: decide o poço e a poça drenada, sem gravar, e deixa o `dto` em
// dia com as duas. A poça que sobra volta no `TempMp` do poço.
func (d *Decision) SpendMana(dto *CharacterDTO, amount int) (Pools, PoolReceipt, error) {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return Pools{}, PoolReceipt{}, fmt.Errorf("ler as poças de PM da ficha %d: %w", dto.ID, err)
	}
	var plan SpendPlan
	var receipt PoolReceipt
	pools, err := d.ApplyToPools(dto, func(pools Pools) (Pools, error) {
		if amount <= 0 {
			return pools, nil
		}
		plan = PlanSpend(ParseTempMpPools(effects), int(pools.MpCurrent), amount)
		receipt = receiptOf(TempMpTarget, effects, plan.Drained, int(pools.MpCurrent)-plan.MpCurrent)
		pools.MpCurrent = int64(plan.MpCurrent)
		return pools, nil
	})
	if err != nil {
		return pools, receipt, fmt.Errorf("cobrar %d PM da ficha %d: %w", amount, dto.ID, err)
	}
	pools.TempMp = int64(plan.TempMpRemaining)
	if err := d.drain(plan.Updates, plan.DeleteIDs); err != nil {
		return pools, receipt, err
	}
	// O AGREGADO EM MÃOS FICA EM DIA: quem decidiu por aqui continua usando o
	// `dto` depois, e uma poça drenada que o `dto` ainda mostra cheia é a
	// segunda verdade que este funil existe para não ter.
	dto.ActiveEffects = effectsAfterDrain(dto.ActiveEffects, plan.Updates, plan.DeleteIDs)
	return pools, receipt, nil
}

// SpendLoadedMana é o MESMO funil para quem já tem o agregado na mão.
//
// Existe pela razão do `ApplyToLoadedPools`, que ela usa: o gesto de conjurar
// precisou da ficha inteira para saber o custo, e recarregá-la para cobrar
// seria a terceira leitura da mesma ficha no mesmo pedido.
func SpendLoadedMana(
	ctx context.Context, q *sqlcgen.Queries, dto *CharacterDTO, amount int,
) error {
	if amount <= 0 {
		return nil
	}
	return decideAndRecord(ctx, q, dto.ID, func(d *Decision) error {
		_, _, err := d.SpendMana(dto, amount)
		return err
	})
}

// DrainTempHpAndHit roda a ordem do livro — os poços temporários primeiro, o
// maior antes — e devolve o PV que sobra nos reais, já gravadas as drenagens.
//
// O PV com que ela decide é o DERIVADO, que chega pelo funil: com a coluna crua,
// um personagem cujo máximo mudou por catálogo apanharia a partir do PV de
// ontem.
func DrainTempHpAndHit(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, hpCurrent int64, amount int,
) (DamagePlan, error) {
	var plan DamagePlan
	err := decideAndRecord(ctx, q, characterID, func(d *Decision) (err error) {
		plan, err = d.DrainTempHpAndHit(hpCurrent, amount)
		return err
	})
	return plan, err
}

// DrainTempHpAndHit é a mesma ordem sobre a decisão do comando: decide as drenagens, sem gravar.
func (d *Decision) DrainTempHpAndHit(hpCurrent int64, amount int) (DamagePlan, error) {
	effects, err := d.sheet.ActiveEffects()
	if err != nil {
		return DamagePlan{}, err
	}
	plan := PlanDamage(ParseTempHpPools(effects), int(hpCurrent), amount)
	// O LAÇO DE ESCREVER É DO DOMÍNIO: o dano de PV e o gasto de PM produzem o
	// mesmo par de listas, e uma segunda cópia dele divergiria no dia em que
	// uma das duas ganhasse um passo.
	return plan, d.drain(plan.Updates, plan.DeleteIDs)
}

// WriteDrain grava o que um plano fez com as poças — as reescritas e as que esvaziaram — com o fato delas
// (`TempPoolsDrained`), cujas mudanças de linha escrevem nas tabelas.
//
// UM lugar para os dois vitais: o dano de PV e o gasto de PM produzem o mesmo
// par de listas, e a segunda cópia do laço divergiria no dia em que uma delas
// ganhasse um passo.
func WriteDrain(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, updates []EffectModifierWrite, deleteIDs []int64,
) error {
	if len(updates) == 0 && len(deleteIDs) == 0 {
		return nil
	}
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.drain(updates, deleteIDs) })
}

// drain é o fato do `WriteDrain` sobre a decisão do comando.
func (d *Decision) drain(updates []EffectModifierWrite, deleteIDs []int64) error {
	if len(updates) == 0 && len(deleteIDs) == 0 {
		return nil
	}
	drained := TempPoolsDrained{Emptied: deleteIDs}
	for _, u := range updates {
		drained.Rewritten = append(drained.Rewritten, RewrittenPool{EffectID: u.EffectID, Modifiers: StoredModifiersJSON(u.Modifiers)})
	}
	return d.add(drained)
}

// effectsAfterDrain devolve a lista de efeitos do agregado como ela ficou.
func effectsAfterDrain(
	effects []EffectDTO, updates []EffectModifierWrite, deleteIDs []int64,
) []EffectDTO {
	rewritten := make(map[int64][]StoredModifier, len(updates))
	for _, u := range updates {
		rewritten[u.EffectID] = u.Modifiers
	}
	gone := make(map[int64]bool, len(deleteIDs))
	for _, id := range deleteIDs {
		gone[id] = true
	}
	out := make([]EffectDTO, 0, len(effects))
	for _, e := range effects {
		if gone[e.ID] {
			continue
		}
		if mods, found := rewritten[e.ID]; found {
			e.Modifiers = mods
		}
		out = append(out, e)
	}
	return out
}
