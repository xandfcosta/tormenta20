package campaign

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"t20engine/infra/events"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// AS MELHORIAS DA MESA: só o mestre escreve. Quem as coloca no item é o jogador, pela ficha.

// StoredTableImprovement é uma melhoria como a aba a desenha.
type StoredTableImprovement struct {
	ID          string
	Name        string
	CharacterID *int64
	Family      string
	Effect      engine.RuleEffect
}

// TableImprovementDraft é o que o editor manda gravar. ID vazio é melhoria nova.
type TableImprovementDraft struct {
	ID          string
	Name        string
	CharacterID *int64
	Family      string
	Effect      engine.RuleEffect
}

// TableImprovementGone é a frase da melhoria apagada em outra aba.
const TableImprovementGone = "Esta melhoria não existe mais: ela foi apagada depois que esta tela abriu."

// TableImprovements são as melhorias da campanha, na ordem em que nasceram.
func (reads Reads) TableImprovements(ctx context.Context, campaignID int64) ([]StoredTableImprovement, error) {
	rows, err := reads.gestureTx.Queries(ctx).ListCampaignImprovements(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("ler as melhorias da campanha %d: %w", campaignID, err)
	}
	out := make([]StoredTableImprovement, 0, len(rows))
	for _, row := range rows {
		effect, err := engine.ParseRuleEffect(row.Effect)
		if err != nil {
			return nil, fmt.Errorf("a melhoria %q da campanha %d: %w", row.Name, campaignID, err)
		}
		improvement := StoredTableImprovement{ID: row.ID, Name: row.Name, Family: row.Family, Effect: effect}
		if row.Characterid.Valid {
			improvement.CharacterID = &row.Characterid.Int64
		}
		out = append(out, improvement)
	}
	return out, nil
}

// TableImprovementUses diz em quantos itens da mesa cada melhoria está.
func (reads Reads) TableImprovementUses(ctx context.Context, campaignID int64) (map[string]int, error) {
	rows, err := reads.gestureTx.Queries(ctx).ListCampaignItemsWithImprovements(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("ler os itens da campanha %d: %w", campaignID, err)
	}
	uses := map[string]int{}
	for _, row := range rows {
		for _, id := range improvementIDsOf(row.ID, row.Improvements) {
			uses[id]++
		}
	}
	return uses, nil
}

// SaveTableImprovement grava a melhoria nova, ou reescreve a que existe, e devolve o id dela: o que a criação
// acabou de dar à melhoria nova, ou o do rascunho reescrito (ADR 0016). Reescrita, ela muda a conta dos itens que
// a usam, e o mesmo commit carimba as fichas da mesa; devolve também as carimbadas, para quem chama avisá-las. A
// trava, o rascunho torto e a melhoria que sumiu recusam antes da transação, que só grava (ADR 0014).
func (cmds Commands) SaveTableImprovement(
	ctx context.Context, who app.Caller, campaignID int64, draft TableImprovementDraft,
) (improvementID string, stamped []int64, err error) {
	err = cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) (err error) {
		improvementID, stamped, err = cmds.saveTableImprovement(ctx, campaign, draft)
		return err
	})
	return improvementID, stamped, err
}

// saveTableImprovement é a decisão do `SaveTableImprovement` sobre a campanha refeita, e a gravação dela.
func (cmds Commands) saveTableImprovement(
	ctx context.Context, campaign *CampaignState, draft TableImprovementDraft,
) (string, []int64, error) {
	if err := book.TableImprovementProblem(draft.Name, draft.Family, draft.Effect); err != nil {
		return "", nil, TableRuleRefusal{Reason: err.Error()}
	}
	if draft.CharacterID != nil {
		if err := campaign.characterSitsAt(*draft.CharacterID); err != nil {
			return "", nil, err
		}
	}
	effect, err := json.Marshal(draft.Effect)
	if err != nil {
		return "", nil, fmt.Errorf("escrever o efeito da melhoria %q: %w", draft.Name, err)
	}
	changed := events.TableImprovementChanged{CampaignID: campaign.ID}
	// A melhoria nova não está em item nenhum, e não muda ficha nenhuma.
	if draft.ID == "" {
		id := engine.TableImprovementPrefix + strconv.FormatInt(time.Now().UnixNano(), 36)
		if err := cmds.recordAndStamp(ctx, "gravar a melhoria da mesa", campaign, nil, changed, TableImprovementAdded{
			ID: id, Name: draft.Name, CharacterID: draft.CharacterID, Family: draft.Family, Effect: effect,
		}); err != nil {
			return "", nil, fmt.Errorf("gravar a melhoria %q: %w", draft.Name, err)
		}
		return id, nil, nil
	}
	if err := campaign.improvementExists(draft.ID); err != nil {
		return "", nil, err
	}
	sheets, err := cmds.tableSheets(ctx, campaign.ID)
	if err != nil {
		return "", nil, err
	}
	if err := cmds.recordAndStamp(ctx, "gravar a melhoria da mesa", campaign, sheets, changed,
		TableImprovementRewritten{
			ID: draft.ID, Name: draft.Name, CharacterID: draft.CharacterID, Family: draft.Family, Effect: effect,
		}); err != nil {
		return "", nil, err
	}
	return draft.ID, sheets, nil
}

// improvementExists recusa a melhoria que não está na campanha REFEITA: ela foi apagada em outra aba depois que
// esta tela abriu.
func (s *CampaignState) improvementExists(improvementID string) error {
	if !s.hasTableImprovement(improvementID) {
		return TableRuleRefusal{Reason: TableImprovementGone}
	}
	return nil
}

// RemoveTableImprovement apaga a melhoria e carimba as fichas da mesa no mesmo commit, e devolve as carimbadas.
//
// O ITEM CONTINUA COM O ID DELA: a melhoria fora da mesa soma zero (`engine.Ruleset`), então apagar não precisa
// reescrever item nenhum — e reescrever pediria ler a lista de cada item, que um "Aplicar" do jogador mudaria no
// meio. A lista do item se limpa quando o jogador a grava de novo, porque a tela só oferece as que existem.
func (cmds Commands) RemoveTableImprovement(
	ctx context.Context, who app.Caller, campaignID int64, improvementID string,
) ([]int64, error) {
	var sheets []int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) (err error) {
		if err := campaign.improvementExists(improvementID); err != nil {
			return err
		}
		if sheets, err = cmds.tableSheets(ctx, campaignID); err != nil {
			return err
		}
		return cmds.recordAndStamp(ctx, "excluir a melhoria da mesa", campaign, sheets,
			events.TableImprovementChanged{CampaignID: campaignID}, TableImprovementRemoved{ID: improvementID})
	})
	if err != nil {
		return nil, err
	}
	return sheets, nil
}

// improvementIDsOf lê a lista do item. A ilegível conta como vazia, pela razão do `bookOverlays`: uma
// linha torta não pode derrubar a aba inteira nem travar a exclusão. O log diz qual.
func improvementIDsOf(itemID int64, stored string) []string {
	ids := []string{}
	if err := json.Unmarshal([]byte(stored), &ids); err != nil {
		slog.Warn("as melhorias de um item estão ilegíveis", "item", itemID, "error", err)
		return []string{}
	}
	return ids
}
