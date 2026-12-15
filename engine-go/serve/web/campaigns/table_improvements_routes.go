package campaigns

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"t20engine/infra/httpio"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/app/campaign"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// O EDITOR DA MELHORIA DA MESA: o mesmo desenho do editor de regra, com os mesmos cuidados.

func (s Scene) patchImprovementEditor(w http.ResponseWriter, r *http.Request, id int64, draft improvementDraft, signals ui.SignalPatch, refusal string) {
	v, err := s.improvementEditorOf(r.Context(), id, draft, refusal)
	if err != nil {
		httpio.RecordCause(w, err)
		http.Error(w, ui.NoticeInternal, http.StatusInternalServerError)
		return
	}
	sse := datastar.NewSSE(w, r)
	if len(signals) > 0 {
		_ = sse.MarshalAndPatchSignals(signals)
	}
	fragment, err := ui.RenderFragment(r.Context(), improvementEditorForm(v))
	if err != nil {
		return
	}
	_ = sse.PatchElements(fragment)
}

// handleTableImprovementEditor abre o editor: a melhoria pedida, ou o rascunho em branco.
func (s Scene) handleTableImprovementEditor(w http.ResponseWriter, r *http.Request) {
	id, ok := s.ruleGate(w, r)
	if !ok {
		return
	}
	draft := blankImprovementDraft()
	if wanted := r.URL.Query().Get("melhoria"); wanted != "" {
		improvements, err := s.life.TableImprovements(r.Context(), id)
		if err != nil {
			httpio.RecordCause(w, err)
			http.Error(w, ui.NoticeInternal, http.StatusInternalServerError)
			return
		}
		found := slices.IndexFunc(improvements, func(i campaign.StoredTableImprovement) bool { return i.ID == wanted })
		if found < 0 {
			s.patchImprovementEditor(w, r, id, draft, draft.signals(), campaign.TableImprovementGone)
			return
		}
		draft = draftOfImprovement(improvements[found])
	}
	s.patchImprovementEditor(w, r, id, draft, draft.signals(), "")
}

// handleTableImprovementDraft redesenha o editor com o que a pessoa mudou. Só volta ao navegador o
// que o servidor mudou (`SignalPatch.ChangedFrom`).
func (s Scene) handleTableImprovementDraft(w http.ResponseWriter, r *http.Request) {
	id, ok := s.ruleGate(w, r)
	if !ok {
		return
	}
	draft, err := readImprovementDraft(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	asked := draft.signals()
	draft = draft.normalized()
	s.patchImprovementEditor(w, r, id, draft, draft.signals().ChangedFrom(asked), "")
}

func (s Scene) handleTableImprovementSave(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	draft, err := readImprovementDraft(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	err = s.deps.GestureTx().Do(r.Context(), "gravar a melhoria da mesa", func(ctx context.Context) error {
		if err := s.life.SaveTableImprovement(ctx, who, id, draft.toSave()); err != nil {
			return err
		}
		// A melhoria nova não está em item nenhum, e não muda ficha nenhuma.
		if draft.ID != "" {
			if err := s.wakeTableSheets(ctx, id); err != nil {
				return err
			}
		}
		return nil
	})
	var refusal campaign.TableRuleRefusal
	if errors.As(err, &refusal) {
		s.patchImprovementEditor(w, r, id, draft, nil, refusal.Reason)
		return
	}
	if err != nil {
		refuse(w, err)
		return
	}
	_ = datastar.NewSSE(w, r).Redirect(routes.CampaignTab(id, "regras"))
}

func (s Scene) handleTableImprovementRemove(w http.ResponseWriter, r *http.Request) {
	id, who, ok := s.requesterOf(w, r)
	if !ok {
		return
	}
	if err := s.deps.GestureTx().Do(r.Context(), "excluir a melhoria da mesa", func(ctx context.Context) error {
		var refusal campaign.TableRuleRefusal
		if err := s.life.RemoveTableImprovement(ctx, who, id, chi.URLParam(r, "melhoria")); err != nil && !errors.As(err, &refusal) {
			return err
		}
		if err := s.wakeTableSheets(ctx, id); err != nil {
			return err
		}
		return nil
	}); err != nil {
		refuse(w, err)
		return
	}
	_ = datastar.NewSSE(w, r).Redirect(routes.CampaignTab(id, "regras"))
}
