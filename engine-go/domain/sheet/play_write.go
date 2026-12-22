package sheet

import (
	"context"
	"slices"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DOS SITUACIONAIS, DOS USOS E DAS POSTURAS decidem aqui o fato. A regra que o comando usa decide sobre a
// `Decision`, sem ler nada; a função de pacote é a forma antiga, que lê a ficha pela transação do gesto de quem a
// chama. O fato é só o que muda: ligar o que já está ligado e desligar o que não está não aconteceram no jogo.

// TurnConditionalOn liga o situacional `key` na ficha, dentro da transação de quem chama. Ver
// `Decision.TurnConditionalOn`.
//
//	sheet.TurnConditionalOn(ctx, q, id, engine.FlagGroupID("estilo-de-duas-armas"))
func TurnConditionalOn(ctx context.Context, q *sqlcgen.Queries, characterID int64, key string) error {
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.TurnConditionalOn(key) })
}

// TurnConditionalOn liga o situacional `key`. O que já está ligado não ganha fato.
func (d *Decision) TurnConditionalOn(key string) error {
	on, err := d.sheet.ConditionalsOn()
	if err != nil || slices.Contains(on, key) {
		return err
	}
	return d.add(ConditionalTurnedOn{Conditional: key})
}

// TurnConditionalOff desliga o situacional `key` da ficha, dentro da transação de quem chama. Ver
// `Decision.TurnConditionalOff`.
func TurnConditionalOff(ctx context.Context, q *sqlcgen.Queries, characterID int64, key string) error {
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.TurnConditionalOff(key) })
}

// TurnConditionalOff desliga o situacional `key`. O que não está ligado não ganha fato.
func (d *Decision) TurnConditionalOff(key string) error {
	on, err := d.sheet.ConditionalsOn()
	if err != nil || !slices.Contains(on, key) {
		return err
	}
	return d.add(ConditionalTurnedOff{Conditional: key})
}

// ExpireConditionals desliga os situacionais ligados que o catálogo diz acabarem nas durações `ends`: o fim da vez,
// a própria vez de volta.
//
//	sheet.ExpireConditionals(ctx, q, id, catalogs, engine.SwitchEndsTurn)
func ExpireConditionals(
	ctx context.Context, q *sqlcgen.Queries, characterID int64, catalogs *engine.Catalogs, ends ...string,
) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	on, err := state.ConditionalsOn()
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
	return recordCharacterFacts(ctx, q, state, ConditionalsExpired{Ends: ends, Conditionals: gone})
}

// UsePower conta um uso do poder na duração `scope`.
func UsePower(ctx context.Context, q *sqlcgen.Queries, characterID int64, powerID, scope string) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	uses, err := state.PowerUses()
	if err != nil {
		return err
	}
	used := int64(1)
	for _, u := range uses {
		if u.Powerid == powerID && u.Scope == scope {
			used = u.Used + 1
		}
	}
	return recordCharacterFacts(ctx, q, state, PowerUsed{PowerID: powerID, Scope: scope, Used: used})
}

// ResetPowerUses zera as contas de uso da duração `scope`, que acabou.
func ResetPowerUses(ctx context.Context, q *sqlcgen.Queries, characterID int64, scope string) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	uses, err := state.PowerUses()
	if err != nil {
		return err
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
	return recordCharacterFacts(ctx, q, state, PowerUsesReset{Scope: scope, PowerIDs: powers})
}

// EnterStance põe a postura em pé, com os degraus e o PM pago, e liga o situacional dela.
func EnterStance(ctx context.Context, q *sqlcgen.Queries, characterID int64, powerID string, steps, pmPaid int64) error {
	return recordCharacterFactsWithoutReading(ctx, q, characterID, StanceEntered{PowerID: powerID, Steps: steps, PmPaid: pmPaid})
}

// LeaveStance encerra a postura, dentro da transação de quem chama. Ver `Decision.LeaveStance`.
func LeaveStance(ctx context.Context, q *sqlcgen.Queries, characterID int64, powerID string) error {
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.LeaveStance(powerID) })
}

// LeaveStance encerra a postura e desliga o situacional dela. A postura que não está em pé, com o situacional
// desligado, não tem o que encerrar.
func (d *Decision) LeaveStance(powerID string) error {
	standing, err := d.sheet.StandingStances()
	if err != nil {
		return err
	}
	on, err := d.sheet.ConditionalsOn()
	if err != nil {
		return err
	}
	if !slices.Contains(standing, powerID) && !slices.Contains(on, engine.FlagGroupID(powerID)) {
		return nil
	}
	return d.add(StanceLeft{PowerID: powerID})
}

// DropStances derruba as posturas em pé, com os situacionais delas: o fim da cena e o descanso.
func DropStances(ctx context.Context, q *sqlcgen.Queries, characterID int64) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	standing, err := state.StandingStances()
	if err != nil || len(standing) == 0 {
		return err
	}
	return recordCharacterFacts(ctx, q, state, StancesDropped{PowerIDs: standing})
}
