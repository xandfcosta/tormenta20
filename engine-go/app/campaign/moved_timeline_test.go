package campaign

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"t20engine/app"
	"t20engine/infra/db"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// movedTimelineBench é uma campanha aberta pelo comando, num banco migrado, e os comandos dela.
type movedTimelineBench struct {
	cmds       Commands
	gestureTx  journal.GestureTx
	owner      app.Caller
	campaignID int64
}

func newMovedTimelineBench(t *testing.T) movedTimelineBench {
	t.Helper()
	pools, err := db.OpenPools(filepath.Join(t.TempDir(), "moved.db"))
	if err != nil {
		t.Fatalf("abrir o banco migrado: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	ctx := context.Background()
	if _, err := pools.Writes.ExecContext(ctx, `INSERT INTO users (id, email, name, passwordHash, createdAt, updatedAt)
		VALUES (1, 'mestre@t20.local', 'Mestre', 'x', '2026-12-21T00:00:00.000Z', '2026-12-21T00:00:00.000Z')`); err != nil {
		t.Fatalf("semear o mestre: %v", err)
	}
	gestureTx := journal.NewGestureTx(pools)
	cmds := NewCommands(gestureTx, nil, func() string { return "peca" }, &events.Bus{})
	campaignID, err := cmds.Open(ctx, 1, "Mesa", "")
	if err != nil {
		t.Fatalf("abrir a campanha: %v", err)
	}
	return movedTimelineBench{cmds: cmds, gestureTx: gestureTx, owner: app.Caller{ID: 1}, campaignID: campaignID}
}

// createPlaceUnlessNamed é a decisão do lugar novo sobre a campanha refeita: o nome que já existe não cria outro.
func (b movedTimelineBench) createPlaceUnlessNamed(ctx context.Context, campaign *CampaignState, name string) error {
	if _, found, err := campaign.placeNamed(name); err != nil || found {
		return err
	}
	return b.gestureTx.Do(ctx, "criar o lugar", func(ctx context.Context) error {
		id, err := db.CampaignRows.NextID(ctx, b.gestureTx.Conn(ctx), "campaign_places")
		if err != nil {
			return err
		}
		return recordCampaignFacts(ctx, b.gestureTx.Queries(ctx), campaign,
			PlaceCreated{ID: id, Name: name, Scene: []byte(`{"version":1,"tokens":[]}`)})
	})
}

func (b movedTimelineBench) placesNamed(t *testing.T, name string) int {
	t.Helper()
	var count int
	if err := b.gestureTx.Conn(t.Context()).QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM campaign_places WHERE campaignId = ? AND name = ?`, b.campaignID, name,
	).Scan(&count); err != nil {
		t.Fatalf("contar os lugares: %v", err)
	}
	return count
}

// O COMANDO QUE PERDE A CORRIDA DECIDE DE NOVO. As duas abas do mestre decidem criar a Cripta sobre a mesma
// campanha, sem Cripta; a outra aba grava primeiro, e a gravação desta recusa porque a linha do tempo andou. Na
// segunda tentativa, a decisão já vê a Cripta da outra aba, e não cria a segunda.
func TestTheCampaignCommandThatLosesTheRaceDecidesAgainOnWhatTheOtherTabRecorded(t *testing.T) {
	bench := newMovedTimelineBench(t)
	ctx := context.Background()

	attempts := 0
	err := bench.cmds.decideOnCampaign(ctx, bench.owner, bench.campaignID, func(campaign *CampaignState) error {
		attempts++
		if attempts == 1 {
			if _, err := bench.cmds.CreatePlace(ctx, bench.owner, bench.campaignID, "Cripta", ""); err != nil {
				t.Fatalf("a outra aba criar a Cripta: %v", err)
			}
		}
		return bench.createPlaceUnlessNamed(ctx, campaign, "Cripta")
	})
	if err != nil {
		t.Fatalf("o comando que perdeu a corrida devolveu %v", err)
	}
	if attempts != 2 {
		t.Errorf("o comando decidiu %d vezes; want 2 — a que perdeu e a que viu a Cripta", attempts)
	}
	if got := bench.placesNamed(t, "Cripta"); got != 1 {
		t.Errorf("o acervo tem %d Criptas; want 1", got)
	}
}

// A CAMPANHA QUE NÃO PARA DE MUDAR É RECUSA DA REGRA: depois das tentativas, quem pede ouve "tente de novo", e não
// um erro de servidor.
func TestTheCampaignThatKeepsMovingRefusesAfterTheAttempts(t *testing.T) {
	bench := newMovedTimelineBench(t)
	ctx := context.Background()

	attempts := 0
	err := bench.cmds.decideOnCampaign(ctx, bench.owner, bench.campaignID, func(campaign *CampaignState) error {
		attempts++
		if err := bench.cmds.Rename(ctx, bench.owner, bench.campaignID, "Mesa", ""); err != nil {
			t.Fatalf("a outra aba renomear: %v", err)
		}
		return bench.createPlaceUnlessNamed(ctx, campaign, "Cripta")
	})
	if !errors.Is(err, app.ErrRefused) || !errors.Is(err, journal.ErrTimelineMoved) {
		t.Errorf("a campanha que não parou de mudar devolveu %v; want a recusa da regra, pela linha que andou", err)
	}
	if attempts != journal.MovedTimelineAttempts {
		t.Errorf("o comando decidiu %d vezes; want %d", attempts, journal.MovedTimelineAttempts)
	}
	if got := bench.placesNamed(t, "Cripta"); got != 0 {
		t.Errorf("o acervo tem %d Criptas; want nenhuma, porque nenhuma tentativa gravou", got)
	}
}

// O COMANDO QUE NÃO GRAVA FATO TAMBÉM DECIDE DE NOVO. Apagar a campanha e abrir sessão conferem o dono na campanha
// refeita, mas o que escrevem não é fato da linha do tempo: sem conferir a posição, a campanha passada a outro dono
// entre a decisão e a transação seria apagada por quem já não é dono. A conferência recusa a primeira tentativa, a
// segunda refaz a campanha, e quem pede deixa de ser o dono.
func TestTheCommandThatRecordsNoFactRefusesWhenTheCampaignChangedHandsMidDecision(t *testing.T) {
	bench := newMovedTimelineBench(t)
	ctx := context.Background()
	if err := bench.gestureTx.Do(ctx, "semear a herdeira", func(ctx context.Context) error {
		_, err := bench.gestureTx.Conn(ctx).ExecContext(ctx, `INSERT INTO users (id, email, name, passwordHash,
			createdAt, updatedAt) VALUES (2, 'herdeira@t20.local', 'Herdeira', 'x', '2026-12-21T00:00:00.000Z',
			'2026-12-21T00:00:00.000Z')`)
		return err
	}); err != nil {
		t.Fatalf("semear a herdeira: %v", err)
	}

	attempts := 0
	err := bench.cmds.decideOnCampaign(ctx, bench.owner, bench.campaignID, func(campaign *CampaignState) error {
		attempts++
		if attempts == 1 {
			if err := bench.cmds.HandOverCampaigns(ctx, []int64{bench.campaignID}, 2); err != nil {
				t.Fatalf("o admin passar a campanha: %v", err)
			}
		}
		return bench.gestureTx.Do(ctx, "apagar a campanha", func(ctx context.Context) error {
			q := bench.gestureTx.Queries(ctx)
			if err := campaignRecorder.ConfirmUnmoved(ctx, q, campaign); err != nil {
				return err
			}
			return q.DeleteCampaign(ctx, bench.campaignID)
		})
	})
	if !errors.Is(err, app.ErrForbidden) {
		t.Errorf("apagar a campanha que mudou de dono devolveu %v; want a recusa de quem não é mais o dono", err)
	}
	if attempts != 1 {
		t.Errorf("a decisão rodou %d vezes; want 1 — a segunda tentativa recusa o dono antes de decidir", attempts)
	}
	var left int
	if err := bench.gestureTx.Conn(ctx).QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id = ?`,
		bench.campaignID).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 1 {
		t.Errorf("a campanha da herdeira foi apagada por quem a passou adiante")
	}
}
