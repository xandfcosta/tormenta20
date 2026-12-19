package api

import (
	"context"
	"errors"
	"testing"

	"t20engine/app"
)

// O COMANDO DA CAMPANHA CONFERE O DONO NA CAMPANHA REFEITA, a mesma sobre a qual ele decide, e não na projeção. O
// teste separa as duas de propósito: a linha de `campaigns` passa a dizer outro dono, e a linha do tempo não. Quem
// manda é a linha do tempo — a trava e a decisão olham o mesmo estado (ADR 0004).
//
// O controle é a campanha que não existe: ela continua respondendo "não existe", e não "é de outra pessoa".
func TestTheCampaignCommandChecksTheOwnerOnTheRebuiltCampaign(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t.com")
	other := seedUser(t, s, "outra@t.com")
	campaignID := seedCampaign(t, s, owner)
	ctx := context.Background()
	if _, err := s.pools.Writes.ExecContext(ctx, `UPDATE campaigns SET ownerId = ? WHERE id = ?`, other, campaignID); err != nil {
		t.Fatalf("desviar o dono da projeção: %v", err)
	}
	commands := s.campaignCommands()

	if _, err := commands.CreatePlace(ctx, app.Caller{ID: owner}, campaignID, "Cripta", "crypt"); err != nil {
		t.Errorf("o dono da linha do tempo foi recusado: %v", err)
	}
	if _, err := commands.CreatePlace(ctx, app.Caller{ID: other}, campaignID, "Torre", "crypt"); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("o dono só da projeção devia ser recusado como de outra pessoa, e deu %v", err)
	}
	if _, err := commands.CreatePlace(ctx, app.Caller{ID: owner}, campaignID+1000, "Poço", "crypt"); !errors.Is(err, app.ErrNotFound) {
		t.Errorf("a campanha que não existe devia responder que não existe, e deu %v", err)
	}
}
