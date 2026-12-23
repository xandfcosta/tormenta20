package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// ROLAR UM TESTE DE PERÍCIA (p220-221).
//
// O MODIFICADOR NÃO É CALCULADO AQUI: ele é o TOTAL que a ficha computada já
// traz, com treino, atributo, penalidade de armadura e tudo o mais que a
// decomposição mostra. Recalculá-lo seria a segunda definição que o oráculo das
// 18 fichas existe para impedir — e seria a que diverge, porque a da ficha é a
// que alguém olha.

// RollExpertise rola 1d20 + o valor da perícia, cobra o PM dos gastos e põe a conta inteira na faixa da mesa, na
// mesma transação: o PM sai ao rolar (decisão do dono), porque o teste de perícia não tem confirmação do mestre, e
// o número com o bônus já é o que aconteceu.
//
// O D20 É OPCIONAL, e os dois caminhos são de primeira classe (decisão do dono):
// nulo é o servidor rolar, e um valor é o que a mesa rolou no dado de verdade e
// informou. É o mesmo desenho do `combat.Request.D20`, e a razão é que as duas
// mesas existem; a faixa diz qual dos dois foi.
//
//	err := cmds.RollExpertise(ctx, who, 7, "Atletismo", nil, nil)
func (cmds Commands) RollExpertise(
	ctx context.Context, who app.Caller, characterID int64, name string, d20 *int, spends []book.SkillSpendChoice,
) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "rolar o teste de "+name,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			test, pm, err := cmds.rollDie.theExpertise(*dto, name, d20, spends)
			if err != nil {
				return nil, err
			}
			if pm > 0 {
				if _, _, err := d.SpendMana(dto, pm); err != nil {
					return nil, err
				}
			}
			roll := skillTestRoll(*dto, name, test, d20 != nil)
			return func(ctx context.Context) error { return cmds.turn.RecordRollOnTheTablesOf(ctx, characterID, roll) }, nil
		})
}

// theExpertise rola o teste, e devolve a conta e o PM que os gastos pagam.
func (roll dieRoller) theExpertise(
	dto sheet.CharacterDTO, name string, d20 *int, spends []book.SkillSpendChoice,
) (engine.SkillTest, int, error) {
	computed, err := sheet.Compute(dto)
	if err != nil {
		return engine.SkillTest{}, 0, fmt.Errorf("computar a ficha de %s: %w", dto.Name, err)
	}
	modifier, found := expertiseTotalOf(computed, name)
	if !found {
		return engine.SkillTest{}, 0, fmt.Errorf("%s não tem a perícia %q na ficha", dto.Name, name)
	}
	// OS GASTOS são conferidos contra o que a ficha OFERECE para esta perícia
	// (ALE-489): a tela só desenha o que vale, e a fronteira é aqui.
	paid, err := book.PaySkillSpends(SkillSpendOffersFor(dto, computed, name), spends)
	if err != nil {
		return engine.SkillTest{}, 0, err
	}
	// SÓ PARA TREINADOS, sem treino, não se rola (p115) — a não ser que um gasto
	// pago destrave (Eclético, Cultura Exótica). A tela já escondia o botão;
	// recusar aqui é a fronteira.
	if trainedOnly(name) && !isTrained(computed, name) && !paid.Unlocked {
		return engine.SkillTest{}, 0, fmt.Errorf("%s só se rola com treinamento (p115), e %s não é treinado nela",
			name, dto.Name)
	}
	if paid.PM > int(dto.ManaAvailable()) {
		return engine.SkillTest{}, 0, fmt.Errorf("os gastos do teste pedem %d PM, e %s tem %d",
			paid.PM, dto.Name, dto.ManaAvailable())
	}
	rolled, err := roll.d20(d20)
	if err != nil {
		return engine.SkillTest{}, 0, err
	}
	// DOIS d20, VALE O MELHOR (Mestre dos Sussurros, p45). Quem rola na mão
	// rola os dois na mesa e informa o melhor (decisão do dono), então o
	// segundo só sai quando o servidor rola.
	var rolls []int
	if paid.TwoDice && d20 == nil {
		second, err := roll.d20(nil)
		if err != nil {
			return engine.SkillTest{}, 0, err
		}
		rolls = []int{rolled, second}
		rolled = max(rolled, second)
	}
	test, err := engine.ResolveSkillTest(modifier+paid.Bonus, rolled)
	if err != nil {
		return engine.SkillTest{}, 0, err
	}
	test.UsedSkill, test.Rolls = paid.SwapTo, rolls
	for _, part := range paid.Parts {
		spent := engine.SkillTestSpend{Name: part.Name, Bonus: part.Bonus, PM: part.PM}
		// A TROCA não soma um bônus: ela troca a perícia, e a faixa já diz
		// "Diplomacia com Enganação". O número seria a diferença entre as duas,
		// que ninguém na mesa reconhece.
		if part.Kind == book.SpendSwap {
			spent.Bonus = 0
		}
		test.Spends = append(test.Spends, spent)
	}
	return test, paid.PM, nil
}

// skillTestRoll é o teste como a faixa da mesa o mostra. Quem rola é o DONO da ficha — a ficha só aceita gesto
// dele —, e o rolar de novo é só dele (ALE-507).
func skillTestRoll(dto sheet.CharacterDTO, skill string, test engine.SkillTest, byHand bool) live.SkillTestRoll {
	roll := live.SkillTestRoll{
		Who: dto.Name, Skill: skill,
		Roll: test.Roll, Modifier: test.Modifier, Total: test.Total,
		Natural20: test.Natural20, Natural1: test.Natural1,
		ByHand: byHand, UsedSkill: test.UsedSkill, Rolls: test.Rolls,
		CharacterID: dto.ID, ByUserID: dto.OwnerID,
	}
	for _, spent := range test.Spends {
		roll.Spends = append(roll.Spends, live.SkillTestPaid{Name: spent.Name, Bonus: spent.Bonus, PM: spent.PM})
	}
	return roll
}

// isTrained diz se a perícia é treinada na ficha computada.
func isTrained(computed engine.ComputedSheet, name string) bool {
	for _, e := range computed.Expertises {
		if e.Name == name {
			return e.Trained
		}
	}
	return false
}

// d20 devolve o d20: o que veio da mesa, ou um que o servidor rola.
//
// A CONFERÊNCIA do recebido é do `ResolveSkillTest`, e não se repete aqui — uma
// segunda validação do mesmo número é a que fica para trás quando a faixa muda.
func (roll dieRoller) d20(given *int) (int, error) {
	if given != nil {
		return *given, nil
	}
	if roll == nil {
		return 0, fmt.Errorf("este caso de uso foi montado sem dado: não há como rolar")
	}
	return roll(20)
}

// expertiseTotalOf acha o valor da perícia na ficha COMPUTADA, pelo nome que a
// tela mostra.
//
// Pelo NOME e não por um id, porque é o nome que a perícia inventada tem: o
// Ofício que o jogador criou não está em catálogo nenhum, e um id o deixaria de
// fora da única parte do gesto que lhe interessa.
func expertiseTotalOf(computed engine.ComputedSheet, name string) (int, bool) {
	for _, pericia := range computed.Expertises {
		if pericia.Name == name {
			return pericia.Total, true
		}
	}
	return 0, false
}
