package journal

import (
	"context"

	"t20engine/infra/db/sqlcgen"
)

// SavepointStep é o passo do ponto de retorno de um gesto aninhado.
type SavepointStep int

const (
	// SavepointOpened é o SAVEPOINT: o que se gravar daqui em diante pode voltar.
	SavepointOpened SavepointStep = iota
	// SavepointUndone é o ROLLBACK TO: o que se gravou desde o ponto foi desfeito.
	SavepointUndone
	// SavepointReleased é o RELEASE: o ponto some, e o que ficou é do gesto de fora.
	SavepointReleased
)

// SavepointObserver ouve os pontos de retorno do gesto aninhado, na transação dele. Quem o usa é o guarda do
// diário, que acompanha a gravação pelo gancho do SQLite e não vê o `ROLLBACK TO`: sem o aviso, o fato que o
// ponto desfez absolveria a projeção que o gesto de fora deixou. A produção não pendura observador nenhum.
type SavepointObserver func(ctx context.Context, tx sqlcgen.DBTX, step SavepointStep) error

type savepointObserverKey struct{}

// WithSavepointObserver pendura o observador no contexto: os gestos aninhados abertos com ele o avisam.
//
//	ctx = journal.WithSavepointObserver(ctx, watch.savepoint)
func WithSavepointObserver(ctx context.Context, observe SavepointObserver) context.Context {
	return context.WithValue(ctx, savepointObserverKey{}, observe)
}

// tellSavepoint avisa o observador do contexto, quando há um.
func tellSavepoint(ctx context.Context, tx sqlcgen.DBTX, step SavepointStep) error {
	if observe, ok := ctx.Value(savepointObserverKey{}).(SavepointObserver); ok {
		return observe(ctx, tx, step)
	}
	return nil
}
