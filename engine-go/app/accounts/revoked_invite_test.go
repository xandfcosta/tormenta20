package accounts

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"t20engine/infra/config"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/db/testdb"
	"t20engine/infra/journal"
)

func TestMain(m *testing.M) { os.Exit(testdb.Run(m)) }

// O CONVITE REVOGADO NO MEIO DO CADASTRO BARRA A CONTA. A checagem do convite vem antes do bcrypt, que leva tempo,
// e o mestre pode gerar outro link nesse intervalo — o que derruba o que o jogador tem na mão. Por isso a
// transação que cria a conta confere o convite de novo (ver `docs/infra.md`, "Refazer a checagem DENTRO da
// transação").
func TestAnInviteRevokedDuringTheSignUpBarsTheAccount(t *testing.T) {
	ctx := context.Background()
	pools, err := db.OpenPools(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir o banco: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	q := sqlcgen.New(pools.Writes)
	commands := NewCommands(journal.NewGestureTx(pools), config.Config{}, CampaignsHandOver{}, func() {})

	now := dbvalue.NowISO()
	master, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email: "mestre@t20.local", Passwordhash: "x", Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("criar o mestre: %v", err)
	}
	link, err := commands.RotateInvite(ctx, master.ID)
	if err != nil {
		t.Fatalf("gerar o convite: %v", err)
	}
	// O link estava valendo quando o cadastro o conferiu…
	checked, ok := usableInviteIn(ctx, commands.gestureTx.Queries(ctx), link.Token)
	if !ok {
		t.Fatalf("o controle já estava errado: o convite recém-gerado não abre conta")
	}
	// …e o mestre gerou outro antes de a conta ser gravada.
	if _, err := commands.RotateInvite(ctx, master.ID); err != nil {
		t.Fatalf("gerar o segundo convite: %v", err)
	}

	_, err = commands.createUser(ctx, sqlcgen.CreateUserParams{
		Email: "jogador@t20.local", Passwordhash: "x", Createdat: now, Updatedat: now,
	}, &checked)
	if !errors.Is(err, ErrBadInvite) {
		t.Errorf("a conta pelo convite revogado deu %v; want ErrBadInvite", err)
	}
	if _, err := q.ActiveUserByEmail(ctx, "jogador@t20.local"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("a conta pelo convite revogado foi gravada (erro da leitura: %v)", err)
	}
}
