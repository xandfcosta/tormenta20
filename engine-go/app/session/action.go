package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"t20engine/domain/sheet"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// A ECONOMIA DE AÇÃO, ligada: o regime GUARDA o que sobrou do turno e o motor
// DECIDE se o custo cabe (ALE-365).
//
// Os dois lados existem separados porque o regime não alcança o motor — a
// fronteira do `domain/live` é explícita sobre isso —, e esta camada é a única
// que conhece os dois. É o mesmo desenho do ataque: a regra do livro de um
// lado, o estado da mesa do outro, e o caso de uso costurando.

// SpendAction cobra do turno em curso o custo de uma ação.
//
// FORA DA CENA DE AÇÃO ela não cobra nada e não recusa: numa conversa na corte
// não há turno, e um gesto que fosse recusado ali estaria cobrando uma regra
// que o livro não aplica (p252).
func (st *Store) SpendAction(ctx context.Context, sessionID int64, cost engine.ActionCost) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return turnSpending(s, cost) })
}

// turnSpending decide o que sobra do turno em curso depois do custo: a conta é do motor (`spendsFromTurn`), e o
// fato é da regra. É o passo que os gestos da ação e a proposta de ataque compartilham.
func turnSpending(s *live.SessionRuntimeState, cost engine.ActionCost) ([]live.SessionFact, error) {
	left, charges, err := spendsFromTurn(s, cost)
	if err != nil || !charges {
		return nil, err
	}
	return live.SpendTurnActions(s, left.Standard, left.Movement, left.ExtraMovement)
}

// ActionFits diz se o custo CABERIA no turno, sem cobrar nada.
//
// Existe para quem precisa RECUSAR o gesto antes de aplicá-lo. Cobrar depois de
// aplicar parece equivalente e não é: a peça pousa na casa nova e a recusa vira
// só uma frase vermelha embaixo do mapa — a mesa lê o erro e vê o movimento
// feito. Medido na tela, e prendido por `TestMovingOnYourTurnSpendsTheMovementAction`.
func (st *Store) ActionFits(ctx context.Context, sessionID int64, cost engine.ActionCost) error {
	state, err := st.State(ctx, sessionID)
	if err != nil {
		return err
	}
	_, _, err = spendsFromTurn(state, cost)
	return err
}

// spendsFromTurn é a decisão que as duas compartilham: o segundo valor diz se a
// cena COBRA — fora de uma cena de ação, nada cabe porque nada custa (p252).
func spendsFromTurn(s *live.SessionRuntimeState, cost engine.ActionCost) (engine.TurnBudget, bool, error) {
	if s == nil || s.Scene == nil || !s.Scene.CountsRounds() {
		return engine.TurnBudget{}, false, nil
	}
	left, err := engine.TurnBudget{
		Standard: s.Scene.StandardLeft, Movement: s.Scene.MovementLeft, ExtraMovement: s.Scene.ExtraMovementLeft,
		OneAction: s.Scene.OneActionOnly,
	}.Spend(cost)
	if err != nil {
		return left, true, fmt.Errorf("%s: %w", whoIsOnTurn(s), err)
	}
	return left, true, nil
}

// whoIsOnTurn nomeia quem ficou sem ação, porque "não sobrou ação neste
// turno" sem sujeito manda procurar em nove linhas da fila.
func whoIsOnTurn(s *live.SessionRuntimeState) string {
	if onTurn := s.EntryOnTurn(); onTurn != nil {
		return onTurn.Label
	}
	return "quem está na vez"
}

// O TURNO DE UM PERSONAGEM, para quem chega pela FICHA.
//
// Conjurar sai da ficha, que não conhece sessão nenhuma: ela pergunta por um
// personagem, e achar a mesa em que ele está é trabalho desta camada — a única
// que conhece as duas.
//
// São DUAS funções pelo mesmo motivo que o `ActionFits` e o `SpendAction`:
// quem precisa RECUSAR o gesto tem de perguntar ANTES de aplicá-lo. Uma
// conjuração recusada por falta de PM depois de a padrão já ter sido cobrada
// tiraria a vez de alguém por uma magia que nunca saiu.
//
// FORA DE UMA CENA DE AÇÃO nenhuma das duas cobra ou recusa (p252), e "não está
// em mesa nenhuma" é o mesmo caso: a ficha aberta sozinha não tem turno.

