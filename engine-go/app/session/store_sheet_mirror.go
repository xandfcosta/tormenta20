package session

import (
	"context"
	"fmt"

	"t20engine/domain/live"
	"t20engine/infra/events"
)

// O QUE A FILA ESPELHA DA FICHA, e a divisa que decide quem é a fonte.
//
// É a segunda razão de mudar do `store.go`, e ela tem nome: toda mutação aqui
// faz a MESMA pergunta antes de agir — "há ficha atrás desta linha?". Com
// ficha, quem manda é a ficha e a fila ESPELHA o resultado; sem, a linha é a
// fonte, porque ficha ele não tem.
//
// Escrever só num dos dois daria o caso do NPC certo e o do PC errado EM
// SILÊNCIO, que é exatamente a divergência que a fila espelhada existe para não
// ter — e é a razão de o regime não aplicar nada por conta própria (ALE-364).
//
// O resto do `store.go` é a FILA e a CENA: quem entra, de quem é a vez, que
// cena está no ar. Aquilo não pergunta pela ficha em lugar nenhum.

// openSheets abre as fichas de um gesto, ou nada quando a loja não tem porta para elas (a bancada sem ficha).
func (st *Store) openSheets() live.GestureSheets {
	if st.turnEffects == nil {
		return nil
	}
	return st.turnEffects.OpenSheets()
}

// decideWithSheets é o gesto que muda a sessão e as fichas dela: `decide` recebe as duas, abertas fora da transação, e
// tudo entra num commit só.
func (st *Store) decideWithSheets(ctx context.Context, sessionID int64, ev events.Event,
	decide func(*live.SessionRuntimeState, live.GestureSheets) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	return st.DecideWith(ctx, sessionID, ev,
		func(s *live.SessionRuntimeState) ([]live.SessionFact, Beside, error) {
			sheets := st.openSheets()
			facts, err := decide(s, sheets)
			if sheets == nil {
				return facts, nil, err
			}
			return facts, sheets.Record, err
		})
}

// CorrectEntry corrige à mão a iniciativa e o PV de quem já está na fila. A linha sem barra de PV só muda a
// iniciativa: inventar um PV para ela seria criar um poço que ninguém deu. O PV é um TOTAL, e por isso não drena os
// temporários.
func (st *Store) CorrectEntry(ctx context.Context, sessionID int64, entryID string, initiative int, hpCurrent int64) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, vitalsEvent(sessionID, entryID, st.CharacterIDOf(ctx, sessionID, entryID)),
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := d.take(live.PatchEntry(d.draft, entryID, live.EntryPatch{Initiative: &initiative})); err != nil {
				return nil, err
			}
			// Pelo id, e não pela posição: a iniciativa nova reordenou a fila.
			row := d.draft.Initiative[live.FindEntryIndex(d.draft, entryID)]
			if row.HpMax == nil {
				return d.facts, nil
			}
			hp, mp := &hpCurrent, (*int64)(nil)
			if row.CharacterID != nil {
				var err error
				if hp, mp, err = sheets.SetVitals(ctx, *row.CharacterID, hp, nil); err != nil {
					return nil, err
				}
			}
			if err := d.take(FlooredVitals(d.draft, entryID, hp, mp)); err != nil {
				return nil, err
			}
			return d.facts, nil
		})
}

// DeltaVitals move os vitais de uma entrada. Se há personagem atrás dela, quem
// manda é a FICHA: o delta é aplicado na linha do personagem (dano drenando PV
// temporários, como o endpoint de dano) e a entrada espelha o resultado. NPC não
// tem ficha — ali o rastreador é o registro.
func (st *Store) DeltaVitals(ctx context.Context, sessionID int64, entryID string, hpDelta, mpDelta *int64, nonLethal int64) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, vitalsEvent(sessionID, entryID, st.CharacterIDOf(ctx, sessionID, entryID)),
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			at := live.FindEntryIndex(s, entryID)
			if at < 0 {
				return nil, fmt.Errorf("o combatente %q não está na fila", entryID)
			}
			if characterID := s.Initiative[at].CharacterID; characterID != nil {
				return shiftSheetAndRow(ctx, s, sheets, *characterID, hpDelta, mpDelta, nonLethal)
			}
			return live.ShiftEntryVitals(s, entryID, hpDelta, mpDelta, hpFloorOf(s, entryID))
		})
}

