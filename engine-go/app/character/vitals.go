package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/sheet"
)

// O TOQUE NOS VITAIS: a correção do número, o gasto e os temporários do PV e do PM.

// TouchVital move PV ou PM em um passo, PRENDENDO entre zero e o máximo.
//
// PRENDER e não recusar: o gesto é uma correção do número, e uma recusa faria o mestre clicar de um em um para
// chegar no mesmo lugar. Por isso ele não toca na poça temporária: quem paga com ela é o `SpendVital`. O TETO é o
// máximo do personagem, porque curar além dele não é PV temporário. Quem prende é o funil, para os dois vitais e
// para todos os gestos — aqui só se diz QUAL vital anda e quanto.
//
//	err := commands.TouchVital(ctx, who, 7, "pv", -1)
func (cmds Commands) TouchVital(ctx context.Context, who app.Caller, characterID int64, which string, step int) error {
	return cmds.decideOnSheet(ctx, who, characterID, "mexer no "+which,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if which != "pv" && which != "pm" {
				return fmt.Errorf("vital %q não existe: são 'pv' e 'pm'", which)
			}
			_, err := decision.ApplyToPools(dto, func(pools sheet.Pools) (sheet.Pools, error) {
				if which == "pv" {
					pools.HpCurrent += int64(step)
				} else {
					pools.MpCurrent += int64(step)
				}
				return pools, nil
			})
			return err
		})
}

// SpendVital é o "Dano" e o "Gastar" do diálogo: um gasto de verdade, que a poça temporária paga primeiro (p106). O
// `TouchVital` é a correção do número, e não passa por ela.
func (cmds Commands) SpendVital(ctx context.Context, who app.Caller, characterID int64, which string, amount int) error {
	return cmds.decideOnSheet(ctx, who, characterID, "gastar "+which,
		func(decision *sheet.Decision, dto *sheet.CharacterDTO) error {
			if amount < 0 {
				return fmt.Errorf("o gasto é um valor positivo, e veio %d", amount)
			}
			switch which {
			case "pv":
				return damagesHitPoints(decision, dto, amount)
			case "pm":
				_, _, err := decision.SpendMana(dto, amount)
				return err
			}
			return fmt.Errorf("vital %q não existe: são 'pv' e 'pm'", which)
		})
}

// TouchTempVital soma à poça feita à mão, ou tira das poças do vital (`sheet.Decision.TouchTempPool`). O sinal do
// passo diz qual.
func (cmds Commands) TouchTempVital(ctx context.Context, who app.Caller, characterID int64, which string, step int) error {
	return cmds.decideOnSheet(ctx, who, characterID, "mexer nos temporários",
		func(decision *sheet.Decision, _ *sheet.CharacterDTO) error {
			target, handmade := sheet.TempHpTarget, sheet.HandmadeTempHpID
			switch which {
			case "pv":
			case "pm":
				target, handmade = sheet.TempMpTarget, sheet.HandmadeTempMpID
			default:
				return fmt.Errorf("vital %q não existe: são 'pv' e 'pm'", which)
			}
			if err := decision.TouchTempPool(target, handmade, step); err != nil {
				return fmt.Errorf("mexer %d nos temporários de %s: %w", step, which, err)
			}
			return nil
		})
}

// damagesHitPoints é o dano de PV sobre a decisão: a poça temporária paga primeiro, a maior antes (p106), e o funil
// decide o resto.
func damagesHitPoints(decision *sheet.Decision, dto *sheet.CharacterDTO, amount int) error {
	_, err := decision.ApplyToPools(dto, func(pools sheet.Pools) (sheet.Pools, error) {
		plan, err := decision.DrainTempHpAndHit(pools.HpCurrent, amount)
		pools.HpCurrent = int64(plan.HpCurrent)
		return pools, err
	})
	return err
}
