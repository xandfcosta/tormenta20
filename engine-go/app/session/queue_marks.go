package session

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
)

// OS GESTOS DA MARCA NA FILA (ver GLOSSARY, **marca na fila**): o mestre marca quem falhou na resistência, tira a
// marca, e rola na linha o dado que se rola na vez dela. A regra — o que se rola, quando, e por quantos turnos — é
// do `live`; aqui estão a vez, as condições da ficha e o dado.

// MarkEntry põe na linha a marca da última magia conjurada que deixa marca.
func (st *Store) MarkEntry(ctx context.Context, sessionID int64, entryID string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantChanged{SessionID: sessionID, EntryID: entryID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.MarkEntry(s, entryID)
		})
}

// UnmarkEntry tira da linha a marca que veio desta origem.
func (st *Store) UnmarkEntry(ctx context.Context, sessionID int64, entryID, source string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantChanged{SessionID: sessionID, EntryID: entryID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.UnmarkEntry(s, entryID, source)
		})
}

// ToggleCondition liga ou desliga uma condição na linha de NPC, que é onde a condição dele mora: a do personagem mora
// na ficha, e quem a troca é o `character.Commands.ToggleBookCondition`. `target` é a criatura por trás da linha, para
// a pergunta de quem pode recebê-la.
//
// A IMUNIDADE só barra o que ENTRA (p228): tirar uma condição de um imune tem de continuar funcionando, senão uma
// marcada antes desta regra ficaria presa na linha para sempre.
//
//	after, err := st.ToggleCondition(ctx, 9, "e1", "abalado", engine.ConditionTarget{Name: "Ogro"})
func (st *Store) ToggleCondition(
	ctx context.Context, sessionID int64, entryID, condition string, target engine.ConditionTarget,
) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantChanged{SessionID: sessionID, EntryID: entryID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			i := live.FindEntryIndex(s, entryID)
			if i < 0 {
				return nil, fmt.Errorf("combatente %q não está na fila", entryID)
			}
			now := s.Initiative[i].Conditions
			toggled := slices.DeleteFunc(slices.Clone(now), func(id string) bool { return id == condition })
			if len(toggled) == len(now) {
				if err := engine.MarkRefusal(condition, target); err != nil {
					return nil, err
				}
				toggled = append(toggled, condition)
			}
			return live.PatchEntry(s, entryID, live.EntryPatch{Conditions: &toggled})
		})
}

// DueRollsOf são os dados que se rolam na vez da linha (`live.DueRolls`), com as condições de onde elas moram: as
// do PC na ficha, as do NPC na linha.
func (st *Store) DueRollsOf(ctx context.Context, entry live.InitiativeEntry) ([]live.DueRoll, error) {
	conditions, err := conditionsOfEntry(ctx, readsConditions(st.sheets), entry)
	if err != nil {
		return nil, err
	}
	return DueRollsWith(entry, conditions), nil
}

// DueRollsWith são os dados que se rolam na vez da linha com estas condições: as marcas, e o dado que o motor diz
// que cada condição rola (`engine.ConditionTurnRolls`). É o único lugar que junta os dois, e a tela da Mesa o chama
// com as condições que ela já desenha.
func DueRollsWith(entry live.InitiativeEntry, conditions []string) []live.DueRoll {
	var fromConditions []live.ConditionDue
	for _, roll := range engine.ConditionTurnRolls(conditions) {
		fromConditions = append(fromConditions, live.ConditionDue{ID: roll.ID, Name: roll.Name, Dice: roll.Dice, Kind: roll.Kind})
	}
	return live.DueRolls(entry, fromConditions)
}

// readsConditions é quem lê as condições de uma ficha: a porta, fora de gesto, ou as fichas do gesto aberto.
type readsConditions interface {
	ConditionsOf(ctx context.Context, charID int64) ([]string, error)
}

// conditionsOfEntry são as condições de uma linha da fila, de onde elas moram: as do PC na ficha, as do NPC na
// linha.
func conditionsOfEntry(ctx context.Context, effects readsConditions, entry live.InitiativeEntry) ([]string, error) {
	if entry.CharacterID == nil {
		return entry.Conditions, nil
	}
	conditions, err := effects.ConditionsOf(ctx, *entry.CharacterID)
	if err != nil {
		return nil, fmt.Errorf("ler as condições de %s: %w", entry.Label, err)
	}
	return conditions, nil
}

