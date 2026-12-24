package api

import (
	"errors"
	"net/http"

	"t20engine/app"
	"t20engine/domain/refusal"
	"t20engine/infra/httpio"
)

// handleUpdateConditions troca a lista inteira das condições da ficha. Quem confere quem pede, decide o que pode
// entrar e avisa quem está olhando é o `character.Commands.ReplaceConditions`, como em todo gesto da ficha.
func (s *Server) handleUpdateConditions(w http.ResponseWriter, r *http.Request) {
	characterID, ok := intParam(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		ActiveConditions []string `json:"activeConditions"`
	}
	if !httpio.DecodeJSON(w, r, &body) {
		return
	}
	if body.ActiveConditions == nil {
		httpio.WriteValidationError(w, refusal.ByField{"activeConditions": {"activeConditions must be an array"}})
		return
	}
	err := s.characterCommands().ReplaceConditions(r.Context(), callerOf(currentUser(r)), characterID, body.ActiveConditions)
	switch {
	case err == nil:
		httpio.WriteJSON(w, http.StatusOK, map[string][]string{"activeConditions": body.ActiveConditions})
	case errors.Is(err, app.ErrRefused):
		httpio.WriteError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, app.ErrNotFound), errors.Is(err, app.ErrForbidden):
		httpio.WriteError(w, statusForAccess(err), err.Error())
	default:
		httpio.WriteServerError(w, "Could not update conditions", err)
	}
}
