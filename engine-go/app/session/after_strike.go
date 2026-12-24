package session

import (
	"context"
	"slices"

	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
)

// leavesAfterTheStrike é o que o golpe ENCERRADO deixa em cada lado, pelo ✓ do mestre, pelo "errou" ou pela decisão da
// manobra: a guarda aberta, os gatilhos dos poderes, os erros do Até Acertar e o Roubo de Mana. A guarda não depende de
// acertar — o golpe aconteceu —, e o que pede acerto lê a decisão em `attack`. `dropped` diz que o alvo caiu a 0.
//
// O golpe CANCELADO não passa por aqui: ele não aconteceu, e um bônus que subisse na proposta ficaria para trás quando
// o mestre dissesse não. A postura que conta é a da proposta, que o provisório guarda.
//
// O NPC não tem ficha onde nada disto more, e a apagada é como ele: o golpe dela se encerra do mesmo jeito.
func leavesAfterTheStrike(
	ctx context.Context, d *draftDecisions, sheets *character.OpenSheets, attack live.PendingAttack, dropped bool,
) error {
	attacker, err := sheetStillBehind(ctx, d.draft, sheets, attack.AttackerEntryID)
	if err != nil {
		return err
	}
	target, err := sheetStillBehind(ctx, d.draft, sheets, attack.TargetEntryID)
	if err != nil {
		return err
	}
	if attacker != nil {
		touchesTheAttacker(sheets, characterBehind(d.draft, attack.AttackerEntryID))
		if err := attacker.OpenTheGuards(attack.Charge, attack.ImpulsiveGuard); err != nil {
			return err
		}
		if err := attacker.FireTriggers(attack.AttackerStances, attackerTriggers(attack, dropped)...); err != nil {
			return err
		}
	}
	if target != nil {
		if err := target.FireTriggers(attack.TargetStances, targetTriggers(attack)...); err != nil {
			return err
		}
	}
	if err := countsTheUnarmedMiss(d, attack, attacker); err != nil {
		return err
	}
	return stealsMana(d, attack, attacker, target)
}

// sheetStillBehind é a ficha atrás da linha, aberta no gesto, ou nil: o NPC e a ficha apagada.
func sheetStillBehind(
	ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets, entryID string,
) (*sheet.Decision, error) {
	characterID := characterBehind(s, entryID)
	if characterID == nil {
		return nil, nil
	}
	if gone, err := sheets.IsGone(ctx, *characterID); err != nil || gone {
		return nil, err
	}
	return sheets.Decision(ctx, *characterID)
}

// attackerTriggers são os gatilhos de quem GOLPEIA, e os de hoje pedem ACERTO: o crítico ou o alvo que caiu (p42, p48),
// e o acerto corpo a corpo do Golpe Mágico (p45).
func attackerTriggers(attack live.PendingAttack, dropped bool) []string {
	var triggers []string
	if !attack.Hit {
		return triggers
	}
	if attack.Critical || dropped {
		triggers = append(triggers, "criticalOrDrop")
	}
	if attack.Melee {
		triggers = append(triggers, "meleeHit")
	}
	return triggers
}

// targetTriggers são os gatilhos de quem APANHA: o Foco de Batalha do cavaleiro, "sempre que um inimigo atacá-lo" (p54),
// e a Confiança dos Ringues do lutador, quando o inimigo "erra um ataque corpo a corpo contra você" (p76).
//
// O FOCO NÃO EXIGE ACERTO, e isso é o livro: a frase é "atacá-lo", e não "acertá-lo". O erro da Confiança é o "errou" do
// MESTRE, e a manobra não o tem: ela é Sucesso ou Falha. E SEM PERGUNTAR SE É INIMIGO, porque o app não modela amizade:
// quem decide se aquilo foi um ataque de inimigo é o mestre, que acabou de encerrá-lo.
func targetTriggers(attack live.PendingAttack) []string {
	triggers := []string{"attacked"}
	if attack.Ruling == live.RulingMiss && attack.Melee {
		triggers = append(triggers, "meleeMissed")
	}
	return triggers
}

// countsTheUnarmedMiss é o Até Acertar (p76): o golpe desarmado que o mestre disse que ERROU soma um erro contra aquele
// oponente, e QUALQUER acerto do lutador apaga os erros dele — "os bônus terminam quando você acertar um ataque".
func countsTheUnarmedMiss(d *draftDecisions, attack live.PendingAttack, attacker *sheet.Decision) error {
	if attack.Hit {
		if !hasUntilHitMarks(d.draft, attack.AttackerEntryID) {
			return nil
		}
		return d.take(live.ClearUntilHit(d.draft, attack.AttackerEntryID))
	}
	if attack.Ruling != live.RulingMiss || !attack.Unarmed || attacker == nil {
		return nil
	}
	if has, err := ownsPower(attacker, engine.UntilHitPowerID); err != nil || !has {
		return err
	}
	return d.take(live.MarkUnarmedMiss(d.draft, attack.AttackerEntryID, attack.TargetEntryID))
}

// hasUntilHitMarks diz se o lutador tem erro marcado contra alguém: só então o acerto precisa apagar.
func hasUntilHitMarks(s *live.SessionRuntimeState, attacker string) bool {
	return s.InScene() && slices.ContainsFunc(s.Scene.UntilHit,
		func(m live.UntilHitMark) bool { return m.Attacker == attacker })
}

// stealsMana é o Roubo de Mana (p74): o golpe confirmado que CAUSOU dano com o furtivo ligado dá ao ladino 1 PM
// temporário por dado, e tira 1 PM por dado da ficha atrás do alvo. Uma vez por cena contra a mesma criatura: a marca é
// da cena, e só se marca quem tem o poder.
func stealsMana(d *draftDecisions, attack live.PendingAttack, thief, victim *sheet.Decision) error {
	if !attack.Hit || attack.SneakDice <= 0 || attack.Damage <= 0 || thief == nil {
		return nil
	}
	if has, err := ownsPower(thief, sheet.ManaTheftPowerID); err != nil || !has {
		return err
	}
	marked, err := live.MarkManaStolen(d.draft, attack.AttackerEntryID, attack.TargetEntryID)
	if err != nil || len(marked) == 0 {
		return err
	}
	if err := d.take(marked, nil); err != nil {
		return err
	}
	if err := thief.ReceiveStolenMana(attack.SneakDice); err != nil || victim == nil {
		return err
	}
	return victim.LoseStolenMana(attack.SneakDice)
}

// ownsPower diz se a ficha, como ela está no gesto, tem o poder.
func ownsPower(decision *sheet.Decision, powerID string) (bool, error) {
	dto, err := decision.Sheet()
	return err == nil && sheet.OwnsPower(dto, powerID), err
}