// DeltaCharacterVitals move os vitais de um PERSONAGEM, esteja ele na fila ou
// não.
//
// O irmão dele, o `DeltaVitals`, entra pela ENTRADA da fila, e é o caminho do
// COMBATE. Este entra pelo personagem, e é o caminho do ELENCO — onde metade da
// gente não tem linha na iniciativa durante a maior parte da sessão, que é a
// razão de o elenco existir separado da fila.
//
// Quem manda é a FICHA nos dois, e é isso que impede as duas telas de
// divergirem sobre o mesmo herói.
func (st *Store) DeltaCharacterVitals(ctx context.Context, sessionID, characterID int64, hpDelta, mpDelta *int64, nonLethal int64) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, vitalsEvent(sessionID, "", &characterID),
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			return shiftSheetAndRow(ctx, s, sheets, characterID, hpDelta, mpDelta, nonLethal)
		})
}

// shiftSheetAndRow move os vitais da ficha e espelha o resultado na linha dela. Fora da fila não há o que espelhar, e
// a ficha é a única a mudar: no elenco, estar fora da iniciativa é o caso comum, e não uma falha.
func shiftSheetAndRow(
	ctx context.Context, s *live.SessionRuntimeState, sheets live.GestureSheets, characterID int64,
	hpDelta, mpDelta *int64, nonLethal int64,
) ([]live.SessionFact, error) {
	hp, mp, err := sheets.ShiftVitals(ctx, characterID, hpDelta, mpDelta, nonLethal)
	if err != nil {
		return nil, err
	}
	for _, row := range s.Initiative {
		if row.CharacterID != nil && *row.CharacterID == characterID {
			return FlooredVitals(s, row.ID, hp, mp)
		}
	}
	return nil, nil
}

// RefreshCharacterVitals repergunta o POÇO INTEIRO — máximo e atual — de toda
// entrada que tem personagem atrás.
//
// ELA DEVOLVE ERRO desde a ALE-373: era "melhor esforço", logava a piscada do
// banco e devolvia o instantâneo que tinha. O instantâneo que ela devolvia
// nessa hora era o da memória, com os poços de antes — a mesa lia números
// velhos achando que eram os de agora.
//
// # O atual TAMBÉM, e é isso que a ALE-358 consertou
//
// Ela chamava-se `RefreshCharacterMaxes` e refrescava só os tetos, com o atual
// declarado intocável. O efeito: sete gestos mudam o poço de um personagem e só
// DOIS contavam à fila — o dano pela própria fila e o mestre descansando o
// grupo. Os outros cinco são os da FICHA, e um jogador que bebesse uma poção,
// apanhasse pelo próprio crachá, conjurasse ou entrasse em Fúria deixava o
// mestre escolhendo alvo por um PV que não existia mais.
//
// # Por que sobrescrever é seguro
//
// Porque a entrada com personagem atrás NUNCA foi a autoridade sobre o atual: o
// `DeltaVitals` e o `CorrectEntry` dizem, com todas as letras, que *"quem manda é
// a FICHA"* — eles escrevem nela e a linha espelha. A linha é o espelho, e
// espelho se redesenha.
//
// Quem NÃO tem personagem atrás — o NPC digitado — é pulado, e ali o rastreador
// continua sendo o registro. É a mesma fronteira que os dois gestos acima usam.
//
// # E o aparo some junto
//
// Havia um `clampCurrentTo` aqui para o caso de o máximo ENCOLHER com o atual
// acima dele. Ele deixou de ter caso: o atual vem do poço derivado, que é
// `máximo − dano` e já nasce na faixa (ALE-355).
func (st *Store) RefreshCharacterVitals(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	// UMA LEITURA DA MESA: ela vem do banco, e a cópia é desta pergunta — não há o que reler depois de
	// buscar os poços, nem trava a segurar entre as duas buscas.
	fresh, err := st.State(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	ids := uniqueCharacterIDs(fresh)
	if len(ids) == 0 {
		return fresh, nil
	}
	pools, err := st.sheet.PoolsOf(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("reler os poços da sessão %d: %w", sessionID, err)
	}
	// O ESPELHO É REFEITO NA CÓPIA, e não gravado: a leitura não escreve (o CQRS da Mesa, ALE-639). Quem
	// muda o poço de uma ficha escreve NA FICHA e espelha no próprio gesto (`DeltaVitals`, `CorrectEntry`);
	// a Mesa que desenha só precisa do espelho de agora, e o retrato guardado não depende dele — gravá-lo a
	// cada leitura era uma escrita sem evento num `GET`.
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
