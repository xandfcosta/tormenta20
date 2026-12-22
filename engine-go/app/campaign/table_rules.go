package campaign

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"t20engine/infra/events"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// AS REGRAS DA MESA: o mestre escreve e liga, e todo gesto passa pelo `ownedCampaign`.

// StoredTableRule é uma regra como a aba a desenha.
type StoredTableRule struct {
	ID          string
	Name        string
	CharacterID *int64
	Enabled     bool
	When        []engine.RuleCondition
	Effect      engine.RuleEffect
}

// TableRuleDraft é o que o editor manda gravar. ID vazio é regra nova.
type TableRuleDraft struct {
	ID          string
	Name        string
	CharacterID *int64
	When        []engine.RuleCondition
	Effect      engine.RuleEffect
}

// TableRuleGone é a frase da regra apagada em outra aba.
const TableRuleGone = "Esta regra não existe mais: ela foi apagada depois que esta tela abriu."

// TableRuleRefusal é a recusa que a tela mostra dentro do editor, com o que se esperava.
type TableRuleRefusal struct{ Reason string }

func (r TableRuleRefusal) Error() string { return r.Reason }

// TableRules são as regras da campanha, na ordem em que nasceram.
func (reads Reads) TableRules(ctx context.Context, campaignID int64) ([]StoredTableRule, error) {
	rows, err := reads.gestureTx.Queries(ctx).ListCampaignRules(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("ler as regras da campanha %d: %w", campaignID, err)
	}
	out := make([]StoredTableRule, 0, len(rows))
	for _, row := range rows {
		when, then, err := engine.ParseTableRule(row.Conditions, row.Effect)
		if err != nil {
			return nil, fmt.Errorf("a regra %q da campanha %d: %w", row.Name, campaignID, err)
		}
		rule := StoredTableRule{ID: row.ID, Name: row.Name, Enabled: row.Enabled == 1, When: when, Effect: then}
		if row.Characterid.Valid {
			rule.CharacterID = &row.Characterid.Int64
		}
		out = append(out, rule)
	}
	return out, nil
}

// SaveTableRule grava a regra nova, que nasce desligada, ou reescreve a que existe, e devolve o id dela: o que a
// criação acabou de dar à regra nova, ou o do rascunho reescrito (ADR 0016). Reescrita, ela muda a conta das
// fichas da mesa, e o mesmo commit as carimba; devolve também as carimbadas, para quem chama avisá-las. A trava,
// o rascunho torto e a regra que sumiu recusam antes da transação, que só grava (ADR 0014).
func (cmds Commands) SaveTableRule(
	ctx context.Context, who app.Caller, campaignID int64, draft TableRuleDraft,
) (ruleID string, stamped []int64, err error) {
	err = cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) (err error) {
		ruleID, stamped, err = cmds.saveTableRule(ctx, campaign, draft)
		return err
	})
	return ruleID, stamped, err
}

// saveTableRule é a decisão do `SaveTableRule` sobre a campanha refeita, e a gravação dela.
func (cmds Commands) saveTableRule(
	ctx context.Context, campaign *CampaignState, draft TableRuleDraft,
) (string, []int64, error) {
	if err := book.TableRuleProblem(draft.Name, draft.When, draft.Effect); err != nil {
		return "", nil, TableRuleRefusal{Reason: err.Error()}
	}
	if draft.CharacterID != nil {
		if err := campaign.characterSitsAt(*draft.CharacterID); err != nil {
			return "", nil, err
		}
	}
	conditions, err := json.Marshal(draft.When)
	if err != nil {
		return "", nil, fmt.Errorf("escrever as condições da regra: %w", err)
	}
	effect, err := json.Marshal(draft.Effect)
	if err != nil {
		return "", nil, fmt.Errorf("escrever o efeito da regra: %w", err)
	}
	ruleChanged := events.TableRuleChanged{CampaignID: campaign.ID}
	// A regra nova nasce desligada, e não muda ficha nenhuma.
	if draft.ID == "" {
		id := newTableRuleID()
		if err := cmds.recordAndStamp(ctx, "gravar a regra da mesa", campaign, nil, ruleChanged, TableRuleAdded{
			ID: id, Name: draft.Name, CharacterID: draft.CharacterID, Conditions: conditions, Effect: effect,
		}); err != nil {
			return "", nil, err
		}
		return id, nil, nil
	}
	if _, err := campaign.storedRule(draft.ID); err != nil {
		return "", nil, err
	}
	sheets, err := cmds.changeTableRule(ctx, "gravar a regra da mesa", campaign, TableRuleRewritten{
		ID: draft.ID, Name: draft.Name, CharacterID: draft.CharacterID, Conditions: conditions, Effect: effect,
	})
	if err != nil {
		return "", nil, err
	}
	return draft.ID, sheets, nil
}

