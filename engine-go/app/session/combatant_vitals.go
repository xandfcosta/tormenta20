package session

import (
	"context"
	"fmt"

	"t20engine/app/character"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
)

// O PV E O PM DO COMBATENTE, e a divisa que decide onde eles moram.
//
// Todo gesto daqui faz a mesma pergunta antes de agir: "há ficha atrás desta linha?". Com ficha, o PV e o PM moram na
// ficha, e a linha não os guarda (`live.LeaveVitalsToTheSheets`); sem ficha, a linha é o registro.
//
// O resto do `store.go` é a fila e a cena: quem entra, de quem é a vez, que cena está no ar.

// decideWithSheets é o gesto que muda a sessão e as fichas dela: `decide` recebe as duas, abertas fora da transação, e
// tudo entra num commit só.
func (st *Store) decideWithSheets(ctx context.Context, sessionID int64, ev events.Event,
	decide func(*live.SessionRuntimeState, *character.OpenSheets) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	return st.decideWithSheetsBeside(ctx, sessionID, ev,
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, Beside, error) {
			facts, err := decide(s, sheets)
			return facts, nil, err
		})
}

// decideWithSheetsBeside é o `decideWithSheets` do gesto que também grava FORA das duas, o mapa por exemplo, no mesmo
// commit. As fichas se abrem AQUI, a cada decisão: a que se repete sobre as fichas da anterior perderia para a mesma
// gravação até desistir.
func (st *Store) decideWithSheetsBeside(ctx context.Context, sessionID int64, ev events.Event,
	decide func(*live.SessionRuntimeState, *character.OpenSheets) ([]live.SessionFact, Beside, error),
) (*live.SessionRuntimeState, error) {
	return st.DecideWith(ctx, sessionID, ev,
		func(s *live.SessionRuntimeState) ([]live.SessionFact, Beside, error) {
			sheets := st.openSheets()
			facts, recordBeside, err := decide(s, sheets)
			if err != nil || recordBeside == nil {
				return facts, sheets.Record, err
			}
			return facts, func(ctx context.Context) error {
				if err := sheets.Record(ctx); err != nil {
					return err
				}
				return recordBeside(ctx)
			}, nil
		})
}

// CorrectEntry corrige à mão a iniciativa e o PV de quem já está na fila. A linha sem barra de PV só muda a
// iniciativa: inventar um PV para ela seria criar um poço que ninguém deu. O PV é um TOTAL, e por isso não drena os
// temporários.
func (st *Store) CorrectEntry(ctx context.Context, sessionID int64, entryID string, initiative int, hpCurrent int64) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, vitalsEvent(sessionID, entryID, st.CharacterIDOf(ctx, sessionID, entryID)),
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.PatchEntry(d.draft, entryID, live.EntryPatch{Initiative: &initiative})); err != nil {
				return nil, err
			}
			// Pelo id, e não pela posição: a iniciativa nova reordenou a fila.
			row := d.draft.Initiative[live.FindEntryIndex(d.draft, entryID)]
			switch {
			case row.CharacterID != nil:
				return d.facts, setsTheHitPoints(ctx, sheets, *row.CharacterID, hpCurrent)
			case row.HpMax == nil:
				return d.facts, nil
			}
			if err := d.take(live.SetEntryVitals(d.draft, entryID, &hpCurrent, nil, hpFloorOf(d.draft, entryID))); err != nil {
				return nil, err
			}
			return d.facts, nil
		})
}

// setsTheHitPoints crava o PV da ficha (`sheet.Decision.SetHitPoints`).
func setsTheHitPoints(ctx context.Context, sheets *character.OpenSheets, characterID, hpCurrent int64) error {
	decision, dto, err := sheets.Sheet(ctx, characterID)
	if err != nil {
		return err
	}
	return decision.SetHitPoints(&dto, hpCurrent)
}

// shiftsTheSheet move o PV e o PM da ficha por uma diferença. É CORREÇÃO, e não gasto: o ±PM mexe no poço de verdade
// (decisão do dono), porque drenar a poça temporária faria o "−5" do mestre não fazer o que ele quer. Quem gasta passa
// pelo `chargesMana`. `nonLethal` diz quanto da PERDA não conta para sangrar nem para morrer (p236).
func shiftsTheSheet(
	ctx context.Context, sheets *character.OpenSheets, characterID int64, hpDelta, mpDelta *int64, nonLethal int64,
) error {
	decision, dto, err := sheets.Sheet(ctx, characterID)
	if err != nil {
		return err
	}
	_, err = decision.ShiftVitals(&dto, hpDelta, mpDelta, nonLethal)
	return err
}

// DeltaVitals move os vitais de uma entrada da fila: na ficha, quando há personagem atrás dela — o dano drena os PV
// temporários —, e na própria linha, quando é NPC.
func (st *Store) DeltaVitals(ctx context.Context, sessionID int64, entryID string, hpDelta, mpDelta *int64, nonLethal int64) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, vitalsEvent(sessionID, entryID, st.CharacterIDOf(ctx, sessionID, entryID)),
		func(s *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			return shiftsTheEntry(ctx, s, sheets, entryID, hpDelta, mpDelta, nonLethal)
		})
}

