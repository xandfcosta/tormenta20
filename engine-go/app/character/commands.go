package character

import (
	"context"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/journal"
)

// Commands são os comandos da ficha: cada um é o caso de uso de um gesto da tela (ADR 0017). Ele confere quem pede,
// refaz a ficha, entrega a decisão às regras do `domain/sheet` e grava o que elas decidiram, numa transação que só
// grava (ADR 0014).
type Commands struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
	// sheetChanged avisa quem olha a ficha que ela mudou (ADR 0002). Ele vem de quem monta, porque quem escuta
	// mora acima desta camada: as mesas ao vivo, a ficha solta aberta, as peças que se remedem.
	sheetChanged func(ctx context.Context, characterID int64)
	// turn é a vez da mesa, que os gestos que custam ação perguntam e cobram (`TableTurn`).
	turn TableTurn
	// rollDie é o dado dos gestos que rolam, injetado pela mesma razão do `combat.NewStrike`: é o que torna a regra
	// testável. Em produção ele é o `engine.RollDie`, com aleatoriedade criptográfica.
	rollDie dieRoller
}

// dieRoller é o DADO injetado: em produção, o `engine.RollDie`; no teste, o que o caso escolhe.
type dieRoller func(faces int) (int, error)

func NewCommands(
	gestureTx journal.GestureTx, catalogs *engine.Catalogs, sheetChanged func(context.Context, int64), turn TableTurn,
	rollDie func(faces int) (int, error),
) Commands {
	return Commands{gestureTx: gestureTx, catalogs: catalogs, sheetChanged: sheetChanged, turn: turn, rollDie: rollDie}
}

// decideOnSheet é o comando da ficha que grava na linha do tempo dela: refaz a ficha pelo pool de leitura, confere
// que quem pede a alcança (`sheet.Reaches`) e entrega a decisão e o agregado a `decide`, que decide sem gravar. Só
// então abre a transação, grava o que foi decidido e avisa que a ficha mudou, depois do commit. Se a linha do tempo andou entre a decisão e a gravação, a
// decisão foi sobre uma ficha que não existe mais, e tudo se refaz (`app.DecideUntilRecorded`); esgotadas as
// tentativas, a recusa é da regra, e quem pede tenta de novo.
//
// `what` é o nome do gesto, que entra na mensagem da transação que falha.
func (cmds Commands) decideOnSheet(
	ctx context.Context, who app.Caller, characterID int64, what string,
	decide func(decision *sheet.Decision, dto *sheet.CharacterDTO) error,
) error {
	_, err := cmds.recordedOnSheet(ctx, who, characterID, what, onlyTheSheet(decide))
	return err
}

// decideOnTheTurn é o `decideOnSheet` do gesto que mexe na mesa: `decide` pergunta à vez antes de decidir
// (`TableTurn`), decide a ficha e devolve o que a mesa grava — a vez cobrada, a rolagem —, que corre na MESMA
// transação, depois da decisão gravada. A mesa que andou no meio desfaz a ficha junto, e tudo se decide de novo.
//
//	return cmds.decideOnTheTurn(ctx, who, id, "desmontar", func(d *sheet.Decision, _ *sheet.CharacterDTO) (onTheTable, error) {
//		return cmds.costsTheTurn(ctx, id, engine.TurnCharge{Action: engine.ActionMovement}, withoutRoll(d.Dismount))
//	})
func (cmds Commands) decideOnTheTurn(
	ctx context.Context, who app.Caller, characterID int64, what string,
	decide func(decision *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error),
) error {
	_, err := cmds.recordedOnSheet(ctx, who, characterID, what, decide)
	return err
}

// onTheTable é o que o gesto da ficha grava na mesa dentro da transação dele: a vez cobrada e a rolagem.
type onTheTable func(ctx context.Context) error

// costsTheTurn é o gesto que gasta da vez: confere a cobrança `charge` ANTES de `decide` decidir a ficha — quem
// tenta fora da vez ouve isso, e não a recusa da regra —, e devolve a cobrança e a rolagem que `decide` fez, nula
// quando ele não rola, para a transação gravar.
func (cmds Commands) costsTheTurn(
	ctx context.Context, characterID int64, charge engine.TurnCharge, decide func() (live.InformedRoll, error),
) (onTheTable, error) {
	if err := cmds.turn.TurnChargeFits(ctx, characterID, charge); err != nil {
		return nil, err
	}
	roll, err := decide()
	if err != nil {
		return nil, err
	}
	return cmds.turn.SettleOnTheTables(ctx, characterID, &charge, roll)
}

