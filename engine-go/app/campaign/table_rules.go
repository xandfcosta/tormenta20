package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"t20engine/infra/events"

	"t20engine/app"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// AS REGRAS DA MESA: o mestre escreve e liga, e todo gesto passa pelo `OwnedCampaign`.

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

// SaveTableRule grava a regra nova, que nasce desligada, ou reescreve a que existe. Reescrita, ela muda a conta
// das fichas da mesa: no mesmo gesto, tira o poder que deixou de emprestar e carimba as fichas, e devolve as
// carimbadas para quem chama avisá-las. A recusa (o rascunho torto, a regra que sumiu) desfaz o gesto inteiro.
func (cmds Commands) SaveTableRule(ctx context.Context, who app.Caller, campaignID int64, draft TableRuleDraft) ([]int64, error) {
	var stamped []int64
	err := cmds.gestureTx.Do(ctx, "gravar a regra da mesa", func(ctx context.Context) error {
		var err error
		stamped, err = cmds.saveTableRule(ctx, who, campaignID, draft)
		return err
	})
	if err != nil {
		return nil, err
	}
	return stamped, nil
}

func (cmds Commands) saveTableRule(ctx context.Context, who app.Caller, campaignID int64, draft TableRuleDraft) ([]int64, error) {
	if _, err := cmds.access.OwnedCampaign(ctx, who, campaignID); err != nil {
		return nil, err
	}
	if err := book.TableRuleProblem(draft.Name, draft.When, draft.Effect); err != nil {
		return nil, TableRuleRefusal{Reason: err.Error()}
	}
	if draft.CharacterID != nil {
		if err := cmds.characterSitsAt(ctx, campaignID, *draft.CharacterID); err != nil {
			return nil, err
		}
	}
	conditions, err := json.Marshal(draft.When)
	if err != nil {
		return nil, fmt.Errorf("escrever as condições da regra: %w", err)
	}
	effect, err := json.Marshal(draft.Effect)
	if err != nil {
		return nil, fmt.Errorf("escrever o efeito da regra: %w", err)
	}
	ruleChanged := events.TableRuleChanged{CampaignID: campaignID}
	q := cmds.gestureTx.Queries(ctx)
	// A regra nova nasce desligada, e não muda ficha nenhuma.
	if draft.ID == "" {
		return nil, cmds.announced(ctx, recordCampaignFacts(ctx, q, campaignID, TableRuleAdded{
			ID: newTableRuleID(), Name: draft.Name, CharacterID: draft.CharacterID, Conditions: conditions,
			Effect: effect,
		}), ruleChanged)
	}
	before, err := cmds.grantedOffers(ctx, campaignID)
	if err != nil {
		return nil, err
	}
	err = cmds.ruleExists(ctx, campaignID, draft.ID)
	if err == nil {
		err = recordCampaignFacts(ctx, q, campaignID, TableRuleRewritten{
			ID: draft.ID, Name: draft.Name, CharacterID: draft.CharacterID, Conditions: conditions, Effect: effect,
		})
	}
	if err := cmds.announced(ctx, err, ruleChanged); err != nil {
		return nil, err
	}
	return cmds.settleTableSheets(ctx, who, campaignID, before)
}

// FlipTableRule liga a regra desligada, e desliga a ligada; no mesmo gesto tira o poder que ela deixou de
// emprestar e carimba as fichas da mesa, e devolve as carimbadas (ver `changeTableRule`).
func (cmds Commands) FlipTableRule(ctx context.Context, who app.Caller, campaignID int64, ruleID string) ([]int64, error) {
	return cmds.changeTableRule(ctx, who, campaignID, "ligar a regra da mesa", func(ctx context.Context) error {
		rule, err := cmds.storedRule(ctx, campaignID, ruleID)
		if err != nil {
			return err
		}
		return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaignID,
			TableRuleFlipped{ID: ruleID, Enabled: rule.Enabled == 0})
	})
}

// RemoveTableRule apaga a regra; no mesmo gesto tira o poder que ela emprestava e carimba as fichas da mesa, e
// devolve as carimbadas (ver `changeTableRule`).
func (cmds Commands) RemoveTableRule(ctx context.Context, who app.Caller, campaignID int64, ruleID string) ([]int64, error) {
	return cmds.changeTableRule(ctx, who, campaignID, "excluir a regra da mesa", func(ctx context.Context) error {
		if err := cmds.ruleExists(ctx, campaignID, ruleID); err != nil {
			return err
		}
		return recordCampaignFacts(ctx, cmds.gestureTx.Queries(ctx), campaignID, TableRuleRemoved{ID: ruleID})
	})
}

// storedRule é a regra na campanha REFEITA; a que não está nela foi apagada em outra aba depois que esta tela
// abriu, e a recusa diz isso.
func (cmds Commands) storedRule(ctx context.Context, campaignID int64, ruleID string) (sqlcgen.CampaignRule, error) {
	state, err := campaignRecorder.Load(ctx, cmds.gestureTx.Queries(ctx), campaignID)
	if err != nil {
		return sqlcgen.CampaignRule{}, err
	}
	rule, found, err := state.tableRule(ruleID)
	if err != nil {
		return sqlcgen.CampaignRule{}, err
	}
	if !found {
		return sqlcgen.CampaignRule{}, TableRuleRefusal{Reason: TableRuleGone}
	}
	return rule, nil
}

func (cmds Commands) ruleExists(ctx context.Context, campaignID int64, ruleID string) error {
	_, err := cmds.storedRule(ctx, campaignID, ruleID)
	return err
}

// changeTableRule é o gesto de ligar e de excluir: a foto do que cada ficha escolhia, a mudança, a retirada
// do que deixou de ser emprestado e o carimbo, num commit.
//
// A REGRA QUE SUMIU em outra aba não desfaz o gesto: a recusa volta DEPOIS do commit, com as fichas
// carimbadas, e a tela redesenha a lista sem ela. Devolvida de dentro do gesto, ela desfaria o carimbo de
// fichas que podem ter mudado pela outra aba.
func (cmds Commands) changeTableRule(
	ctx context.Context, who app.Caller, campaignID int64, which string,
	change func(context.Context) error,
) ([]int64, error) {
	var stamped []int64
	var gone error
	err := cmds.gestureTx.Do(ctx, which, func(ctx context.Context) error {
		if _, err := cmds.access.OwnedCampaign(ctx, who, campaignID); err != nil {
			return err
		}
		before, err := cmds.grantedOffers(ctx, campaignID)
		if err != nil {
			return err
		}
		if err := cmds.announced(ctx, change(ctx), events.TableRuleChanged{CampaignID: campaignID}); err != nil {
			var refusal TableRuleRefusal
			if !errors.As(err, &refusal) {
				return err
			}
			gone = err
		}
		stamped, err = cmds.settleTableSheets(ctx, who, campaignID, before)
		return err
	})
	if err != nil {
		return nil, err
	}
	return stamped, gone
}

func (cmds Commands) characterSitsAt(ctx context.Context, campaignID, characterID int64) error {
	if characterID == 0 {
		return TableRuleRefusal{Reason: "Escolha o personagem a quem ela vale."}
	}
	state, err := campaignRecorder.Load(ctx, cmds.gestureTx.Queries(ctx), campaignID)
	if err != nil {
		return err
	}
	seated, err := state.seats(characterID)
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
