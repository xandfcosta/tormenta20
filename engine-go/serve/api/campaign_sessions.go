package api

import (
	"database/sql"
	"net/http"
	"strings"

	"t20engine/domain/refusal"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/httpio"

	"t20engine/infra/db/sqlcgen"
)

type SessionDTO struct {
	ID            int64   `json:"id"`
	CampaignID    int64   `json:"campaignId"`
	Title         *string `json:"title"`
	SessionNumber int64   `json:"sessionNumber"`
	Notes         *string `json:"notes"`
	Status        string  `json:"status"`
	StartedAt     *string `json:"startedAt"`
	EndedAt       *string `json:"endedAt"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
	RuntimeState  string  `json:"runtimeState"`
}

func sessionDTO(s sqlcgen.Session) SessionDTO {
	return SessionDTO{
		ID: s.ID, CampaignID: s.Campaignid, Title: dbvalue.NullToPtr(s.Title), SessionNumber: s.Sessionnumber,
		Notes: dbvalue.NullToPtr(s.Notes), Status: s.Status, StartedAt: dbvalue.NullToPtr(s.Startedat), EndedAt: dbvalue.NullToPtr(s.Endedat),
		CreatedAt: s.Createdat, UpdatedAt: s.Updatedat, RuntimeState: s.Runtimestate,
	}
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	cid, ok := intParam(w, r, "campaignId")
	if !ok {
		return
	}
	var body struct {
		SessionNumber *int64  `json:"sessionNumber"`
		Title         *string `json:"title"`
		Notes         *string `json:"notes"`
	}
	if !httpio.DecodeJSON(w, r, &body) {
		return
	}
	if _, ok := s.campaignRules().ownedCampaign(w, r, cid); !ok {
		return
	}
	if body.SessionNumber == nil || *body.SessionNumber < 1 {
		httpio.WriteValidationError(w, refusal.ByField{"sessionNumber": {"sessionNumber must not be less than 1"}})
		return
	}
	// A trava de cima responde ANTES da validação, e é ela que dá o número do HTTP; o comando confere de novo, na
	// transação dele, como todo comando da campanha.
	sess, err := s.campaignCommands().CreateNumberedSession(r.Context(), callerOf(currentUser(r)), cid,
		*body.SessionNumber, trimOrNull(body.Title), trimOrNull(body.Notes))
	if err != nil {
		httpio.WriteServerError(w, "Could not create session", err)
		return
	}
	httpio.WriteJSON(w, http.StatusCreated, sessionDTO(sess))
}

// trimOrNull trims a string pointer, treating nil AND whitespace-only as NULL.
// The one spelling of "blank" for every nullable TEXT column: campaigns used to
// have a second one (`trimmedNull`) that stored an empty string instead, so the
// same input produced "" on create and null on update.
func trimOrNull(p *string) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	t := strings.TrimSpace(*p)
	if t == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: t, Valid: true}
}