// FlipTableRule liga a regra desligada, e desliga a ligada, e carimba as fichas da mesa no mesmo commit; devolve
// as carimbadas.
func (cmds Commands) FlipTableRule(ctx context.Context, who app.Caller, campaignID int64, ruleID string) ([]int64, error) {
	var sheets []int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) error {
		rule, err := campaign.storedRule(ruleID)
		if err != nil {
			return err
		}
		sheets, err = cmds.changeTableRule(ctx, "ligar a regra da mesa", campaign,
			TableRuleFlipped{ID: ruleID, Enabled: rule.Enabled == 0})
		return err
	})
	return sheets, err
}

// RemoveTableRule apaga a regra e carimba as fichas da mesa no mesmo commit; devolve as carimbadas.
func (cmds Commands) RemoveTableRule(ctx context.Context, who app.Caller, campaignID int64, ruleID string) ([]int64, error) {
	var sheets []int64
	err := cmds.decideOnCampaign(ctx, who, campaignID, func(campaign *CampaignState) (err error) {
		if _, err := campaign.storedRule(ruleID); err != nil {
			return err
		}
		sheets, err = cmds.changeTableRule(ctx, "excluir a regra da mesa", campaign, TableRuleRemoved{ID: ruleID})
		return err
	})
	return sheets, err
}

// storedRule é a regra na campanha REFEITA; a que não está nela foi apagada em outra aba depois que esta tela
// abriu, e a recusa diz isso.
func (s *CampaignState) storedRule(ruleID string) (sqlcgen.CampaignRule, error) {
	rule, found, err := s.tableRule(ruleID)
	if err != nil {
		return sqlcgen.CampaignRule{}, err
	}
	if !found {
		return sqlcgen.CampaignRule{}, TableRuleRefusal{Reason: TableRuleGone}
	}
	return rule, nil
}

// changeTableRule grava a mudança de uma regra que já existe e carimba as fichas da mesa, que ela muda.
func (cmds Commands) changeTableRule(
	ctx context.Context, which string, campaign *CampaignState, change campaignFact,
) ([]int64, error) {
	sheets, err := cmds.tableSheets(ctx, campaign.ID)
	if err != nil {
		return nil, err
	}
	if err := cmds.recordAndStamp(ctx, which, campaign, sheets,
		events.TableRuleChanged{CampaignID: campaign.ID}, change); err != nil {
		return nil, err
	}
	return sheets, nil
}

func (s *CampaignState) characterSitsAt(characterID int64) error {
	if characterID == 0 {
		return TableRuleRefusal{Reason: "Escolha o personagem a quem ela vale."}
	}
	seated, err := s.seats(characterID)
	if err != nil {
		return err
	}
	if !seated {
		return TableRuleRefusal{Reason: fmt.Sprintf("o personagem %d não está nesta mesa", characterID)}
	}
	return nil
}

// newTableRuleID nasce do relógio, porque a lista se lê na ordem do id: a mais antiga primeiro.
func newTableRuleID() string {
	return "regra-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}
