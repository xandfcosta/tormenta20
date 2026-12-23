package session

import (
	"context"
	"fmt"
	"strings"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// FireBlast guarda o que um encanto dispara em vez do golpe — a bola de fogo da Flamejante (p335) —, e cobra
// na MESMA transação o que o gesto custa, como a proposta do golpe (decisão do dono): a vez da rodada do
// encanto, a ação padrão do ataque que ele troca e o PM. Uma cobrança pela metade deixaria a bola de fogo de
// graça, ou o PM gasto sem bola de fogo. Ninguém perde PV aqui: o dano e a resistência são do mestre.
//
// A vez da rodada vem antes da ação, pela razão do gasto do golpe: a segunda bola de fogo da vez ouve a regra
// do encanto, e não "falta ação".
func (st *Store) FireBlast(ctx context.Context, sessionID int64, blast live.BlastRoll) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.RecordRoll(d.draft, blast)); err != nil {
				return nil, err
			}
			if d.draft.CountsRounds() {
				if live.UsedOncePerRound(d.draft, blast.AttackerEntryID, blast.BoostID) {
					return nil, fmt.Errorf("a %s é uma vez por rodada (p335), e %s já a disparou nesta: espere a próxima vez",
						strings.ToLower(blast.Name), blast.Who)
				}
				if err := d.take(live.UseOncePerRound(d.draft, blast.AttackerEntryID, blast.BoostID)); err != nil {
					return nil, err
				}
				if onTurn := d.draft.EntryOnTurn(); onTurn != nil && onTurn.ID == blast.AttackerEntryID {
					if err := d.take(turnSpending(d.draft, engine.ActionStandard)); err != nil {
						return nil, fmt.Errorf("a %s é em vez do ataque, e a ação padrão dele já não cabe nesta vez: %w", strings.ToLower(blast.Name), err)
					}
				}
			}
			sheets.Touch(blast.CharacterID)
			return d.facts, spendsOnTheBlast(ctx, sheets, blast)
		})
}

// spendsOnTheBlast tira o PM do disparo da ficha de quem dispara. Sem recibo: o disparo não tem cancelamento — ele
// aconteceu, e o mestre aplica ou não o que ele causa.
func spendsOnTheBlast(ctx context.Context, sheets live.GestureSheets, blast live.BlastRoll) error {
	pool, err := sheets.PoolOf(ctx, blast.CharacterID)
	if err != nil {
		return fmt.Errorf("ler o PM de %s: %w", blast.Who, err)
	}
	if available := pool.ManaAvailable(); int64(blast.PM) > available {
		return fmt.Errorf("a %s pede %d PM, e sobram %d", strings.ToLower(blast.Name), blast.PM, available)
	}
	if _, err := sheets.SpendMana(ctx, blast.CharacterID, blast.PM); err != nil {
		return fmt.Errorf("cobrar o PM da %s: %w", strings.ToLower(blast.Name), err)
	}
	return nil
}