// RollDue rola o n-ésimo dado da vez da linha, ou recebe o total que a mesa rolou na mão para cada parcela, e o
// põe na faixa da magia. Só na vez dela: é o momento que o livro diz, e rolar o muco do ogro na vez do anão seria
// a mesa contando um turno que não aconteceu.
//
// CONFERE, ROLA E GRAVA (ADR 0017): o dado se rola uma vez, sobre o que a mesa pedia, e a decisão pergunta de novo o
// que ela pede — se a vez passou ou a marca saiu enquanto ele rolava, recusa.
func (st *Store) RollDue(
	ctx context.Context, sessionID int64, entryID string, n int, fromTheTable []*int, byUserID int64,
	rollDie func(faces int) (int, error),
) (*live.SessionRuntimeState, error) {
	state, err := st.State(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	entry, asked, err := st.dueAsked(ctx, state, entryID, n)
	if err != nil {
		return nil, err
	}
	roll, err := rolledDue(entry, asked, fromTheTable, byUserID, rollDie)
	if err != nil {
		return nil, err
	}
	return st.record(ctx, sessionID, events.AttackRolled{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			_, now, err := st.dueAsked(ctx, s, entryID, n)
			if err != nil {
				return nil, err
			}
			if !reflect.DeepEqual(now, asked) {
				return nil, fmt.Errorf("o dado da vez de %s mudou enquanto era rolado: role de novo", entry.Label)
			}
			return live.RecordRoll(s, roll)
		})
}

// dueAsked é o n-ésimo dado que a mesa pede da linha, que tem de estar na vez.
func (st *Store) dueAsked(ctx context.Context, s *live.SessionRuntimeState, entryID string, n int) (live.InitiativeEntry, live.DueRoll, error) {
	onTurn := s.EntryOnTurn()
	if onTurn == nil || onTurn.ID != entryID {
		return live.InitiativeEntry{}, live.DueRoll{},
			fmt.Errorf("o dado da marca se rola na vez de quem está marcado, e a vez não é da linha %q", entryID)
	}
	due, err := st.DueRollsOf(ctx, *onTurn)
	if err != nil {
		return live.InitiativeEntry{}, live.DueRoll{}, err
	}
	if n < 0 || n >= len(due) {
		return live.InitiativeEntry{}, live.DueRoll{},
			fmt.Errorf("%s tem %d dado(s) na vez, e o pedido foi o %d", onTurn.Label, len(due), n+1)
	}
	return *onTurn, due[n], nil
}

// rolledDue rola as parcelas do dado pedido, ou recebe o total da mão de cada uma, e escreve a faixa.
func rolledDue(
	entry live.InitiativeEntry, asked live.DueRoll, fromTheTable []*int, byUserID int64, rollDie func(faces int) (int, error),
) (live.SpellCastRoll, error) {
	roll := live.SpellCastRoll{
		Kind: live.RollOfTheMark, Who: asked.Who, Source: asked.Source, Moment: asked.At, Target: asked.Target,
		Save: asked.Save, DC: asked.DC, ByUserID: byUserID, Bonuses: asked.Bonuses,
	}
	if asked.Condition != "" {
		roll.Kind, roll.Condition = live.RollOfTheCondition, asked.Condition
	}
	if entry.CharacterID != nil {
		roll.CharacterID = *entry.CharacterID
	}
	for i, part := range asked.Parts {
		dice, err := engine.ParseDiceSum(part.Dice)
		if err != nil {
			return live.SpellCastRoll{}, err
		}
		var told *int
		if i < len(fromTheTable) {
			told = fromTheTable[i]
		}
		rolls, total, err := dice.RollOrTake(told, rollDie)
		if err != nil {
			return live.SpellCastRoll{}, err
		}
		// O DADO DO CONFUSO diz o que o resultado manda, pela tabela da condição (p394).
		note := part.Note
		if outcome := engine.ConditionRollSays(asked.ConditionID, total); outcome != "" {
			note = outcome
		}
		roll.Parts = append(roll.Parts, live.SpellCastPart{
			Dice: part.Dice, Kind: part.Kind, Note: note, Rolls: rolls, Total: total, ByHand: told != nil,
		})
	}
	return roll, nil
}
