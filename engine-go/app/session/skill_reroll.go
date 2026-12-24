package session

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"t20engine/app/character"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
)

// RerollSkillTest rola de novo o último teste de perícia da mesa com o gasto `key` da ficha que rolou, e o PM sai no
// mesmo commit em que o dado novo entra (p226): "Efeitos que permitem que você role novamente o dado devem ser usados
// antes de o mestre declarar se você passou ou não no teste (e você deve ficar com o segundo valor rolado, mesmo que
// seja pior que o primeiro)." A janela é da mesa, que decide em voz; aqui só rola quem rolou o teste.
//
// `fromTheTable` é o d20 que a mesa rolou na mão, nulo quando é o servidor que rola. Ele se rola antes de decidir: a
// decisão pode se repetir, e o dado é um só.
//
//	after, err := sessions.RerollSkillTest(ctx, 9, userID, "sortudo", nil, engine.RollDie)
func (st *Store) RerollSkillTest(
	ctx context.Context, sessionID, userID int64, key string, fromTheTable *int, rollDie func(faces int) (int, error),
) (*live.SessionRuntimeState, error) {
	d20, err := dieOrRoll(fromTheTable, rollDie)
	if err != nil {
		return nil, err
	}
	return st.decideWithSheets(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			if s.LastSkillTest == nil {
				return nil, errors.New("não há teste na mesa para rolar de novo")
			}
			test := *s.LastSkillTest
			if test.ByUserID != userID {
				return nil, fmt.Errorf("o teste é de %s, e só quem rolou rola de novo", test.Who)
			}
			gone, err := sheets.IsGone(ctx, test.CharacterID)
			if err != nil {
				return nil, err
			}
			if gone {
				return nil, fmt.Errorf("a ficha de %s não existe mais", test.Who)
			}
			skill := test.Skill
			if test.UsedSkill != "" {
				skill = test.UsedSkill
			}
			decision, dto, err := sheets.Sheet(ctx, test.CharacterID)
			if err != nil {
				return nil, err
			}
			offer, err := sheet.RerollOfferPaidBy(dto, sheet.RerollOffersFor(dto, skill), key, "um teste de "+skill)
			if err != nil {
				return nil, err
			}
			second, err := rolledAgain(test, offer, d20)
			if err != nil {
				return nil, err
			}
			second.ByHand = fromTheTable != nil
			if offer.PM > 0 {
				if _, _, err := decision.SpendMana(&dto, offer.PM); err != nil {
					return nil, fmt.Errorf("pagar o rolar de novo de %s: %w", skill, err)
				}
			}
			return live.RecordRoll(s, second)
		})
}

// dieOrRoll é o d20 que a mesa rolou na mão, ou o do servidor.
func dieOrRoll(fromTheTable *int, rollDie func(faces int) (int, error)) (int, error) {
	if fromTheTable != nil {
		return *fromTheTable, nil
	}
	rolled, err := rollDie(20)
	if err != nil {
		return 0, fmt.Errorf("rolar o d20 de novo: %w", err)
	}
	return rolled, nil
}

// rolledAgain é o teste com o dado NOVO valendo, e o descartado na conta.
func rolledAgain(test live.SkillTestRoll, offer book.SkillSpendOffer, d20 int) (live.SkillTestRoll, error) {
	resolved, err := engine.ResolveSkillTest(test.Modifier+offer.Bonus, d20)
	if err != nil {
		return test, err
	}
	reroll := live.DieReroll{Name: offer.Name, PM: offer.PM, Discarded: test.Roll, Bonus: offer.Bonus}
	test.Roll, test.Modifier, test.Total = d20, test.Modifier+offer.Bonus, resolved.Total
	test.Natural20, test.Natural1, test.Rolls = resolved.Natural20, resolved.Natural1, nil
	// "Qualquer resultado 11 ou mais na segunda rolagem será considerado um 20 natural" (Sorte de Nimb, p48).
	if offer.NaturalFrom > 0 && d20 >= offer.NaturalFrom && !test.Natural20 {
		test.Natural20, test.Natural1, reroll.Natural = true, false, true
	}
	test.Rerolls = append(slices.Clone(test.Rerolls), reroll)
	return test, nil
}
