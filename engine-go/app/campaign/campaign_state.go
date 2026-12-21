package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/app/session"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O COMANDO DA CAMPANHA DECIDE SOBRE A CAMPANHA REFEITA DA LINHA DO TEMPO, como o da ficha (ver ADR 0004): se o NPC
// existe, se a regra existe, se o personagem está sentado, qual convite vale. As tabelas são a projeção, para a
// leitura desenhar a campanha.
//
// A AUTORIZAÇÃO TAMBÉM: o comando confere o dono nessa mesma campanha refeita (`ownedCampaign`), e não na projeção,
// para a trava e a decisão olharem o mesmo estado. A REGRA da trava é uma só, a do `session.OwnerRefusal`, que a
// tela aplica à projeção para decidir a resposta.

// campaignRecorder é o registro da linha do tempo da campanha (`journal.Recorder`): o que é só da campanha — como
// ela começa, como se lê, se aplica e se projeta um fato dela — e o resto é o mesmo da ficha.
var campaignRecorder = journal.Recorder[*CampaignState]{
	What:       "a campanha",
	StartedBy:  "a abertura ou a gênese do boot",
	Timeline:   journal.CampaignTimeline,
	StartKinds: wholeCampaignFactKinds,
	New:        func() *CampaignState { return &CampaignState{} },
	Decode:     DecodeCampaignFact,
	Apply:      ApplyCampaignFact,
	Project:    projectCampaignFact,
	Portrait:   func(s *CampaignState) journal.Fact { return CampaignPortrait{Rows: s.Snapshot()} },
}

// CampaignState é a campanha refeita da linha do tempo, com a posição dela que já tem (`journal.Seen`), que a
// gravação confere.
type CampaignState struct {
	ID int64
	db.RowState
	journal.Seen
}

// decideOnCampaign é o comando da campanha que grava na linha do tempo dela: refaz a campanha, confere o dono nela
// (`ownedCampaign`) e a entrega a `decide`, que decide e grava sobre ela. Se a linha do tempo andou entre a decisão e
// a gravação, a decisão foi sobre uma campanha que não existe mais, e tudo se refaz (`RetryWhenTimelineMoved`): a
// segunda tentativa decide sobre o que a outra aba gravou — o lugar de mesmo nome já existe, o herói já está na
// mesa, a campanha já é de outro dono. Esgotadas as tentativas, a recusa é da regra, e quem pede tenta de novo.
//
// O aviso do comando fica FORA de `decide`: ele sai uma vez, depois da tentativa que gravou.
func (cmds Commands) decideOnCampaign(
	ctx context.Context, who app.Caller, campaignID int64, decide func(campaign *CampaignState) error,
) error {
	err := journal.RetryWhenTimelineMoved(func() error {
		campaign, err := cmds.ownedCampaign(ctx, who, campaignID)
		if err != nil {
			return err
		}
		return decide(campaign)
	})
	return refusedWhenItKeptMoving(campaignID, err)
}

// refusedWhenItKeptMoving faz da linha do tempo que não parou de andar uma recusa da regra, que a tela sabe dizer.
func refusedWhenItKeptMoving(campaignID int64, err error) error {
	if errors.Is(err, journal.ErrTimelineMoved) {
		return fmt.Errorf("a campanha %d não parou de mudar enquanto o pedido decidia; tente de novo: %w: %w",
			campaignID, err, app.ErrRefused)
	}
	return err
}

// ownedCampaign é a campanha refeita, com a trava do dono conferida nela: o primeiro passo de todo comando da
// campanha que recebe quem pede, antes da transação (ADR 0014). A campanha sem linha do tempo não existe. O comando
// que grava na linha do tempo a recebe pelo `decideOnCampaign`, que refaz e decide de novo quando ela anda.
func (cmds Commands) ownedCampaign(ctx context.Context, who app.Caller, campaignID int64) (*CampaignState, error) {
	q := cmds.gestureTx.Queries(ctx)
	state, err := campaignRecorder.Load(ctx, q, campaignID)
	if errors.Is(err, journal.ErrNoTimeline) {
		return nil, fmt.Errorf("a campanha %d não existe: %w", campaignID, app.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	c, err := state.campaign()
	if err != nil {
		return nil, err
	}
	seated := func() (bool, error) { return state.hasSeatOf(ctx, q, who.ID) }
	if err := session.OwnerRefusal(campaignID, c.Ownerid, who, seated); err != nil {
		return nil, err
	}
	return state, nil
}

// projectCampaignFact grava nas tabelas da campanha o fato que muda linhas, pela transação do comando.
func projectCampaignFact(ctx context.Context, tx sqlcgen.DBTX, campaignID int64, fact journal.Fact,
	recordedAt string,
) error {
	changed, projects := fact.(campaignFact)
	if !projects {
		return nil
	}
	return db.CampaignRows.Write(ctx, tx, changed.rowChanges(campaignID, recordedAt)...)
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

// hasSeatOf diz se a pessoa tem personagem sentado nesta campanha. Quem senta vem da campanha refeita; de quem é
// cada personagem, da ficha, que não é desta linha do tempo.
func (s *CampaignState) hasSeatOf(ctx context.Context, q *sqlcgen.Queries, userID int64) (bool, error) {
	members, err := db.RowsOf[sqlcgen.CampaignMember](&s.RowState, "campaign_members")
	if err != nil {
		return false, err
	}
	sitting := make([]int64, 0, len(members))
	for _, member := range members {
		sitting = append(sitting, member.Characterid)
	}
	owns, err := q.OwnsAnyCharacter(ctx, sqlcgen.OwnsAnyCharacterParams{OwnerID: userID, CharacterIds: sitting})
	if err != nil {
		return false, fmt.Errorf("conferir se %d tem personagem sentado na campanha %d: %w", userID, s.ID, err)
	}
	return owns, nil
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
