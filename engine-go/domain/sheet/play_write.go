package sheet

import (
	"context"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DOS SITUACIONAIS, DOS USOS E DAS POSTURAS decidem aqui o fato, lendo a ficha pela transação do
// gesto. O fato é só o que muda: ligar o que já está ligado e desligar o que não está não aconteceram no jogo.

// TurnConditionalOn liga o situacional `key` na ficha.
//
//	sheet.TurnConditionalOn(ctx, q, id, engine.FlagGroupID("estilo-de-duas-armas"))
func TurnConditionalOn(ctx context.Context, q *sqlcgen.Queries, characterID int64, key string) error {
	on, err := conditionalsOn(ctx, q, characterID)
	if err != nil || slices.Contains(on, key) {
		return err
	}
	return recordCharacterFacts(ctx, q, characterID, ConditionalTurnedOn{Conditional: key})
}

// TurnConditionalOff desliga o situacional `key` da ficha.
func TurnConditionalOff(ctx context.Context, q *sqlcgen.Queries, characterID int64, key string) error {
	on, err := conditionalsOn(ctx, q, characterID)
	if err != nil || !slices.Contains(on, key) {
		return err
	}
	return recordCharacterFacts(ctx, q, characterID, ConditionalTurnedOff{Conditional: key})
}

// ExpireConditionals desliga os situacionais ligados que o catálogo diz acabarem nas durações `ends`: o fim da vez,
// a própria vez de volta.
//
//	sheet.ExpireConditionals(ctx, q, id, catalogs, engine.SwitchEndsTurn)
func ExpireConditionals(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, catalogs *engine.Catalogs, ends ...string,
) error {
	on, err := conditionalsOn(ctx, q, characterID)
	if err != nil {
		return err
	}
	var gone []string
	for _, end := range ends {
		for _, key := range catalogs.SwitchesEndingAt(end) {
			if slices.Contains(on, key) && !slices.Contains(gone, key) {
				gone = append(gone, key)
			}
		}
	}
	if len(gone) == 0 {
		return nil
	}
	return recordCharacterFacts(ctx, q, characterID, ConditionalsExpired{Ends: ends, Conditionals: gone})
}

func conditionalsOn(ctx context.Context, q *sqlcgen.Queries, characterID int64) ([]string, error) {
	on, err := q.ListCharacterConditionals(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler os situacionais da ficha %d: %w", characterID, err)
	}
	return on, nil
}

// UsePower conta um uso do poder na duração `scope`.
func UsePower(ctx context.Context, q *sqlcgen.Queries, characterID int64, powerID, scope string) error {
	uses, err := q.ListCharacterPowerUses(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler os usos da ficha %d: %w", characterID, err)
	}
	used := int64(1)
	for _, u := range uses {
		if u.Powerid == powerID && u.Scope == scope {
			used = u.Used + 1
		}
	}
	return recordCharacterFacts(ctx, q, characterID, PowerUsed{PowerID: powerID, Scope: scope, Used: used})
}

// ResetPowerUses zera as contas de uso da duração `scope`, que acabou.
func ResetPowerUses(ctx context.Context, q *sqlcgen.Queries, characterID int64, scope string) error {
	uses, err := q.ListCharacterPowerUses(ctx, characterID)
	if err != nil {
		return fmt.Errorf("ler os usos da ficha %d: %w", characterID, err)
	}
	var powers []string
	for _, u := range uses {
		if u.Scope == scope {
			powers = append(powers, u.Powerid)
		}
	}
	if len(powers) == 0 {
		return nil
	}
	return recordCharacterFacts(ctx, q, characterID, PowerUsesReset{Scope: scope, PowerIDs: powers})
}

// EnterStance põe a postura em pé, com os degraus e o PM pago, e liga o situacional dela.
func EnterStance(ctx context.Context, q *sqlcgen.Queries, characterID int64, flag string, steps, pmPaid int64) error {
	return recordCharacterFacts(ctx, q, characterID, StanceEntered{Flag: flag, Steps: steps, PmPaid: pmPaid})
}

// LeaveStance encerra a postura e desliga o situacional dela. A postura que não está em pé, com o situacional
// desligado, não tem o que encerrar.
func LeaveStance(ctx context.Context, q *sqlcgen.Queries, characterID int64, flag string) error {
	standing, err := standingStances(ctx, q, characterID)
	if err != nil {
		return err
	}
	on, err := conditionalsOn(ctx, q, characterID)
	if err != nil {
		return err
	}
	if !slices.Contains(standing, flag) && !slices.Contains(on, engine.FlagGroupID(flag)) {
		return nil
	}
	return recordCharacterFacts(ctx, q, characterID, StanceLeft{Flag: flag})
}

// DropStances derruba as posturas em pé, com os situacionais delas: o fim da cena e o descanso.
func DropStances(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	standing, err := standingStances(ctx, q, characterID)
	if err != nil || len(standing) == 0 {
		return err
	}
	return recordCharacterFacts(ctx, q, characterID, StancesDropped{Flags: standing})
}

func standingStances(ctx context.Context, q *sqlcgen.Queries, characterID int64) ([]string, error) {
	stances, err := q.ListCharacterStances(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler as posturas da ficha %d: %w", characterID, err)
	}
	flags := make([]string, 0, len(stances))
	for _, s := range stances {
		flags = append(flags, s.Flag)
	}
	return flags, nil
}
