package session

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"t20engine/app/character"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
)

// O TESTE DE QUEM SANGRA, no início da vez dele (T20 p236). O jogador rola e
// digita (decisão do dono, ALE-366): esta camada abre o teste no giro da vez,
// recebe os dados, soma a Constituição da ficha e aplica o resultado. A REGRA —
// alcançar 15 estabiliza — é do motor.

// ErrNoBleedingCheck é mandar um dado que a vez não pediu.
var ErrNoBleedingCheck = errors.New("não há teste de sangramento esperando este dado")

// openBleedingCheck abre o teste se quem entrou na vez sangra.
func openBleedingCheck(ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
	if !s.Scene.CountsRounds() {
		return nil, nil
	}
	entry := s.EntryOnTurn()
	if entry == nil || entry.CharacterID == nil {
		return nil, nil
	}
	// A LEITURA QUE FALHA RECUSA A VEZ (ALE-373): sem as condições não dá para
	// saber se alguém entra na vez sangrando, e passar a vez assim mesmo é
	// afirmar que ninguém estava.
	_, dto, err := sheets.Sheet(ctx, *entry.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("ler as condições de %s: %w", entry.Label, err)
	}
	if !slices.Contains(dto.ActiveConditions, engine.ConditionBleeding) {
		return nil, nil
	}
	return live.OpenBleedingCheck(s)
}

// RollBleedingD20 recebe o d20 do teste: alcançar 15 com a Constituição
// estabiliza; ficar abaixo pede o d6.
func (st *Store) RollBleedingD20(ctx context.Context, sessionID int64, d20 int) (*live.SessionRuntimeState, error) {
	if d20 < 1 || d20 > 20 {
		return nil, fmt.Errorf("o d20 do teste de Constituição vai de 1 a 20, e veio %d", d20)
	}
	return st.decideWithSheets(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			check := s.Scene.PendingBleeding(false)
			if check == nil {
				return nil, fmt.Errorf("%w (o d20)", ErrNoBleedingCheck)
			}
			decision, dto, err := sheets.Sheet(ctx, check.CharacterID)
			if err != nil {
				return nil, err
			}
			con, err := sheet.ConstitutionOf(dto)
			if err != nil {
				return nil, fmt.Errorf("ler a Constituição de %s: %w", check.Label, err)
			}
			total, outcome := d20+con, ""
			if engine.BleedingCheckPasses(d20, con) {
				if err := decision.ChangeConditions(nil, []string{engine.ConditionBleeding}); err != nil {
					return nil, fmt.Errorf("estabilizar %s: %w", check.Label, err)
				}
				outcome = fmt.Sprintf("%s estabilizou (%d + %d = %d contra %d)", check.Label, d20, con, total, engine.BleedingCheckDC)
			}
			return live.RollBleedingCheck(s, check.CharacterID, d20, total, outcome)
		})
}

// RollBleedingD6 recebe o d6 da falha e o tira do PV pelo caminho de toda
// pancada, que já sabe matar no limiar.
func (st *Store) RollBleedingD6(ctx context.Context, sessionID int64, d6 int) (*live.SessionRuntimeState, error) {
	if d6 < 1 || d6 > 6 {
		return nil, fmt.Errorf("o d6 do dano vai de 1 a 6, e veio %d", d6)
	}
	return st.decideWithSheets(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			check := s.Scene.PendingBleeding(true)
			if check == nil {
				return nil, fmt.Errorf("%w (o d6)", ErrNoBleedingCheck)
			}
			decision, dto, err := sheets.Sheet(ctx, check.CharacterID)
			if err != nil {
				return nil, fmt.Errorf("ler o PV de %s: %w", check.Label, err)
			}
			before := dto.HpCurrent
			// O d6 do sangramento é LETAL: quem sangra está perdendo sangue, e a p236 não dá a ele a piedade da arma.
			after, err := decision.ShiftVitals(&dto, live.PtrInt64(int64(-d6)), nil, 0)
			if err != nil {
				return nil, fmt.Errorf("tirar o d6 de %s: %w", check.Label, err)
			}
			return live.RollBleedingDamage(s, check.CharacterID,
				fmt.Sprintf("%s perdeu %d PV (%d → %d)", check.Label, d6, before, after.HpCurrent))
		})
}
