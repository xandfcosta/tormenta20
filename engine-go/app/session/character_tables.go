package session

import (
	"context"
	"fmt"
	"log/slog"

	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// CharacterTable é uma sessão não encerrada de uma campanha do personagem, com o que ele é nela.
type CharacterTable struct {
	CampaignID int64
	SessionID  int64
	// Started diz que a sessão começou. A rolagem e a proposta só vão à que começou; a vez se cobra também na
	// planejada, onde o mestre monta a fila e roda a cena antes de começar.
	Started bool
	// InQueue diz que ele tem linha na fila de iniciativa.
	InQueue bool
	// OnTurn é a linha da vez, quando a vez é dele; nula quando não é, e fora de combate.
	OnTurn *live.InitiativeEntry
	// CountsRounds diz que a cena em curso é de ação: fora dela nada cabe porque nada custa (p252).
	CountsRounds bool
}

// TablesOf responde em que mesa este personagem está, e se é a vez dele: cada sessão não encerrada das campanhas
// dele. Cobrar a vez, pôr a rolagem e propor filtram esta mesma resposta.
//
// PELA CAMPANHA e não pela FILA: um teste se rola fora de combate o tempo todo — a Percepção que abre a cena vem
// antes de haver cena —, e a sessão onde ele ainda não tem linha na iniciativa é mesa dele do mesmo jeito.
//
//	tables, err := st.TablesOf(ctx, 7)
func (st *Store) TablesOf(ctx context.Context, characterID int64) ([]CharacterTable, error) {
	q := st.gestureTx.Queries(ctx)
	campaigns, err := q.ListCampaignsForCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler as campanhas do personagem %d: %w", characterID, err)
	}
	var tables []CharacterTable
	for _, campaign := range campaigns {
		// `Campaignid` E NÃO `ID`: a consulta devolve a linha de `campaign_members`, e o `ID` dela é o da linha de
		// elenco. O campo errado pede as sessões de outra campanha, e a rolagem some sem erro.
		sessions, err := q.ListSessions(ctx, campaign.Campaignid)
		if err != nil {
			return nil, fmt.Errorf("ler as sessões da campanha %d: %w", campaign.Campaignid, err)
		}
		for _, row := range sessions {
			if row.Status == live.StatusEnded {
				continue
			}
			state, err := st.State(ctx, row.ID)
			if err != nil {
				return nil, err
			}
			tables = append(tables, tableOf(campaign.Campaignid, row.ID, row.Status == live.StatusActive, state, characterID))
		}
	}
	return tables, nil
}

// tableOf lê na sessão o que o personagem é nela.
func tableOf(campaignID, sessionID int64, started bool, s *live.SessionRuntimeState, characterID int64) CharacterTable {
	table := CharacterTable{CampaignID: campaignID, SessionID: sessionID, Started: started}
	if s == nil {
		return table
	}
	table.CountsRounds = s.CountsRounds()
	for _, entry := range s.Initiative {
		if entry.CharacterID != nil && *entry.CharacterID == characterID {
			table.InQueue = true
		}
	}
	if isOnTurn(s, characterID) {
		onTurn := *s.EntryOnTurn()
		table.OnTurn = &onTurn
	}
	return table
}

// settledTable é o que o gesto da ficha decidiu numa mesa do personagem, à espera do commit dele.
type settledTable struct {
	sessionID int64
	decidedOn *RebuiltSession
	facts     []live.SessionFact
	events    []events.Event
}

// SettleOnTheTables decide o que um gesto da ficha faz nas mesas do personagem, e devolve a gravação, para o comando
// fazê-la na transação dele: a cobrança da vez (`charge`, nula no gesto que não gasta), na cena de ação em que ele está
// na fila, e a rolagem informada (`roll`, nula no que não rola), em cada sessão COMEÇADA — na planejada ninguém joga
// ainda.
//
// AS DUAS SE DECIDEM JUNTAS, e não uma por método: a mesa que cobra costuma ser a que mostra, e a segunda gravação
// acharia a sessão mudada pela primeira. A mesa que andou desde a decisão recusa com `journal.ErrTimelineMoved`, e o
// comando da ficha decide tudo de novo.
//
// O ERRO DE LER AS MESAS É ENGOLIDO, com log: a ficha rola sozinha e mostra o número a quem está olhando, e uma
// campanha ilegível não pode transformar um teste de perícia numa recusa. O erro na mesa lida volta.
//
//	record, err := st.SettleOnTheTables(ctx, 7, &engine.TurnCharge{Action: engine.ActionStandard}, live.SpellCastRoll{Who: "Kael"})
func (st *Store) SettleOnTheTables(
	ctx context.Context, characterID int64, charge *engine.TurnCharge, roll live.InformedRoll,
) (func(context.Context) error, error) {
	tables, err := st.TablesOf(ctx, characterID)
	if err != nil {
		slog.Warn("mesas do personagem não lidas; o gesto fica só na ficha", "character_id", characterID, "err", err)
	}
	var settled []settledTable
	for _, table := range tables {
		charges := charge != nil && table.InQueue && table.CountsRounds
		shows := roll != nil && table.Started
		if !charges && !shows {
			continue
		}
		decided := settledTable{sessionID: table.SessionID}
		if decided.decidedOn, err = st.snapshots.Load(ctx, table.SessionID); err != nil {
			return nil, err
		}
		d := draftOf(decided.decidedOn.Live)
		if charges {
			if err := st.chargesTheTurn(ctx, d, characterID, *charge); err != nil {
				return nil, err
			}
			// A VEZ É UMA: a primeira cena de ação em que ele está cobra, e as outras não.
			charge = nil
			decided.events = append(decided.events, events.TurnAdvanced{SessionID: table.SessionID})
		}
		if shows {
			if err := d.take(live.RecordRoll(d.draft, roll)); err != nil {
				return nil, err
			}
			decided.events = append(decided.events, events.AttackRolled{SessionID: table.SessionID})
		}
		decided.facts = d.facts
		settled = append(settled, decided)
	}
	return func(ctx context.Context) error {
		for _, table := range settled {
			if _, err := st.lockedGesture(ctx, table.sessionID, func(ctx context.Context) (*live.SessionRuntimeState, error) {
				return st.snapshots.Record(ctx, table.sessionID, table.decidedOn, table.facts)
			}); err != nil {
				return err
			}
			for _, ev := range table.events {
				journal.Publish(ctx, st.bus, ev)
			}
		}
		return nil
	}, nil
}

// CharacterHasAttackInProgress diz se o personagem tem, numa sessão começada das mesas dele, um ataque proposto que
// ainda não acabou: RPG é jogo de turno, e quem propôs um ataque não faz outra coisa até ele acabar (decisão do
// dono). O erro de ler sobe: sem saber, o gesto que depende desta resposta não pode seguir.
//
//	attacking, err := st.CharacterHasAttackInProgress(ctx, 7)
func (st *Store) CharacterHasAttackInProgress(ctx context.Context, characterID int64) (bool, error) {
	tables, err := st.TablesOf(ctx, characterID)
	if err != nil {
		return false, err
	}
	for _, table := range tables {
		if !table.Started {
			continue
		}
		state, err := st.State(ctx, table.SessionID)
		if err != nil {
			return false, err
		}
		if live.HoldsTheCharacter(state, characterID) {
			return true, nil
		}
	}
	return false, nil
}