// withoutRoll é a decisão do gesto que gasta da vez e não rola nada.
func withoutRoll(decide func() error) func() (live.InformedRoll, error) {
	return func() (live.InformedRoll, error) { return nil, decide() }
}

// showsTheRoll é o que a mesa grava do gesto que rola sem gastar da vez.
func (cmds Commands) showsTheRoll(ctx context.Context, characterID int64, roll live.InformedRoll) (onTheTable, error) {
	return cmds.turn.SettleOnTheTables(ctx, characterID, nil, roll)
}

// onlyTheSheet é a decisão do gesto que não grava nada na mesa.
func onlyTheSheet(decide func(*sheet.Decision, *sheet.CharacterDTO) error) func(*sheet.Decision, *sheet.CharacterDTO) (onTheTable, error) {
	return func(decision *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
		return nil, decide(decision, dto)
	}
}

// createOnSheet é o `decideOnSheet` do comando que cria: a regra devolve o id da decisão da linha nova, e ele
// devolve o id que a gravação deu a ela (ADR 0016). O id da decisão não sai da decisão.
//
//	return cmds.createOnSheet(ctx, who, id, "aprender", func(d *sheet.Decision, _ *sheet.CharacterDTO) (int64, error) {
//		return d.LearnSpell(spellID)
//	})
func (cmds Commands) createOnSheet(
	ctx context.Context, who app.Caller, characterID int64, what string,
	create func(decision *sheet.Decision, dto *sheet.CharacterDTO) (int64, error),
) (int64, error) {
	var created int64
	recorded, err := cmds.recordedOnSheet(ctx, who, characterID, what,
		onlyTheSheet(func(decision *sheet.Decision, dto *sheet.CharacterDTO) (err error) {
			created, err = create(decision, dto)
			return err
		}))
	if err != nil {
		return 0, err
	}
	return recorded.RecordedID(created), nil
}

// recordedOnSheet faz o que o `decideOnSheet` diz, e devolve a decisão que foi gravada: a da última tentativa. O
// que a decisão grava na mesa (`onTheTable`) corre na mesma transação, depois da ficha.
func (cmds Commands) recordedOnSheet(
	ctx context.Context, who app.Caller, characterID int64, what string,
	decide func(decision *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error),
) (*sheet.Decision, error) {
	return cmds.recordedWhenAllowed(ctx, characterID, what, func(dto sheet.CharacterDTO) error {
		return reaches(ctx, cmds.gestureTx.Queries(ctx), who, dto.ID, dto.OwnerID, dto.CampaignID)
	}, decide)
}

// recordedWhenAllowed é o `recordedOnSheet` de quem confere a permissão por outro caminho: `allowed` diz se o gesto pode
// mexer na ficha.
func (cmds Commands) recordedWhenAllowed(
	ctx context.Context, characterID int64, what string, allowed func(sheet.CharacterDTO) error,
	decide func(decision *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error),
) (*sheet.Decision, error) {
	var recorded *sheet.Decision
	err := app.DecideUntilRecorded(fmt.Sprintf("a ficha %d", characterID), func() error {
		opened, dto, err := DecideOnSheet(ctx, cmds.gestureTx.Queries(ctx), cmds.catalogs, characterID)
		if errors.Is(err, journal.ErrNoTimeline) {
			return fmt.Errorf("o personagem %d não existe: %w", characterID, app.ErrNotFound)
		}
		if err != nil {
			return err
		}
		if err := allowed(dto); err != nil {
			return err
		}
		table, err := decide(opened.Decision, &dto)
		if err != nil {
			return err
		}
		recorded = opened.Decision
		return cmds.gestureTx.Do(ctx, what, func(ctx context.Context) error {
			if err := RecordDecision(ctx, cmds.gestureTx.Queries(ctx), opened); err != nil {
				return err
			}
			if table != nil {
				if err := table(ctx); err != nil {
					return err
				}
			}
			// Dentro do gesto, o aviso espera o commit; o gesto desfeito não avisa.
			cmds.sheetChanged(ctx, characterID)
			return tellTheAllies(ctx, cmds.gestureTx.Queries(ctx), opened, cmds.sheetChanged)
		})
	})
	if err != nil {
		return nil, err
	}
	return recorded, nil
}
