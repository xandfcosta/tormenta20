package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"

	"t20engine/app/accounts"
	"t20engine/domain/account"
)

// AS CONSEQUÊNCIAS das duas ações pesadas da administração: apagar uma conta
// MOVE as mesas dela, e o backup é um snapshot que abre de verdade.
//
// Nenhuma das duas passa por rota aqui, e é deliberado — o que elas prendem é
// decisão de produto, não transporte. A AUTORIZAÇÃO tem casa própria, na cena.

// A recusa a quem não é admin NÃO se prende aqui: ela é do
// `TestANonAdminDoesNotReachTheInviteRoute`, na cena.

// A contagem do que cada conta possui é do `TestHoldingsAndHowTheyRead`, no
// `web/admin`.

// APAGAR UMA CONTA A MARCA, E NÃO A TIRA DO BANCO (decisão do dono): os personagens dela continuam nas mesas
// de outros mestres, e as campanhas dela passam para quem apagou. A conta deixa de entrar; o e-mail continua
// tomado, e restaurar a devolve como era, sem as campanhas que já mudaram de mão.
func TestADeletedAccountStopsEnteringAndItsCharactersStayAtTheTables(t *testing.T) {
	ctx := context.Background()
	s := newTestServer(t, adminEmail)
	admin := seedUser(t, s, adminEmail)
	player := seedUser(t, s, "jogador@t20.local")
	setPassword(t, s, player, "segredo-do-jogador")
	ownCampaign := seedCampaign(t, s, player)
	otherMaster := seedUser(t, s, "mestre@t20.local")
	otherCampaign := seedCampaign(t, s, otherMaster)
	hero := seedCharacter(t, s, player, "Herói da conta apagada")
	seedMember(t, s, otherCampaign, hero)

	// A REGRA direto, e não a rota: o que este caso prende é o que sobra de quem some, que é decisão de produto e
	// não de transporte.
	moved, err := s.accountCommands().Delete(ctx, admin, player)
	if err != nil {
		t.Fatalf("apagar a conta falhou: %v", err)
	}
	if moved != 1 {
		t.Errorf("mesas transferidas = %d, esperado 1", moved)
	}
	row, err := s.fixtureWrites().GetCampaign(ctx, ownCampaign)
	if err != nil {
		t.Fatalf("a mesa da conta apagada não podia ter sumido: %v", err)
	}
	if row.Ownerid != admin {
		t.Errorf("dono da mesa = %d, esperado o admin (%d)", row.Ownerid, admin)
	}
	// A PASSAGEM É FATO da campanha: refeita da linha do tempo, ela já tem o admin como dono.
	if kinds := assertCampaignRebuildsToItsTables(t, s, ownCampaign); !slices.Contains(kinds, "campaign-handed-over") {
		t.Errorf("a linha do tempo da campanha não tem a passagem ao admin: %v", kinds)
	}
	if seated := countRows(t, s, fmt.Sprintf(
		"SELECT COUNT(*) FROM campaign_members WHERE campaignId = %d AND characterId = %d", otherCampaign, hero)); seated != 1 {
		t.Errorf("o personagem da conta apagada saiu da mesa de outro mestre (%d assentos)", seated)
	}
	if countUsers(t, s) != 3 {
		t.Errorf("a conta apagada saiu do banco: restaram %d contas, esperado 3", countUsers(t, s))
	}
	if _, err := s.accountReads().Authenticate(ctx, "jogador@t20.local", "segredo-do-jogador"); !errors.Is(err, accounts.ErrBadCredentials) {
		t.Errorf("a conta apagada entrou (erro %v), e devia receber ErrBadCredentials", err)
	}
	if _, err := s.accountCommands().Register(ctx, account.RegisterBody{
		Email: "jogador@t20.local", Password: "outra-senha", InviteToken: openInvite(t, s, admin),
	}); !errors.Is(err, accounts.ErrEmailTaken) {
		t.Errorf("o e-mail da conta apagada abriu outra conta (erro %v), e devia continuar tomado", err)
	}

	if err := s.accountCommands().Restore(ctx, player); err != nil {
		t.Fatalf("restaurar a conta falhou: %v", err)
	}
	if _, err := s.accountReads().Authenticate(ctx, "jogador@t20.local", "segredo-do-jogador"); err != nil {
		t.Errorf("a conta restaurada não entra: %v", err)
	}
	if row, _ := s.fixtureWrites().GetCampaign(ctx, ownCampaign); row.Ownerid != admin {
		t.Errorf("restaurar devolveu a mesa ao jogador (dono %d), e ela já tinha mudado de mão", row.Ownerid)
	}
}

