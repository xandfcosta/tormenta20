package accounts

import (
	"context"
	"database/sql"
	"fmt"

	"t20engine/app"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// ErrCannotDeleteSelf é a conta de quem pede.
//
// Não é paranoia: a lista da administração mostra a SUA linha, com o mesmo menu
// das outras, e apagar-se levaria as suas mesas para lugar nenhum — o `Delete`
// transfere as campanhas para quem apaga, e não há para quem transferir quando
// os dois são a mesma pessoa.
var ErrCannotDeleteSelf = fmt.Errorf("ninguém apaga a própria conta: %w", app.ErrRefused)

// Roster é o ELENCO de contas do servidor visto por quem administra.
type Roster struct {
	gate Gate
}

func NewRoster(gate Gate) Roster { return Roster{gate: gate} }

// Delete apaga a conta e passa as campanhas dela a quem apagou, numa transação só — meia exclusão deixaria mesas
// com um dono que não entra mais.
//
// APAGAR MARCA, E NÃO TIRA A LINHA (decisão do dono): os personagens da conta continuam nas mesas de outros
// mestres, e a linha apagada os levaria pela cascata. A conta marcada não entra (`ActiveUserByEmail`,
// `ActiveUserByID`), o e-mail dela continua tomado, e o `Restore` a devolve.
//
// Devolve QUANTAS campanhas mudaram de mão, que é o número que a tela diz em voz alta antes de confirmar.
func (r Roster) Delete(ctx context.Context, requester, accountID int64) (int64, error) {
	if accountID == requester {
		return 0, ErrCannotDeleteSelf
	}
	var moved int64
	err := r.gate.gestureTx.Do(ctx, "apagar a conta", func(ctx context.Context) error {
		q := r.gate.gestureTx.Queries(ctx)
		now := dbvalue.NowISO()
		marked, err := q.MarkAccountDeleted(ctx, sqlcgen.MarkAccountDeletedParams{
			Userid: accountID, Deletedby: sql.NullInt64{Int64: requester, Valid: true}, Deletedat: now,
		})
		if err != nil {
			return fmt.Errorf("marcar a conta %d como apagada: %w", accountID, err)
		}
		if marked == 0 {
			return fmt.Errorf("a conta %d já estava apagada: %w", accountID, app.ErrRefused)
		}
		transferred, err := q.TransferCampaigns(ctx, sqlcgen.TransferCampaignsParams{
			NewOwnerId: requester, UpdatedAt: now, OldOwnerId: accountID,
		})
		if err != nil {
			return fmt.Errorf("passar as campanhas da conta %d para %d: %w", accountID, requester, err)
		}
		moved = transferred
		return nil
	})
	if err != nil {
		return 0, err
	}
	return moved, nil
}

// Restore devolve a conta apagada: ela volta a entrar, com as fichas que tinha. As campanhas que mudaram de mão
// ao apagar ficam com quem as recebeu — restaurar não desfaz o que a mesa fez com elas desde então.
func (r Roster) Restore(ctx context.Context, accountID int64) error {
	return r.gate.gestureTx.Do(ctx, "restaurar a conta", func(ctx context.Context) error {
		restored, err := r.gate.gestureTx.Queries(ctx).RestoreAccount(ctx, accountID)
		if err != nil {
			return fmt.Errorf("restaurar a conta %d: %w", accountID, err)
		}
		if restored == 0 {
			return fmt.Errorf("a conta %d não está apagada: %w", accountID, app.ErrRefused)
		}
		return nil
	})
}
