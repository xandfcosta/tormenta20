package sheet

import (
	"context"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// O FUNIL: todo PV e todo PM que mudam de valor passam por aqui.
//
// Com o máximo DERIVADO (ALE-355), nenhum gesto consegue mais decidir sozinho o
// que gravar. Sete sítios computavam o atual novo, e três deles só tinham a
// linha crua do banco em mãos: liam `row.Hpmax`, que deixou de ser verdade no
// instante em que o catálogo virou a autoridade. O funil dá a TODOS o mesmo
// material — o poço derivado — e guarda para si a única escrita.
//
// A divisão: o funil deriva e grava, a REGRA do gesto decide o atual novo. Uma
// poção cura até o teto, uma magia cobra PM, uma noite de descanso soma o que o
// livro manda — e nenhuma delas precisa saber que o que o banco guarda é DANO.

// Pools são os poços de um personagem num instante: o máximo derivado do
// catálogo e o atual, que é o que sobra dele depois do que já foi gasto.
type Pools struct {
	HpMax     int64
	HpCurrent int64
	MpMax     int64
	MpCurrent int64
	// TempMp é a POÇA de PM temporário, e ela é parcela À PARTE do `MpCurrent`
	// — como a reserva de PV temporário, e pela mesma razão: ela pode passar do
	// máximo (p106), e o poço não pode. Ninguém a escreve por aqui: a poça mora
	// nos efeitos ativos, e quem a drena é o `SpendMana`.
	TempMp int64
	// NonLethal é QUANTO do dano acumulado foi não letal (p236). Parcela do
	// dano e não um poço: ver o `engine/nonlethal.go`.
	//
	// A REGRA DO GESTO só a ACRESCENTA — quem bate com arma Piedosa soma aqui.
	// A subtração é do FUNIL, porque ela não depende do gesto: toda cura paga o
	// não letal primeiro, e exigir que cada regra se lembrasse disso seria a
	// mesma decisão escrita em seis lugares.
	NonLethal int64
}

// PoolRule decide o atual novo a partir do poço derivado. É a regra do gesto, e
// o máximo que ela devolver é IGNORADO — quem manda no máximo é o catálogo.
type PoolRule func(Pools) (Pools, error)

// ApplyToPools deriva os poços, deixa a regra do gesto decidir o atual, e grava.
//
// Devolve o poço como ficou, porque quase todo chamador o usa: a cena
// redesenha a barra, a poção responde quanto curou.
//
// Ela carrega a ficha inteira, refeita da linha do tempo, porque o máximo
// depende do agregado — classes, raça, poderes e os atributos já somados pelos
// itens. Não há atalho a partir da linha crua: era justamente esse atalho que
// produzia a segunda verdade.
func ApplyToPools(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs,
	c sqlcgen.Character, rule PoolRule,
) (Pools, error) {
	dto, err := LoadRebuilt(ctx, q, cat, c.ID)
	if err != nil {
		return Pools{}, fmt.Errorf("carregar a ficha %d para mexer nos poços: %w", c.ID, err)
	}
	return ApplyToLoadedPools(ctx, q, &dto, rule)
}

// ApplyToLoadedPools é o MESMO funil para quem já carregou o agregado, e ele
// remenda o DTO junto.
//
// A porta existe porque o gesto de conjurar chega com a ficha inteira em mãos —
// ele precisou dela para saber o custo — e recarregá-la para gravar seria a
// terceira leitura da mesma ficha no mesmo pedido. As duas portas gravam pelo
// mesmo `savePools`, que é o que o guarda `TestEveryVitalWriteGoesThroughTheFunnel`
// prende: o que não pode haver é uma SEGUNDA escrita, não uma segunda entrada.
func ApplyToLoadedPools(
	ctx context.Context, q *sqlcgen.Queries, dto *CharacterDTO, rule PoolRule,
) (Pools, error) {
	var after Pools
	// A regra roda AQUI, e não pelo `Decision.ApplyToPools`: a regra antiga ainda grava no meio (a poça de PV que
	// paga o dano é um fato gravado antes do PV), e passá-la pelo funil da decisão poria, no grafo de chamadas, a
	// gravação dentro de toda decisão de comando, que decide fora da transação.
	err := decideAndRecord(ctx, q, dto.ID, func(d *Decision) (err error) {
		before, err := d.poolsOf(dto)
		if err != nil {
			return err
		}
		ruled, err := rule(before)
		if err != nil {
			after = before
			return err
		}
		after, err = d.settlePools(dto, before, ruled)
		return err
	})
	return after, err
}

// ApplyToPools é o funil sobre a decisão do comando: deriva os poços do agregado `dto`, deixa a regra do gesto
// decidir o atual e decide o dano e as condições que ele pede, sem gravar. O `dto` segue o que ficou.
//
//	pools, err := decision.ApplyToPools(&dto, func(p sheet.Pools) (sheet.Pools, error) { p.HpCurrent -= 3; return p, nil })
func (d *Decision) ApplyToPools(dto *CharacterDTO, rule PoolRule) (Pools, error) {
	before, err := d.poolsOf(dto)
	if err != nil {
		return Pools{}, err
	}
	after, err := rule(before)
	if err != nil {
		return before, err
	}
	return d.settlePools(dto, before, after)
}

// SetHitPoints crava o PV num TOTAL: é uma afirmação sobre o número, e não uma pancada, e por isso não drena os PV
// temporários. Quem bate ou cura passa pelo `ShiftVitals`.
func (d *Decision) SetHitPoints(dto *CharacterDTO, current int64) error {
	_, err := d.ApplyToPools(dto, func(pools Pools) (Pools, error) {
		pools.HpCurrent = current
		return pools, nil
	})
	return err
}

// poolsOf são os poços como estão antes da regra do gesto.
func (d *Decision) poolsOf(dto *CharacterDTO) (Pools, error) {
	nonLethal, err := d.sheet.nonLethal()
	if err != nil {
		return Pools{}, err
	}
	return Pools{
		HpMax: dto.HpMax, HpCurrent: dto.HpCurrent,
		MpMax: dto.MpMax, MpCurrent: dto.MpCurrent,
		TempMp: int64(dto.TempMp()), NonLethal: nonLethal,
	}, nil
}

// settlePools prende o que a regra decidiu e decide o dano e as condições que ele pede.
func (d *Decision) settlePools(dto *CharacterDTO, before, after Pools) (Pools, error) {
	// O máximo da regra é descartado sem aviso de propósito: a alternativa seria
	// recusar quem devolvesse um máximo diferente, e isso convidaria o gesto a
	// tentar. O poço é do catálogo, ponto.
	after.HpMax, after.MpMax = before.HpMax, before.MpMax
	// A POÇA da regra é descartada pela razão do máximo: ela não mora aqui. Quem
	// a muda é o efeito ativo, e deixar um gesto escrevê-la por este caminho
	// daria dois donos para um número só.
	after.TempMp = before.TempMp
	after.HpCurrent = WithinHitPoints(after.HpCurrent, after.HpMax)
	after.MpCurrent = WithinPool(after.MpCurrent, after.MpMax)
	after.NonLethal = nonLethalAfter(before, after)
	dto.HpMax, dto.HpCurrent = after.HpMax, after.HpCurrent
	dto.MpMax, dto.MpCurrent = after.MpMax, after.MpCurrent
	if err := d.savePools(before.NonLethal, after); err != nil {
		return after, err
	}
	return after, d.followTheHitPoints(dto, before.HpCurrent, after.HpCurrent, after.NonLethal)
}

// followTheHitPoints liga e desliga as condições que a mudança de PV pede
// (p236): cair liga Inconsciente e Sangrando, curar estabiliza, chegar a 1
// acorda. QUAIS é decisão do `engine.DyingConditionChange`; aqui só se decide o fato.
//
// Ela mora NO FUNIL porque ele é o único caminho de escrita de vital (o
// `TestEveryVitalWriteGoesThroughTheFunnel` o prende): pancada do mestre, poção,
// descanso e conjuração passam todos aqui, e nenhum escapa das condições.
func (d *Decision) followTheHitPoints(dto *CharacterDTO, before, after, nonLethal int64) error {
	add, drop := engine.DyingConditionChangeWith(before, after, dto.HpMax, nonLethal)
	if len(add) == 0 && len(drop) == 0 {
		return nil
	}
	// Só o que MUDA vai ao funil: pôr a que já está carimbaria a ficha à toa, e a Inconsciente que já
	// estava não é a que entra.
	current := dto.ActiveConditions
	var mark, unmark []string
	for _, c := range add {
		if !slices.Contains(current, c) {
			mark = append(mark, c)
		}
	}
	for _, c := range drop {
		if slices.Contains(current, c) {
			unmark = append(unmark, c)
		}
	}
	if len(mark) == 0 && len(unmark) == 0 {
		return nil
	}
	if err := d.ChangeConditions(mark, unmark); err != nil {
		return fmt.Errorf("decidir as condições que o PV pede: %w", err)
	}
	next := slices.DeleteFunc(slices.Clone(current), func(c string) bool { return slices.Contains(unmark, c) })
	next = append(next, mark...)
	slices.Sort(next)
	dto.ActiveConditions = next
	return nil
}

// FollowMaximumChange é a mesma regra sobre a decisão do comando: `dto` é a ficha de antes e `projected` a ficha
// depois do gesto que a decisão já decidiu.
func (d *Decision) FollowMaximumChange(dto, projected CharacterDTO) error {
	maxAfter, moved, err := maximumAfter(dto, projected)
	if err != nil || !moved {
		return err
	}
	nonLethal, err := d.sheet.nonLethal()
	if err != nil {
		return err
	}
	before := dto.HpCurrent
	dto.HpCurrent = WithinHitPoints(before+maxAfter-dto.HpMax, maxAfter)
	dto.HpMax = maxAfter
	return d.followTheHitPoints(&dto, before, dto.HpCurrent, nonLethal)
}

// maximumAfter é o máximo de PV da ficha `projected`, e se ele difere do da ficha de antes.
func maximumAfter(dto, projected CharacterDTO) (int64, bool, error) {
	if dto.Ruleset == nil {
		return 0, false, nil
	}
	character, err := EngineCharacterFrom(projected)
	if err != nil {
		return 0, false, err
	}
	maxAfter := int64(dto.Ruleset.VitalsForCharacter(character).PvMax)
	return maxAfter, maxAfter != dto.HpMax, nil
}

// Aqui moravam o `RefreshPools` e o `FillPools`, e os dois viraram NADA.
//
// O primeiro regravava os poços sem mexer no gasto — o gesto do passo de
// atributo e do degrau de nível. O segundo enchia os poços de quem nasce. Com o
// máximo derivado e o dano guardado, os dois não têm o que fazer: o teto se move
// sozinho quando o nível ou a Constituição mudam, e um personagem sem linha em
// `character_damage` já está cheio. Eles existiam para manter as quatro colunas
// de espelho, e elas saíram na 00015 (ALE-355).

// WithinPool prende o PM entre zero e o teto, e o `WithinHitPoints` logo abaixo
// prende o PV — o PV desce até o limiar da morte, o PM não (ALE-366). As duas
// são as ÚNICAS grafias da regra.
//
// Eram cinco: duas funções com nome próprio, que saíram com o
// `app/character/vitals.go`, e três `min(max(…))` escritos à mão nos gestos. A
// sexta nasceu na MESMA fatia que escreveu esta frase, num ajudante que não
// existe mais a um arquivo daqui — e é por isso que a contagem deixou de ser
// afirmada por extenso. Quem varre é o `TestNoSecondSpellingOfTheVitalClamp`,
// que não envelhece.
//
// TRÊS regras parecidas ficam de fora, e a semelhança é só de FORMA:
//
//   - o `live.ClampVital` prende a entrada do RASTREADOR, cujo máximo é opcional
//     porque um NPC pode não ter nenhum. Poço de ficha sempre tem teto;
//   - o `BalanceAfterMoneyGesture` do `tibar.go` **não prende: RECUSA**, com a
//     frase que diz quanto a pessoa tem. Um clamp ali gastaria o dinheiro até o
//     fundo em silêncio, em vez de explicar por que não dá;
//   - o `domain/engine` prende teto de BÔNUS DO LIVRO — a Insolência do
//     Bucaneiro é "+Carisma na Defesa, até o nível de Bucaneiro" (p47) —, e ele
//     não pode chamar isto aqui: a direção de import é `sheet → engine`.
func WithinPool(value, ceiling int64) int64 { return min(max(int64(0), value), ceiling) }

// WithinHitPoints é o mesmo, com o piso do PV: ele desce abaixo de zero até o
// limiar da morte (–10 ou menos a metade dos PV totais, p236), e o PM não
// (decisão do dono, ALE-366). O limiar é do motor; o PV no limiar é morto.
//
// @example WithinHitPoints(-40, 30) // -15
func WithinHitPoints(value, ceiling int64) int64 {
	return min(max(engine.DeathThreshold(ceiling), value), ceiling)
}

// savePools decide o que de fato é ESTADO — o quanto se apanhou — e o grava com o fato dele (`DamageSet`), cujas
// mudanças de linha escrevem nas tabelas.
//
// A ausência de linha quer dizer INTACTO (migração 00014), então um personagem
// que volta ao cheio perde o registro em vez de ganhar um par de zeros — é o que
// mantém a tabela do tamanho de quem está machucado.
//
// # Por que ela relê o dano antes de gravar
//
// Para não carimbar quando nada mudou. O `updatedAt` de `characters` É a versão
// da ficha — o `sheetui/view.go` e o `table/stream.go` o servem como tal —,
// então um carimbo sem mudança nenhuma manda a tela inteira se repedir.
//
// A comparação é contra o DANO GRAVADO, e não contra o poço que o funil acabou
// de derivar: derivado contra derivado dá sempre igual, e foi exatamente assim
// que a sincronização de vitais parou de regravar o máximo e congelou a coluna
// de um elfo em 19 quando o poço dele já era 20.
//
// # E o carimbo vem com o fato
//
// Ele vinha de graça no `UPDATE` das quatro colunas de vitais. Elas saíram na
// 00015, e sem o carimbo uma pancada do mestre deixaria de acender a versão: o
// jogador ficaria com o PV de antes na tela, sem erro em lugar nenhum (ALE-355).
// Hoje ele vem do envelope do fato, que a projeção de todo fato da ficha grava.
func (d *Decision) savePools(nonLethalBefore int64, p Pools) error {
	// O dano pode passar do máximo — é o PV negativo —, e o funil já prendeu o
	// atual ao limiar; preso de novo aqui, contra zero, ele voltaria a mentir.
	set := DamageSet{
		HpDamage:  p.HpMax - WithinHitPoints(p.HpCurrent, p.HpMax),
		MpSpent:   WithinPool(p.MpMax-p.MpCurrent, p.MpMax),
		NonLethal: max(p.NonLethal, 0),
	}
	// O dano se lê AQUI, depois da regra, e não junto da parcela não letal de antes: a regra pode ter decidido
	// fato no meio (a poça que paga primeiro esvazia com o fato dela), e a ficha da decisão já o seguiu.
	saved, err := d.sheet.damage()
	if err != nil {
		return err
	}
	if saved.Hpdamage == set.HpDamage && saved.Mpspent == set.MpSpent && nonLethalBefore == set.NonLethal {
		return nil
	}
	return d.add(set)
}

// nonLethalAfter resolve a parcela não letal depois do gesto.
//
// DUAS regras, e a primeira é a da p236: toda CURA paga o não letal primeiro.
// Ela mora aqui e não em cada `PoolRule` porque não depende do gesto — curar é
// curar, venha de poção, descanso ou magia.
//
// A segunda é um TETO: a parcela nunca passa do dano total. Sem ele, curar até
// o PV cheio deixaria um não letal pendurado sobre dano que não existe mais, e
// o `lethalHp` daria PV de brinde ao próximo golpe.
func nonLethalAfter(before, after Pools) int64 {
	if curado := after.HpCurrent - before.HpCurrent; curado > 0 {
		resta, _ := engine.HealingSpends(curado, before.NonLethal, 0)
		return resta
	}
	// O `WithinPool` é o clamp da casa, e usá-lo aqui não é só estilo: um
	// `min(max(…))` escrito à mão é a SEGUNDA GRAFIA de "prenda este vital na
	// faixa dele", e o `TestNoSecondSpellingOfTheVitalClamp` o reprova por
	// nome. A faixa da parcela é 0 até o dano total.
	return WithinPool(after.NonLethal, WithinPool(after.HpMax-after.HpCurrent, after.HpMax))
}

// ManaAvailable é quanto de PM este poço pode pagar agora: o poço mais a poça.
//
// Ver o `ManaOf`, que é a mesma pergunta feita a partir do agregado.
func (p Pools) ManaAvailable() int64 { return p.MpCurrent + p.TempMp }

// ShiftVitals é a pancada, a cura e a correção que a mesa faz pela fila: o PV e o PM andam por uma diferença. O dano
// drena os PV temporários primeiro (p106); a cura e o PM se prendem na faixa pelo funil. `nonLethal` é quanto da perda
// não conta para sangrar nem para morrer (p236), e só se ACRESCENTA: quem o subtrai é o funil, em toda cura.
//
//	pools, err := decision.ShiftVitals(&dto, live.PtrInt64(-8), nil, 0)
func (d *Decision) ShiftVitals(dto *CharacterDTO, hpDelta, mpDelta *int64, nonLethal int64) (Pools, error) {
	return d.ApplyToPools(dto, func(pools Pools) (Pools, error) {
		if hpDelta != nil && *hpDelta < 0 {
			plan, err := d.DrainTempHpAndHit(pools.HpCurrent, int(-*hpDelta))
			if err != nil {
				return pools, err
			}
			pools.HpCurrent = int64(plan.HpCurrent)
		} else if hpDelta != nil {
			pools.HpCurrent += *hpDelta
		}
		if mpDelta != nil {
			pools.MpCurrent += *mpDelta
		}
		pools.NonLethal += max(nonLethal, 0)
		return pools, nil
	})
}