// setPassword troca o hash da conta pelo de `password`, para o caso que precisa entrar com ela.
func setPassword(t *testing.T, s *Server, userID int64, password string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("gerar o hash: %v", err)
	}
	if _, err := s.pools.Writes.ExecContext(context.Background(),
		"UPDATE users SET passwordHash = ? WHERE id = ?", string(hash), userID); err != nil {
		t.Fatalf("gravar a senha da conta %d: %v", userID, err)
	}
}

// openInvite é o token de um convite de conta aberto, gerado pelo admin.
func openInvite(t *testing.T, s *Server, admin int64) string {
	t.Helper()
	invite, err := s.accountCommands().RotateInvite(context.Background(), admin)
	if err != nil {
		t.Fatalf("gerar o convite: %v", err)
	}
	return invite.Token
}

// O admin não apagar a si mesmo é do
// `TestThePanelDoesNotOfferDeletingYourOwnAccount`, no `web/admin`.

func TestTheBackupIsADatabaseThatOpens(t *testing.T) {
	s := newTestServer(t, adminEmail)
	s.cfg.BackupDir = filepath.Join(t.TempDir(), "backups")
	seedUser(t, s, adminEmail)

	// A REGRA direto: o que este caso prende é que a cópia ABRE como banco, e
	// isso nunca foi do transporte.
	name, err := s.adminHost().backupDatabase(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("o backup falhou: %v", err)
	}
	name = filepath.Base(name)
	// O NOME CARREGA A DATA, e isso é do operador e não da máquina: quem procura
	// "o backup de antes do descanso" acha pelo carimbo, e a poda depende dos
	// nomes serem distintos por segundo.
	//
	// O que ele protege é a família que o `go vet` ACEITA — trocar o LAYOUT da
	// data. (Verbo errado no `fmt.Sprintf` o próprio `vet` pega, e ele roda
	// dentro do `go test`.) Sabotado com `time.RFC3339`, o nome sai
	// `t20--2026-09-04T10:36:07-03:00.db`: dois-pontos em nome de arquivo, e a
	// poda, que ordena por nome, deixa de ordenar por tempo.
	//
	// O AMBIENTE é opcional no padrão de propósito: a bancada não configura
	// `APP_ENV`, e o nome sai com dois traços seguidos. O que se prende aqui é o
	// CARIMBO, que é o que a poda usa e o que a pessoa lê — inventar uma
	// exigência sobre o ambiente seria prender o que ninguém prometeu.
	if !regexp.MustCompile(`^t20-[a-z]*-\d{8}-\d{6}\.db$`).MatchString(name) {
		t.Errorf("o backup se chama %q, e não `t20-<ambiente>-<data>-<hora>.db`", name)
	}
	copyPath := filepath.Join(s.cfg.BackupDir, name)
	if _, err := os.Stat(copyPath); err != nil {
		t.Fatalf("o backup não está no disco: %v", err)
	}
	if got := usersInDatabase(t, copyPath); got != 1 {
		t.Errorf("a cópia tem %d contas, esperado a conta semeada", got)
	}

	if backups := s.adminHost().listBackups(); len(backups) != 1 {
		t.Errorf("a listagem não devolveu o backup recém-criado: %+v", backups)
	}
}

// O estado do servidor em execução é desenhado pelo painel da administração, e é
// lá que ele se prende.

func usersInDatabase(t *testing.T, path string) int {
	t.Helper()
	database, err := openSQLite(path)
	if err != nil {
		t.Fatalf("abrir %q: %v", path, err)
	}
	defer func() { _ = database.Close() }()
	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("ler a cópia: %v", err)
	}
	return count
}

// openSQLite é o driver cru, e não o `db.Open`: o backup tem de ser legível como
// saiu, sem migração rodando por cima para tapar um problema.
func openSQLite(path string) (*sql.DB, error) {
	return sql.Open("sqlite", path)
}

// O GESTO de apagar, pela rota: a conta some. A regra de para onde vão as mesas
// é do caso acima; este é o transporte, e é por ele que o detector das gravações
// sem evento vê o que o apagar faz com a Mesa aberta (ALE-644).
func TestTheDeleteGestureRemovesTheAccount(t *testing.T) {
	s := newTestServer(t, adminEmail)
	admin := seedUser(t, s, adminEmail)
	player := seedUser(t, s, "jogador@t20.local")
	campaign := seedCampaign(t, s, player)
	hero := seedCharacterAtLevel(t, s, player, "Yrla", "Arcanista", 2, 0, 0)
	seedMember(t, s, campaign, hero)

	rec := sceneFixture{s: s}.requests(t, admin, http.MethodPost, fmt.Sprintf("/admin/usuarios/%d/apagar", player), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("apagar pela rota deu %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := s.fixtureWrites().ActiveUserByID(context.Background(), player); err == nil {
		t.Errorf("a conta %d continuou de pé depois do gesto de apagar", player)
	}
}
