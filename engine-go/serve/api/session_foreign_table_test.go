package api

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"t20engine/app"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// O comentário do `access` declara a ameaça — "um sessionId forjado num socket velho
// não sequestra outra mesa" — e ela depende de o `Access.Session` conferir que a
// sessão pertence à campanha pedida. Um mestre é mestre da PRÓPRIA mesa, e o socket
// re-resolve o papel a cada mensagem: o par (campanha minha, sessão de outro) tem de
// morrer aqui, senão o papel resolvido é "gm" e ele comanda a mesa alheia.
func TestSessionForCallerRejectsForeignSession(t *testing.T) {
	s := newTestServer(t)
	ctx := context.Background()
	mine := seedUser(t, s, "meu@t.com")
	theirs := seedUser(t, s, "alheio@t.com")
	myCampaign := seedCampaign(t, s, mine)
	theirCampaign := seedCampaign(t, s, theirs)

	foreign, err := s.fixtureWrites().CreateSession(ctx, sqlcgen.CreateSessionParams{
		Campaignid: theirCampaign, Sessionnumber: 1, Title: sql.NullString{String: "Alheia", Valid: true},
		Createdat: dbvalue.NowISO(), Updatedat: dbvalue.NowISO(),
	})
	if err != nil {
		t.Fatalf("seed foreign session: %v", err)
	}
	restartSessionTimelineOf(t, s, foreign.ID)

	_, role, err := s.sessionLifecycle().Access().Session(ctx, app.Caller{ID: mine}, myCampaign, foreign.ID)
	if err == nil {
		t.Fatalf("papel=%q — a sessão de outra mesa foi aceita", role)
	}
	if !errors.Is(err, app.ErrNotFound) {
		t.Errorf("a recusa foi %v, e a sessão de outra campanha é NÃO ENCONTRADA — dizer "+
			"\"não é sua\" contaria que ela existe", err)
	}
}
