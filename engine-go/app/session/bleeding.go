package session

import (
	"context"
	"errors"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// O TESTE DE QUEM SANGRA, no início da vez dele (T20 p236). O jogador rola e
// digita (decisão do dono, ALE-366): esta camada abre o teste no giro da vez,
// recebe os dados, soma a Constituição da ficha e aplica o resultado. A REGRA —
// alcançar 15 estabiliza — é do motor.

// ErrNoBleedingCheck é mandar um dado que a vez não pediu.
var ErrNoBleedingCheck = errors.New("não há teste de sangramento esperando este dado")

// openBleedingCheck abre o teste se quem entrou na vez sangra.
func openBleedingCheck(ctx context.Context, s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
	if !s.Scene.CountsRounds() || sheets == nil {
		return nil, nil
	}
	entry := s.EntryOnTurn()
	if entry == nil || entry.CharacterID == nil {
		return nil, nil
	}
	// A LEITURA QUE FALHA RECUSA A VEZ (ALE-373): sem as condições não dá para
	// saber se alguém entra na vez sangrando, e passar a vez assim mesmo é
	// afirmar que ninguém estava.
	conditions, err := sheets.ConditionsOf(ctx, *entry.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("ler as condições de %s: %w", entry.Label, err)
	}
	for _, c := range conditions {
		if c == engine.ConditionBleeding {
			return live.OpenBleedingCheck(s)
		}
	}
	return nil, nil
}

// RollBleedingD20 recebe o d20 do teste: alcançar 15 com a Constituição
// estabiliza; ficar abaixo pede o d6.
func (st *Store) RollBleedingD20(ctx context.Context, sessionID int64, d20 int) (*live.SessionRuntimeState, error) {
	if d20 < 1 || d20 > 20 {
		return nil, fmt.Errorf("o d20 do teste de Constituição vai de 1 a 20, e veio %d", d20)
	}
	return st.decideWithSheets(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			check := s.Scene.PendingBleeding(false)
			if check == nil {
				return nil, fmt.Errorf("%w (o d20)", ErrNoBleedingCheck)
			}
			con, err := sheets.ConstitutionOf(ctx, check.CharacterID)
			if err != nil {
				return nil, fmt.Errorf("ler a Constituição de %s: %w", check.Label, err)
			}
			total, outcome := d20+con, ""
			if engine.BleedingCheckPasses(d20, con) {
				if err := sheets.StabilizeBleeding(ctx, check.CharacterID); err != nil {
					return nil, fmt.Errorf("estabilizar %s: %w", check.Label, err)
				}
				outcome = fmt.Sprintf("%s estabilizou (%d + %d = %d contra %d)", check.Label, d20, con, total, engine.BleedingCheckDC)
			}
			return live.RollBleedingCheck(s, check.CharacterID, d20, total, outcome)
		})
}

// RollBleedingD6 recebe o d6 da falha e o tira do PV pelo caminho de toda
// pancada — ficha e espelho da fila —, que já sabe matar no limiar.
func (st *Store) RollBleedingD6(ctx context.Context, sessionID int64, d6 int) (*live.SessionRuntimeState, error) {
	if d6 < 1 || d6 > 6 {
		return nil, fmt.Errorf("o d6 do dano vai de 1 a 6, e veio %d", d6)
	}
	return st.decideWithSheets(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			check := s.Scene.PendingBleeding(true)
			if check == nil {
				return nil, fmt.Errorf("%w (o d6)", ErrNoBleedingCheck)
			}
			before, err := sheets.PoolOf(ctx, check.CharacterID)
			if err != nil {
				return nil, fmt.Errorf("ler o PV de %s: %w", check.Label, err)
			}
			d := draftOf(s)
			// O d6 do sangramento é LETAL: quem sangra está perdendo sangue, e a p236 não dá a ele a piedade da arma.
			if err := d.take(shiftSheetAndRow(ctx, d.draft, sheets, check.CharacterID, live.PtrInt64(int64(-d6)), nil, 0)); err != nil {
				return nil, fmt.Errorf("tirar o d6 de %s: %w", check.Label, err)
			}
			after, err := sheets.PoolOf(ctx, check.CharacterID)
			if err != nil {
				return nil, fmt.Errorf("ler o PV de %s: %w", check.Label, err)
			}
			if err := d.take(live.RollBleedingDamage(d.draft, check.CharacterID,
				fmt.Sprintf("%s perdeu %d PV (%d → %d)", check.Label, d6, before.HpCurrent, after.HpCurrent))); err != nil {
				return nil, err
			}
			return d.facts, nil
		})
}
