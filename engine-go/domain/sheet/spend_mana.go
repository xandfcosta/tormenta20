package sheet

import (
	"context"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/infra/db/dbvalue"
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
	effects, err := q.ListActiveEffectsByCharacter(ctx, row.ID)
	if err != nil {
		return Pools{}, PoolReceipt{}, fmt.Errorf("ler as poças de PM da ficha %d: %w", row.ID, err)
	}
	var plan SpendPlan
	var receipt PoolReceipt
	pools, err := ApplyToPools(ctx, q, cat, row, func(pools Pools) (Pools, error) {
		if amount <= 0 {
			return pools, nil
		}
		plan = PlanSpend(ParseTempMpPools(effects), int(pools.MpCurrent), amount)
		receipt = receiptOf(TempMpTarget, effects, plan.Drained, int(pools.MpCurrent)-plan.MpCurrent)
		pools.MpCurrent = int64(plan.MpCurrent)
		return pools, nil
	})
	if err != nil {
		return pools, receipt, fmt.Errorf("cobrar %d PM da ficha %d: %w", amount, row.ID, err)
	}
	pools.TempMp = int64(plan.TempMpRemaining)
	return pools, receipt, WriteDrain(ctx, q, row.ID, plan.Updates, plan.DeleteIDs)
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
	effects, err := q.ListActiveEffectsByCharacter(ctx, dto.ID)
	if err != nil {
		return fmt.Errorf("ler as poças de PM da ficha %d: %w", dto.ID, err)
	}
	var plan SpendPlan
	if _, err := ApplyToLoadedPools(ctx, q, dto, func(pools Pools) (Pools, error) {
		plan = PlanSpend(ParseTempMpPools(effects), int(pools.MpCurrent), amount)
		pools.MpCurrent = int64(plan.MpCurrent)
		return pools, nil
	}); err != nil {
		return fmt.Errorf("cobrar %d PM da ficha %d: %w", amount, dto.ID, err)
	}
	if err := WriteDrain(ctx, q, dto.ID, plan.Updates, plan.DeleteIDs); err != nil {
		return err
	}
	// O AGREGADO EM MÃOS FICA EM DIA: quem chamou por aqui continua usando o
	// `dto` depois, e uma poça drenada que o `dto` ainda mostra cheia é a
	// segunda verdade que este funil existe para não ter.
	dto.ActiveEffects = effectsAfterDrain(dto.ActiveEffects, plan.Updates, plan.DeleteIDs)
	return nil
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
	effects, err := q.ListActiveEffectsByCharacter(ctx, characterID)
	if err != nil {
		return DamagePlan{}, err
	}
	plan := PlanDamage(ParseTempHpPools(effects), int(hpCurrent), amount)
	// O LAÇO DE ESCREVER É DO DOMÍNIO: o dano de PV e o gasto de PM produzem o
	// mesmo par de listas, e uma segunda cópia dele divergiria no dia em que
	// uma das duas ganhasse um passo.
	return plan, WriteDrain(ctx, q, characterID, plan.Updates, plan.DeleteIDs)
}

// WriteDrain grava o que um plano fez com as poças — as reescritas e as que esvaziaram — com o fato delas
// (`TempPoolsDrained`); quem escreve nas tabelas é a projeção (`writeDrain`).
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
	drained := TempPoolsDrained{Emptied: deleteIDs, At: dbvalue.NowISO()}
	for _, u := range updates {
		drained.Rewritten = append(drained.Rewritten, RewrittenPool{EffectID: u.EffectID, Modifiers: StoredModifiersJSON(u.Modifiers)})
	}
	return recordCharacterFacts(ctx, q, characterID, drained)
}

// writeDrain é a projeção do `TempPoolsDrained`.
func writeDrain(ctx context.Context, q *sqlcgen.Queries, drained TempPoolsDrained) error {
	for _, pool := range drained.Rewritten {
		if err := q.UpdateEffectModifiers(ctx, sqlcgen.UpdateEffectModifiersParams{
			Modifiers: pool.Modifiers, ID: pool.EffectID,
		}); err != nil {
			return fmt.Errorf("reescrever a poça do efeito %d: %w", pool.EffectID, err)
		}
	}
	for _, id := range drained.Emptied {
		if err := q.DeleteEffectByID(ctx, id); err != nil {
			return fmt.Errorf("apagar a poça vazia do efeito %d: %w", id, err)
		}
	}
	return nil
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
