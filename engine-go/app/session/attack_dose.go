package session

import (
	"context"

	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// A DOSE DA INJEÇÃO ALQUÍMICA NO GOLPE (p165), e são duas decisões do dono: ela sai
// quando o mestre diz que acertou, e volta se o ataque for cancelado depois disso.
//
// A mesa e a ficha gravam na mesma transação, e o que fazer com a dose se decide
// dentro dela, sob a trava: conferido antes, dois toques no "acertou" gastariam duas.

// withTheDoseSpent grava a decisão de acerto e tira a dose da arma. Se ela já não
// estiver lá, o golpe segue sem dose: o acerto é do mestre, e não depende dela.
func (st *Store) withTheDoseSpent(
	ctx context.Context, sessionID int64, who live.Attacker, ruling string, toRoll *live.DamageToRoll,
) (*live.SessionRuntimeState, error) {
	var moved *int64
	clone, err := st.recordWithTheSheet(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(inGesture context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.RuleAttack(d.draft, who, ruling, toRoll)); err != nil {
				return nil, err
			}
			dose := s.PendingAttack.Dose
			if dose == nil {
				return d.facts, nil
			}
			spent, err := st.gestureTx.Queries(inGesture).SpendItemDose(inGesture, sqlcgen.SpendItemDoseParams{ItemId: dose.ItemID, CatalogId: dose.CatalogID})
			if err != nil {
				return nil, err
			}
			if err := d.take(live.SpendAttackDose(d.draft, spent > 0)); err != nil {
				return nil, err
			}
			if spent == 0 {
				return d.facts, nil
			}
			moved = attackerCharacterOf(s)
			return d.facts, st.stampTheSheet(inGesture, moved)
		})
	if err != nil {
		return nil, err
	}
	st.wakeTheSheet(ctx, moved)
	return clone, nil
}

// returnsTheDose devolve à arma a dose que o acerto gastou.
func (st *Store) returnsTheDose(ctx context.Context, dose *live.AttackDose) error {
	if dose == nil || !dose.Spent {
		return nil
	}
	return st.gestureTx.Queries(ctx).ReturnItemDose(ctx, sqlcgen.ReturnItemDoseParams{
		CatalogId: dose.CatalogID, ItemId: dose.ItemID, Improvement: sheet.AlchemicalInjection,
	})
}

func attackerCharacterOf(s *live.SessionRuntimeState) *int64 {
	idx := live.FindEntryIndex(s, s.PendingAttack.AttackerEntryID)
	if idx < 0 {
		return nil
	}
	return s.Initiative[idx].CharacterID
}

// stampTheSheet e wakeTheSheet são o que faz a linha da arma, nas Ações, redesenhar: o
// gesto veio da mesa, então não passa pelo aviso do `sheetCommand`, e a mesa do
// jogador repede a ficha quando o carimbo dela muda.
func (st *Store) stampTheSheet(ctx context.Context, characterID *int64) error {
	if characterID == nil {
		return nil
	}
	return st.gestureTx.Queries(ctx).TouchCharacter(ctx, sqlcgen.TouchCharacterParams{UpdatedAt: dbvalue.NowISO(), ID: *characterID})
}

func (st *Store) wakeTheSheet(ctx context.Context, characterID *int64) {
	if characterID != nil {
		journal.Publish(ctx, st.bus, events.CharacterChanged{CharacterID: *characterID})
	}
}