// CharacterActionFits diz se o gesto caberia agora, sem cobrar nada.
//
// As DUAS perguntas são feitas em ordem, e a ordem é a das frases: primeiro se é
// a hora (`UsableNow`), depois se sobrou (`ActionFits`). Invertida, quem tenta
// agir fora da vez com o turno cheio ouviria "não sobrou ação".
func (st *Store) CharacterActionFits(ctx context.Context, characterID int64, cost engine.ActionCost) error {
	sessionID, moment, inScene, err := st.momentOf(ctx, characterID)
	if err != nil {
		return err
	}
	if !inScene {
		return nil
	}
	if err := engine.UsableNow(cost, moment); err != nil {
		return err
	}
	return st.ActionFits(ctx, sessionID, cost)
}

// ChargeForTheTurn confere se a cobrança da vez `charge` cabe agora (ver GLOSSARY, **cobrança da vez**) e a
// devolve, para quem pede cobrá-la DENTRO da transação em que grava o gesto — a vez cobrada por um gesto que não
// saiu, ou o gesto sem a vez cobrada, seriam as duas metades de um gesto. A ordem das recusas é a das frases: a
// hora e a ação, depois a marca de "uma vez por turno", depois a ação de movimento a mais.
//
//	charge, err := st.ChargeForTheTurn(ctx, 7, engine.TurnCharge{Action: engine.ActionMovement})
func (st *Store) ChargeForTheTurn(
	ctx context.Context, characterID int64, charge engine.TurnCharge,
) (func(context.Context) error, error) {
	if err := st.characterActionOnceFits(ctx, characterID, charge.Action, charge.OnceKey, charge.OnceRefusal); err != nil {
		return nil, err
	}
	if charge.GivesMovement {
		if err := st.characterMovementFits(ctx, characterID); err != nil {
			return nil, err
		}
	}
	return func(ctx context.Context) error {
		if err := st.spendCharacterActionOnce(ctx, characterID, charge.Action, charge.OnceKey, charge.OnceRefusal); err != nil {
			return err
		}
		if !charge.GivesMovement {
			return nil
		}
		return st.giveCharacterMovement(ctx, characterID)
	}, nil
}

// characterActionOnceFits é o `CharacterActionFits` do gesto que também é "uma vez por turno" (ver GLOSSARY,
// **ação da magia**): a marca `onceKey` já gasta na vez dele recusa com `refusal`, antes de rolar. Sem marca, ou
// fora de uma cena de ação, é o `CharacterActionFits`.
func (st *Store) characterActionOnceFits(ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string) error {
	if err := st.CharacterActionFits(ctx, characterID, cost); err != nil || onceKey == "" {
		return err
	}
	sessionID, _, inScene, err := st.momentOf(ctx, characterID)
	if err != nil || !inScene {
		return err
	}
	s, err := st.State(ctx, sessionID)
	if err != nil {
		return err
	}
	if isOnTurn(s, characterID) && live.UsedOncePerRound(s, s.EntryOnTurn().ID, onceKey) {
		return errors.New(refusal)
	}
	return nil
}

// spendCharacterActionOnce cobra do turno o que o gesto FEITO custou e registra a marca `onceKey` na vez dele, na
// MESMA mutação: cobrar a ação e esquecer a marca daria a segunda Fúria da vez de graça.
func (st *Store) spendCharacterActionOnce(ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string) error {
	sessionID, _, inScene, err := st.momentOf(ctx, characterID)
	if err != nil || !inScene {
		return err
	}
	_, err = st.record(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			d := draftOf(s)
			if onceKey != "" && isOnTurn(s, characterID) {
				onTurn := s.EntryOnTurn().ID
				if live.UsedOncePerRound(s, onTurn, onceKey) {
					return nil, errors.New(refusal)
				}
				if err := d.take(live.UseOncePerRound(d.draft, onTurn, onceKey)); err != nil {
					return nil, err
				}
			}
			if err := d.take(turnSpending(d.draft, cost)); err != nil {
				return nil, err
			}
			return d.facts, nil
		})
	return err
}

// momentOf acha a cena de AÇÃO em que este personagem está na fila e monta o instante
// dele. O terceiro valor diz se há cena — sem ela os outros dois não querem
// dizer nada.
//
// A mesa ilegível é "sem cena", pela razão do `characterMoment`: recusar o gesto
// de alguém porque o banco tossiu troca um número errado por uma mesa parada.
func (st *Store) momentOf(ctx context.Context, characterID int64) (int64, engine.ActionMoment, bool, error) {
	tables, err := st.TablesOf(ctx, characterID)
	if err != nil {
		slog.Warn("mesas do personagem não lidas", "character_id", characterID, "err", err)
		return 0, engine.ActionMoment{}, false, nil
	}
	for _, table := range tables {
		if !table.InQueue || !table.CountsRounds {
			continue
		}
		return table.SessionID, st.characterMoment(ctx, characterID, table.OnTurn != nil), true, nil
	}
	return 0, engine.ActionMoment{}, false, nil
}

