package table

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/app/accounts"
	"t20engine/domain/account"
	"t20engine/serve/web/ui"
)

// OS PRESETS DA MESA DO MESTRE (ver GLOSSARY). Quem sabe o arranjo de agora é a ilha (`lib/desk-presets.ts`): ela o
// entrega ao guardar, e o toma do cartão ao carregar. O servidor desenha a lista e a guarda na conta.
func (s Scene) presetRoutes(r chi.Router) {
	r.Post(sessionPattern+"/presets", s.keepsPreset)
	r.Post(sessionPattern+"/presets/{presetId}/apagar", s.deletesPreset)
}

func (s Scene) keepsPreset(w http.ResponseWriter, r *http.Request) {
	s.presetCommand(w, r, func(userID int64) error {
		r.Body = http.MaxBytesReader(nil, r.Body, 1<<16)
		var signals struct {
			Name   string             `json:"preset_name"`
			Layout account.DeskLayout `json:"layout"`
			// Taken é a pergunta que a tela já fez: o nome existe, e a pessoa mandou trocar.
			Taken bool `json:"preset_taken"`
		}
		if err := datastar.ReadSignals(r, &signals); err != nil {
			return fmt.Errorf("não entendi o preset: %v", err)
		}
		write := s.accounts.KeepDeskPreset
		if signals.Taken {
			write = s.accounts.ReplaceDeskPreset
		}
		_, err := write(r.Context(), userID, account.DeskPreset{Name: signals.Name, Layout: signals.Layout}, builtinPresetNames())
		return err
	})
}

func (s Scene) deletesPreset(w http.ResponseWriter, r *http.Request) {
	s.presetCommand(w, r, func(userID int64) error {
		id, err := strconv.ParseInt(chi.URLParam(r, "presetId"), 10, 64)
		if err != nil {
			return fmt.Errorf("%q não é um preset", chi.URLParam(r, "presetId"))
		}
		return s.accounts.DeleteDeskPreset(r.Context(), userID, id)
	})
}

// presetCommand roda o gesto e devolve a lista. O preset é da conta e não da sessão: ninguém mais na mesa o vê, então
// não há evento a publicar.
func (s Scene) presetCommand(w http.ResponseWriter, r *http.Request, act func(userID int64) error) {
	campaignID, sessionID, ok := s.tableGmOrRefusal(w, r)
	if !ok {
		return
	}
	userID := s.deps.CurrentUserID(r)
	refusal := act(userID)
	presets, err := s.presetsOf(r, userID)
	sse := datastar.NewSSE(w, r)
	signals := ui.SignalPatch{}.Text("preset_error", "").Flag("preset_taken", errors.Is(refusal, accounts.ErrPresetNameTaken))
	if refusal = primeiroErro(refusal, err); refusal != nil {
		_ = sse.MarshalAndPatchSignals(signals.Text("preset_error", refusal.Error()))
		return
	}
	list := gmPresetList(View{CampaignID: campaignID, SessionID: sessionID, Presets: presets})
	if fragment, err := ui.RenderFragment(r.Context(), list); err == nil {
		_ = sse.PatchElements(fragment)
	}
	_ = sse.MarshalAndPatchSignals(signals.Text("preset_name", "").Number("preset_deleting", 0))
}

// presetsOf são os que vêm com o app e, depois deles, os da conta.
func (s Scene) presetsOf(r *http.Request, userID int64) ([]account.DeskPreset, error) {
	own, err := s.accountReads.DeskPresets(r.Context(), userID)
	return slices.Concat(builtinPresets(), own), err
}

// keepPresetAttr leva à rota o arranjo que a ilha mede quando o formulário é enviado.
func keepPresetAttr(v View) string {
	return fmt.Sprintf("@post('%s/presets', {payload: {preset_name: $preset_name, preset_taken: $preset_taken, layout: evt.detail}})", v.SessionBase())
}

func deletePresetAttr(v View, id int64) string {
	return fmt.Sprintf("@post('%s/presets/%d/apagar')", v.SessionBase(), id)
}

func layoutJSON(layout account.DeskLayout) string {
	raw, err := json.Marshal(layout)
	if err != nil {
		return "null"
	}
	return string(raw)
}

func isDeletingPreset(id int64) string { return fmt.Sprintf("$preset_deleting === %d", id) }

func askToDeletePreset(id int64) string { return fmt.Sprintf("$preset_deleting = %d", id) }

// presetActionsShown esconde os botões do cartão enquanto ele pergunta se é para apagar. O que vem com o app não se
// apaga, e nunca pergunta.
func presetActionsShown(id int64) templ.Attributes {
	if id == 0 {
		return nil
	}
	return ui.ShownWhen("!("+isDeletingPreset(id)+")", ui.StartsShown)
}