// shiftsTheEntry decide a diferença de vitais de quem está na linha `entryID`: a ficha a guarda, e só a do NPC é fato
// da sessão.
func shiftsTheEntry(
	ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets, entryID string,
	hpDelta, mpDelta *int64, nonLethal int64,
) ([]live.SessionFact, error) {
	if live.FindEntryIndex(s, entryID) < 0 {
		return nil, fmt.Errorf("o combatente %q não está na fila", entryID)
	}
	if characterID := characterBehind(s, entryID); characterID != nil {
		return nil, shiftsTheSheet(ctx, sheets, *characterID, hpDelta, mpDelta, nonLethal)
	}
	return live.ShiftEntryVitals(s, entryID, hpDelta, mpDelta, hpFloorOf(s, entryID))
}

// hitPointsOf é o PV de quem está na linha, como ele está no gesto: o da ficha, quando há uma, ou o da linha, nulo no
// NPC sem barra.
func hitPointsOf(
	ctx context.Context, s *live.SessionRuntimeState, sheets *character.OpenSheets, entryID string,
) (*int64, error) {
	at := live.FindEntryIndex(s, entryID)
	if at < 0 {
		return nil, nil
	}
	characterID := s.Initiative[at].CharacterID
	if characterID == nil {
		return s.Initiative[at].HpCurrent, nil
	}
	_, dto, err := sheets.Sheet(ctx, *characterID)
	return &dto.HpCurrent, err
}

// chargesMana cobra o PM que `what` pede e devolve o recibo de onde cada ponto saiu. Ele CONFERE antes de cobrar, na
// ficha do gesto: o poço tem piso em zero, e sem a pergunta o gasto que não cabe sairia de graça. O gasto do golpe e o
// do disparo passam por aqui para nenhum esquecê-la.
//
//	receipt, err := chargesMana(ctx, sheets, 7, 2, "o golpe") // "o golpe pede 2 PM, e sobram 1"
func chargesMana(
	ctx context.Context, sheets *character.OpenSheets, characterID int64, pm int, what string,
) (sheet.PoolReceipt, error) {
	decision, dto, err := sheets.Sheet(ctx, characterID)
	if err != nil {
		return sheet.PoolReceipt{}, fmt.Errorf("ler o PM que %s pede: %w", what, err)
	}
	if available := dto.ManaAvailable(); int64(pm) > available {
		return sheet.PoolReceipt{}, fmt.Errorf("%s pede %d PM, e sobram %d", what, pm, available)
	}
	_, receipt, err := decision.SpendMana(&dto, pm)
	if err != nil {
		return sheet.PoolReceipt{}, fmt.Errorf("cobrar o PM que %s pede: %w", what, err)
	}
	return receipt, nil
}

// DeltaCharacterVitals move os vitais de um PERSONAGEM, esteja ele na fila ou
// não.
//
// O irmão dele, o `DeltaVitals`, entra pela ENTRADA da fila, e é o caminho do
// COMBATE. Este entra pelo personagem, e é o caminho do ELENCO — onde metade da
// gente não tem linha na iniciativa durante a maior parte da sessão, que é a
// razão de o elenco existir separado da fila.
func (st *Store) DeltaCharacterVitals(ctx context.Context, sessionID, characterID int64, hpDelta, mpDelta *int64, nonLethal int64) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, vitalsEvent(sessionID, "", &characterID),
		func(_ *live.SessionRuntimeState, sheets *character.OpenSheets) ([]live.SessionFact, error) {
			return nil, shiftsTheSheet(ctx, sheets, characterID, hpDelta, mpDelta, nonLethal)
		})
}

// RefreshCharacterVitals é a mesa com o PV e o PM de quem tem ficha, lidos dela agora: o máximo e o atual. É a leitura de
// quem DESENHA a fila; o `State` devolve a mesa como ela é guardada, sem eles.
//
// A FICHA QUE NÃO SE LÊ É ERRO, e não um número velho: a mesa escolheria alvo e cura por um PV que não existe. O NPC
// digitado fica como está, porque a linha dele é o registro.
func (st *Store) RefreshCharacterVitals(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	fresh, err := st.State(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	ids := uniqueCharacterIDs(fresh)
	if len(ids) == 0 {
		return fresh, nil
	}
	pools, err := st.poolsOf(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reler os poços da sessão %d: %w", sessionID, err)
	}
	// NA CÓPIA, e nada se grava: a leitura não escreve.
	for i := range fresh.Initiative {
		e := &fresh.Initiative[i]
		if e.CharacterID == nil {
			continue
		}
		if pool, ok := pools[*e.CharacterID]; ok {
			e.HpMax, e.HpCurrent = live.PtrInt64(pool.HpMax), live.PtrInt64(pool.HpCurrent)
			e.MpMax, e.MpCurrent = live.PtrInt64(pool.MpMax), live.PtrInt64(pool.MpCurrent)
		}
	}
	return fresh, nil
}

func uniqueCharacterIDs(s *live.SessionRuntimeState) []int64 {
	seen := map[int64]bool{}
	ids := []int64{}
	for _, e := range s.Initiative {
		if e.CharacterID != nil && !seen[*e.CharacterID] {
			seen[*e.CharacterID] = true
			ids = append(ids, *e.CharacterID)
		}
	}
	return ids
}

func vitalsEvent(sessionID int64, entryID string, charID *int64) events.VitalsChanged {
	ev := events.VitalsChanged{SessionID: sessionID, EntryID: entryID}
	if charID != nil {
		ev.CharacterID = *charID
	}
	return ev
}