// isOnTurn diz se a vez em curso é deste personagem.
func isOnTurn(s *live.SessionRuntimeState, characterID int64) bool {
	onTurn := s.EntryOnTurn()
	return onTurn != nil && onTurn.CharacterID != nil && *onTurn.CharacterID == characterID
}

// characterMoment monta o instante do personagem pelo PV e pelas condições da
// ficha — quem decide o que cada uma tira é o `engine.MomentFor`.
//
// Sem porta para a ficha, ou com a leitura falhando, a resposta é DE PÉ. O erro
// pende para o lado de deixar jogar: recusar o gesto de alguém porque o banco
// tossiu troca um número errado por uma mesa parada, e é o mesmo caminho que o
// `payUpkeep` escolheu pela mesma razão.
func (st *Store) characterMoment(ctx context.Context, characterID int64, onTurn bool) engine.ActionMoment {
	standing := engine.ActionMoment{OnTurn: onTurn, CanAct: true, CanReact: true}
	if st.sheet == nil || st.turnEffects == nil {
		return standing
	}
	pools, err := st.sheet.PoolsOf(ctx, []int64{characterID})
	if err != nil {
		return standing
	}
	pool, found := pools[characterID]
	if !found {
		return standing
	}
	conditions, err := st.turnEffects.ConditionsOf(ctx, characterID)
	if err != nil {
		conditions = nil
	}
	return engine.MomentFor(onTurn, pool.HpCurrent, conditions)
}

// Aim guarda em quem o personagem da vez mirou, cobrando a ação de movimento (p234). `alsoSwitches` é o
// interruptor que o gesto liga (a Mira Apurada, p128), vazio em quem não o tem, e ele sai na mesma transação.
func (st *Store) Aim(
	ctx context.Context, sessionID, characterID int64, attackerEntry, targetEntry, alsoSwitches string,
) (*live.SessionRuntimeState, error) {
	clone, err := st.recordWithTheSheet(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(ctx context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			// A MIRA SE CONFERE ANTES DA COBRANÇA: quem tenta mirar fora da vez ouve isso, e não "não sobrou ação".
			aimed, err := live.AimAt(s, attackerEntry, targetEntry)
			if err != nil {
				return nil, err
			}
			d := draftOf(s)
			if err := d.take(turnSpending(d.draft, engine.ActionMovement)); err != nil {
				return nil, err
			}
			if err := d.take(aimed, nil); err != nil {
				return nil, err
			}
			if alsoSwitches != "" {
				if err := sheet.TurnConditionalOn(ctx, st.gestureTx.Queries(ctx), characterID, alsoSwitches); err != nil {
					return nil, err
				}
			}
			return d.facts, nil
		})
	if err != nil {
		return nil, err
	}
	st.wakeTheSheet(ctx, &characterID)
	return clone, nil
}

// characterMovementFits diz se o turno do personagem pode receber uma ação de movimento a mais (a ajuda do
// escudeiro, p54), sem mudar nada. A ação a mais do turno é UMA (`Scene.ExtraMovementLeft`): com ela ainda de pé,
// a segunda é recusada antes de o PM sair, e não somada em silêncio. Fora de uma cena de ação não recusa (p252).
func (st *Store) characterMovementFits(ctx context.Context, characterID int64) error {
	sessionID, _, inScene, err := st.momentOf(ctx, characterID)
	if err != nil || !inScene {
		return err
	}
	s, err := st.State(ctx, sessionID)
	if err != nil {
		return err
	}
	return movementFits(s, characterID)
}

// giveCharacterMovement acende a ação de movimento a mais no turno do personagem. Fora da vez dele, ou fora de uma
// cena de ação, não há turno para recebê-la, e nada muda.
func (st *Store) giveCharacterMovement(ctx context.Context, characterID int64) error {
	sessionID, _, inScene, err := st.momentOf(ctx, characterID)
	if err != nil || !inScene {
		return err
	}
	_, err = st.record(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			if err := movementFits(s, characterID); err != nil {
				return nil, err
			}
			if !isOnTurn(s, characterID) {
				return nil, nil
			}
			return live.GiveExtraMovement(s)
		})
	return err
}

func movementFits(s *live.SessionRuntimeState, characterID int64) error {
	if isOnTurn(s, characterID) && s.Scene.ExtraMovementLeft {
		return fmt.Errorf("%s ainda tem a ação de movimento a mais deste turno: use-a antes de receber outra", whoIsOnTurn(s))
	}
	return nil
}
