package campaign

import (
	"context"
	"encoding/json"
	"fmt"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O COMANDO DA CAMPANHA DECIDE SOBRE A CAMPANHA REFEITA DA LINHA DO TEMPO, como o da ficha (ver ADR 0004): se o NPC
// existe, se a regra existe, se o personagem está sentado, qual convite vale. As tabelas são a projeção, para a
// leitura desenhar a campanha.
//
// A AUTORIZAÇÃO não: quem é o dono continua sendo perguntado ao `session.Access`, a trava única da campanha e da
// sessão. Ela roda dentro da mesma transação, e a projeção que ela lê muda junto do fato.

// portraitEvery é de quantos em quantos fatos a campanha ganha um retrato. É o mesmo intervalo da ficha: a
// campanha muda bem menos, e o retrato dela, com as cenas dos lugares, é o maior dos dois.
const portraitEvery = 50

// CampaignState é a campanha refeita da linha do tempo. `Position` é o último fato que a campanha do comando já
// tem: é por ela que o retrato sabe quando sai.
type CampaignState struct {
	ID       int64
	Position int64
	db.RowState
}

// ApplyCampaignFact aplica à campanha refeita um fato gravado em `recordedAt`, pelas mesmas mudanças de linha que
// a projeção grava nas tabelas.
func ApplyCampaignFact(state *CampaignState, fact any, recordedAt string) error {
	if rows, starts := campaignStartingRows(fact); starts {
		if err := state.Start(rows); err != nil {
			return err
		}
		return state.idFromStart()
	}
	changed, ok := fact.(campaignFact)
	if !ok {
		return fmt.Errorf("o fato %T não é da campanha", fact)
	}
	for _, change := range changed.rowChanges(state.ID, recordedAt) {
		if err := state.Apply(change); err != nil {
			return fmt.Errorf("aplicar o fato %s: %w", changed.FactKind(), err)
		}
	}
	return nil
}

// idFromStart acha a campanha na linha de `campaigns` do fato que a traz inteira.
func (s *CampaignState) idFromStart() error {
	for key := range s.Rows["campaigns"] {
		var id struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal([]byte(key), &id); err != nil {
			return fmt.Errorf("ler a chave %s da campanha: %w", key, err)
		}
		s.ID = id.ID
		return nil
	}
	return fmt.Errorf("o começo da campanha não tem a linha de campaigns")
}

// rebuiltCampaignKey é a chave da campanha refeita que o comando guarda (`journal.KeepInGesture`).
type rebuiltCampaignKey int64

// loadCampaignState é a campanha refeita da linha do tempo, uma vez por comando: todo decisor do comando age sobre
// a que o primeiro refez, que o funil (`appendToCampaign`) mantém em dia a cada fato gravado.
func loadCampaignState(ctx context.Context, q *sqlcgen.Queries, campaignID int64) (*CampaignState, error) {
	if state, kept := journal.KeptInGesture[*CampaignState](ctx, rebuiltCampaignKey(campaignID)); kept {
		return state, nil
	}
	recorded, err := journal.TimelineFromLastStart(ctx, q, journal.CampaignTimeline(campaignID),
		wholeCampaignFactKinds...)
	if err != nil {
		return nil, err
	}
	if len(recorded) == 0 {
		return nil, fmt.Errorf("a campanha %d não tem linha do tempo para o comando refazer; ela começa ao abrir, "+
			"ou na gênese do boot", campaignID)
	}
	state := &CampaignState{}
	for _, fact := range recorded {
		decoded, err := DecodeCampaignFact(fact.Kind, fact.Payload)
		if err != nil {
			return nil, fmt.Errorf("refazer a campanha %d: %w", campaignID, err)
		}
		if err := ApplyCampaignFact(state, decoded, fact.RecordedAt); err != nil {
			return nil, fmt.Errorf("refazer a campanha %d no fato %d (%s): %w", campaignID, fact.Position,
				fact.Kind, err)
		}
		state.Position = fact.Position
	}
	journal.KeepInGesture(ctx, rebuiltCampaignKey(campaignID), state)
	return state, nil
}

// follow aplica à campanha os fatos que o comando acabou de gravar, para o resto do comando decidir sobre ela.
func (s *CampaignState) follow(recordedAt string, facts ...journal.Fact) error {
	for _, fact := range facts {
		if err := ApplyCampaignFact(s, fact, recordedAt); err != nil {
			return fmt.Errorf("seguir o fato %s na campanha %d: %w", fact.FactKind(), s.ID, err)
		}
		s.Position++
	}
	return nil
}

// campaign é a linha da campanha: o dono e o convite que vale.
func (s *CampaignState) campaign() (sqlcgen.Campaign, error) {
	row, found, err := db.RowOf[sqlcgen.Campaign](&s.RowState, "campaigns", map[string]any{"id": s.ID})
	if err == nil && !found {
		err = fmt.Errorf("a campanha refeita %d não tem a linha de campaigns", s.ID)
	}
	return row, err
}

// npc é o NPC `id` do elenco; `false` quando ele não é desta campanha.
func (s *CampaignState) npc(id int64) (sqlcgen.CampaignCreature, bool, error) {
	return db.RowOf[sqlcgen.CampaignCreature](&s.RowState, "campaign_creatures", map[string]any{"id": id})
}

// tableRule é a regra da mesa `id`; `false` quando ela não é desta campanha.
func (s *CampaignState) tableRule(id string) (sqlcgen.CampaignRule, bool, error) {
	return db.RowOf[sqlcgen.CampaignRule](&s.RowState, "campaign_rules", map[string]any{"id": id})
}

// hasTableImprovement diz se a melhoria da mesa `id` é desta campanha.
func (s *CampaignState) hasTableImprovement(id string) bool {
	_, found := s.Rows["campaign_improvements"][rowKey(id)]
	return found
}

// seats diz se o personagem é membro desta campanha.
func (s *CampaignState) seats(characterID int64) (bool, error) {
	members, err := db.RowsOf[sqlcgen.CampaignMember](&s.RowState, "campaign_members")
	if err != nil {
		return false, err
	}
	for _, member := range members {
		if member.Characterid == characterID {
			return true, nil
		}
	}
	return false, nil
}

// placeNamed é o lugar do acervo com este nome; `false` quando não há.
func (s *CampaignState) placeNamed(name string) (sqlcgen.CampaignPlace, bool, error) {
	places, err := db.RowsOf[sqlcgen.CampaignPlace](&s.RowState, "campaign_places")
	if err != nil {
		return sqlcgen.CampaignPlace{}, false, err
	}
	for _, place := range places {
		if place.Name == name {
			return place, true, nil
		}
	}
	return sqlcgen.CampaignPlace{}, false, nil
}

// place é o lugar `id` do acervo; `false` quando ele não é desta campanha.
func (s *CampaignState) place(id int64) (sqlcgen.CampaignPlace, bool, error) {
	return db.RowOf[sqlcgen.CampaignPlace](&s.RowState, "campaign_places", map[string]any{"id": id})
}

// hasPlace diz se o lugar `id` é do acervo desta campanha.
func (s *CampaignState) hasPlace(id int64) bool {
	_, found := s.Rows["campaign_places"][rowKey(id)]
	return found
}

// rowKey é a chave `{"id": …}` na forma em que o estado refeito a guarda.
func rowKey(id any) string {
	key, _ := json.Marshal(map[string]any{"id": id})
	return string(key)
}
