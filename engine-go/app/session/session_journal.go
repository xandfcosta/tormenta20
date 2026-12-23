package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"t20engine/app"
	"t20engine/domain/live"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O COMANDO DA MESA DECIDE SOBRE A SESSÃO REFEITA DA LINHA DO TEMPO, como o da ficha e o da campanha (ver ADR 0004).
// A coluna `sessions.runtimeState` é a projeção, para a leitura desenhar a mesa.

// RebuiltSession é a sessão refeita da linha do tempo, com a posição dela que já tem (`journal.Seen`), que a
// gravação confere. A posição mora aqui, e não no `live.SessionRuntimeState`, porque ela é do diário: o domínio da
// mesa não o conhece.
type RebuiltSession struct {
	Live *live.SessionRuntimeState
	journal.Seen
}

// sessionRecorder é o registro da linha do tempo da sessão (`journal.Recorder`): o que é só da sessão — como ela
// começa, como se lê e se aplica um fato dela — e o resto é o mesmo da ficha e da campanha.
//
// O `Project` não faz nada: a projeção da sessão é UMA coluna com o estado inteiro, e não linhas que cada fato
// muda. Quem a grava é o `storedSnapshots.Record`, uma vez, do estado que já seguiu todos os fatos do gesto.
var sessionRecorder = journal.Recorder[*RebuiltSession]{
	What:       "a sessão",
	StartedBy:  "a abertura ou a gênese do boot",
	Timeline:   journal.SessionTimeline,
	StartKinds: live.WholeSessionFactKinds,
	New:        func() *RebuiltSession { return &RebuiltSession{Live: live.EmptyRuntimeState()} },
	Decode: func(kind string, payload json.RawMessage) (any, error) {
		return live.DecodeSessionFact(kind, payload)
	},
	Apply: func(s *RebuiltSession, fact any, _ string) error {
		decided, ok := fact.(live.SessionFact)
		if !ok {
			return fmt.Errorf("o fato %T não é da sessão", fact)
		}
		return live.AppliedTo(s.Live)([]live.SessionFact{decided}, nil)
	},
	Project: func(context.Context, sqlcgen.DBTX, int64, journal.Fact, string) error { return nil },
	Portrait: func(s *RebuiltSession) journal.Fact {
		return live.SessionPortrait{State: *live.DetachedState(s.Live)}
	},
}

// RecordOpened grava a abertura da sessão, no mesmo comando que a criou. Quem a chama é a campanha, que é quem abre
// sessão.
//
//	err := session.RecordOpened(ctx, q, created.ID)
func RecordOpened(ctx context.Context, q *sqlcgen.Queries, sessionID int64) error {
	return sessionRecorder.Start(ctx, q, sessionID, func() (journal.Fact, error) { return live.SessionOpened{}, nil })
}

// refusedWhenItKeptMoving faz da linha do tempo que não parou de andar uma recusa da regra, que a tela sabe dizer.
func refusedWhenItKeptMoving(sessionID int64, err error) error {
	if errors.Is(err, journal.ErrTimelineMoved) {
		return fmt.Errorf("a sessão %d não parou de mudar enquanto o pedido decidia; tente de novo: %w: %w",
			sessionID, err, app.ErrRefused)
	}
	return err
}

// Boot põe a linha do tempo de toda sessão em condição de ser refeita, antes de qualquer comando. Rodar de novo não
// grava nada.
type Boot struct{ gestureTx journal.GestureTx }

// NewBoot é o passo de subida da sessão sobre este banco.
func NewBoot(gestureTx journal.GestureTx) Boot { return Boot{gestureTx: gestureTx} }

// RecordMissingGeneses grava a gênese de toda sessão que ainda não tem linha do tempo, e o retrato da que tem uma
// que não refaz a sessão gravada.
//
// A segunda existe porque o diário alcançou os gestos da sessão aos poucos: enquanto ele não cobria todos, um gesto
// ainda sem fato mudava só a coluna. O comando decidia sobre a coluna, e a diferença não aparecia; decidindo sobre
// a sessão refeita, a mesa voltaria para antes daquele gesto. O que a mesa viu é a coluna, e o retrato a conta.
func (b Boot) RecordMissingGeneses(ctx context.Context) error {
	q := b.gestureTx.Queries(ctx)
	without, err := q.ListSessionIDsWithoutTimeline(ctx)
	if err != nil {
		return fmt.Errorf("listar as sessões sem linha do tempo: %w", err)
	}
	for _, id := range without {
		if err := b.gestureTx.Do(ctx, "gravar a gênese da sessão", func(ctx context.Context) error {
			return recordGenesis(ctx, b.gestureTx, id)
		}); err != nil {
			return err
		}
	}
	all, err := q.ListSessionIDs(ctx)
	if err != nil {
		return fmt.Errorf("listar as sessões: %w", err)
	}
	for _, id := range all {
		if err := b.portraitWhatTheTimelineMissed(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// recordGenesis grava a gênese da sessão de antes do diário: o estado gravado, inteiro.
func recordGenesis(ctx context.Context, gestureTx journal.GestureTx, sessionID int64) error {
	return sessionRecorder.Start(ctx, gestureTx.Queries(ctx), sessionID, func() (journal.Fact, error) {
		stored, err := NewSnapshots(gestureTx).Read(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		return live.SessionGenesis{State: *stored}, nil
	})
}

func (b Boot) portraitWhatTheTimelineMissed(ctx context.Context, sessionID int64) error {
	return b.gestureTx.Do(ctx, "conferir a linha do tempo da sessão", func(ctx context.Context) error {
		q := b.gestureTx.Queries(ctx)
		rebuilt, err := sessionRecorder.Load(ctx, q, sessionID)
		if err != nil {
			return err
		}
		stored, err := NewSnapshots(b.gestureTx).Read(ctx, sessionID)
		if err != nil {
			return err
		}
		same, err := sameTable(rebuilt.Live, stored)
		if err != nil || same {
			return err
		}
		slog.Warn("a linha do tempo não refaz a sessão gravada, e ganha o retrato dela", "session_id", sessionID)
		return sessionRecorder.Record(ctx, q, rebuilt, live.SessionPortrait{State: *stored})
	})
}

// sameTable diz se os dois estados são a mesma mesa, pelo que se grava deles.
func sameTable(a, b *live.SessionRuntimeState) (bool, error) {
	writtenA, err := json.Marshal(a)
	if err != nil {
		return false, fmt.Errorf("serializar a sessão: %w", err)
	}
	writtenB, err := json.Marshal(b)
	if err != nil {
		return false, fmt.Errorf("serializar a sessão: %w", err)
	}
	return string(writtenA) == string(writtenB), nil
}
