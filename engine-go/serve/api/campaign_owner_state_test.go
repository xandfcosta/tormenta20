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

// O ADMIN SENTADO À MESA É JOGADOR nela, e o comando do mestre o recusa; o admin sem assento passa. O assento vem
// da campanha refeita, e de quem é cada personagem, da ficha (`hasSeatOf`).
func TestTheSeatedAdminIsRefusedByTheCampaignCommand(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t.com")
	seatedAdmin := seedUser(t, s, "admin-sentado@t.com")
	freeAdmin := seedUser(t, s, "admin-livre@t.com")
	ctx := context.Background()
	commands := s.campaignCommands()
	campaignID, err := commands.Open(ctx, owner, "Mesa", "")
	if err != nil {
		t.Fatalf("abrir a campanha: %v", err)
	}
	hero := seedCharacter(t, s, seatedAdmin, "Herói do admin")
	if err := commands.Seat(ctx, seatedAdmin, campaignID, hero, s.campaignReads().Invite(ctx, campaignID)); err != nil {
		t.Fatalf("sentar o herói do admin: %v", err)
	}

	sitting := app.Caller{ID: seatedAdmin, IsAdmin: true}
	if _, err := commands.CreatePlace(ctx, sitting, campaignID, "Cripta", "crypt"); !errors.Is(err, app.ErrForbidden) {
		t.Errorf("o admin sentado à mesa devia ser recusado como jogador, e deu %v", err)
	}
	if _, err := commands.CreatePlace(ctx, app.Caller{ID: freeAdmin, IsAdmin: true}, campaignID, "Torre", "crypt"); err != nil {
		t.Errorf("o admin sem assento devia passar, e deu %v", err)
	}
}
