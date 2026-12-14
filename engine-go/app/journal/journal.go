// Package journal grava os fatos no diário e os lê de volta (ver "diário",
// "fato", "linha do tempo" e "gênese" no GLOSSARY.md).
//
// O pacote não sabe o que um fato FAZ: isso é de quem o define (`live` para a
// sessão). Ele sabe três coisas — onde a linha do tempo termina, que a primeira
// gravação dela leva a gênese antes, e quem fez o gesto.
package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// Fact é o que se grava: um nome (`kind`) e o resto vira o `payload` em JSON.
type Fact interface {
	FactKind() string
}

// Timeline é uma linha do tempo e a linha do banco que é dona dela. O dono é o
// que leva a história junto quando a sessão ou o herói são apagados.
type Timeline struct {
	name        string
	sessionID   int64
	characterID int64
	// duringSessionID é a sessão em que o gesto da ficha aconteceu, quando havia uma ativa. Não é dona.
	duringSessionID int64
}

// SessionTimeline é a linha do tempo de uma sessão.
func SessionTimeline(sessionID int64) Timeline {
	return Timeline{name: fmt.Sprintf("session/%d", sessionID), sessionID: sessionID}
}

// CharacterTimeline é a linha do tempo de um herói, com a sessão ativa em que o gesto acontece (zero: nenhuma).
func CharacterTimeline(characterID, duringSessionID int64) Timeline {
	return Timeline{name: fmt.Sprintf("character/%d", characterID), characterID: characterID,
		duringSessionID: duringSessionID}
}

// BoardTimeline é a linha do tempo de uma aba do tabuleiro. A dona é a sessão: apagá-la leva a história das abas
// junto, e os fatos de todas as abas e os da sessão se juntam numa linha só pela ordem do `id` do fato.
func BoardTimeline(sessionID int64, boardID string) Timeline {
	return Timeline{name: "board/" + boardID, sessionID: sessionID}
}

type actorKey struct{}

type gestureNameKey struct{}

// WithGesture diz como saber o gesto em curso, para o fato da ficha levar o nome dele. Uma função, e não o
// nome: a borda sabe a rota inteira só depois de o roteador terminar, e o fato se grava no fim do gesto.
//
//	ctx = journal.WithGesture(ctx, func() string { return r.Method + " " + chi.RouteContext(ctx).RoutePattern() })
func WithGesture(ctx context.Context, name func() string) context.Context {
	return context.WithValue(ctx, gestureNameKey{}, name)
}

func gestureOf(ctx context.Context) string {
	if name, ok := ctx.Value(gestureNameKey{}).(func() string); ok {
		return name()
	}
	return ""
}

// WithActor diz quem está fazendo o gesto, para o diário gravar.
//
// Quem chama é a borda, uma vez, onde a conta é conhecida: o caso de uso não
// recebe a conta por parâmetro em cada gesto.
//
//	ctx = journal.WithActor(r.Context(), user.ID)
func WithActor(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, actorKey{}, userID)
}

// actorOf é quem fez o gesto, ou nulo: o trabalho de fundo, que não tem conta,
// também grava fatos.
func actorOf(ctx context.Context) sql.NullInt64 {
	userID, ok := ctx.Value(actorKey{}).(int64)
	return sql.NullInt64{Int64: userID, Valid: ok}
}

// Append grava os fatos no fim da linha do tempo. Quando ela ainda não tem
// nenhum, grava antes a gênese, que é o estado de ANTES dos fatos.
//
// `q` tem de estar numa transação junto com a projeção: o que garante que fato
// e projeção entrem no mesmo commit é quem chama, e o guarda do diário
// (`TestEveryProjectionWriteCommitsWithItsFact`) acusa quem gravar um sem o
// outro.
func Append(ctx context.Context, q *sqlcgen.Queries, timeline Timeline, genesis func() Fact, facts ...Fact) error {
	head, err := q.TimelineHead(ctx, timeline.name)
	if err != nil {
		return fmt.Errorf("ler o fim da linha do tempo %s: %w", timeline.name, err)
	}
	if head == 0 {
		facts = append([]Fact{genesis()}, facts...)
	}
	actor, now := actorOf(ctx), dbvalue.NowISO()
	for i, fact := range facts {
		payload, err := json.Marshal(fact)
		if err != nil {
			return fmt.Errorf("serializar o fato %s da linha do tempo %s: %w", fact.FactKind(), timeline.name, err)
		}
		if err := q.AppendFact(ctx, sqlcgen.AppendFactParams{
			Timeline:    timeline.name,
			Position:    head + int64(i) + 1,
			Kind:        fact.FactKind(),
			Payload:     string(payload),
			ActorId:     actor,
			RecordedAt:  now,
			SessionId:   sql.NullInt64{Int64: timeline.sessionID, Valid: timeline.sessionID != 0},
			CharacterId: sql.NullInt64{Int64: timeline.characterID, Valid: timeline.characterID != 0},
			DuringSessionId: sql.NullInt64{Int64: timeline.duringSessionID,
				Valid: timeline.duringSessionID != 0},
		}); err != nil {
			return fmt.Errorf("gravar o fato %s na posição %d da linha do tempo %s: %w",
				fact.FactKind(), head+int64(i)+1, timeline.name, err)
		}
	}
	return nil
}

// Recorded é um fato como o diário o guarda.
type Recorded struct {
	Position   int64
	Kind       string
	Payload    []byte
	ActorID    int64
	RecordedAt string
}

// TimelineOf devolve a linha do tempo inteira, em ordem.
func TimelineOf(ctx context.Context, q *sqlcgen.Queries, timeline Timeline) ([]Recorded, error) {
	rows, err := q.TimelineFacts(ctx, timeline.name)
	if err != nil {
		return nil, fmt.Errorf("ler a linha do tempo %s: %w", timeline.name, err)
	}
	recorded := make([]Recorded, 0, len(rows))
	for _, row := range rows {
		recorded = append(recorded, Recorded{
			Position: row.Position, Kind: row.Kind, Payload: []byte(row.Payload),
			ActorID: row.Actorid.Int64, RecordedAt: row.Recordedat,
		})
	}
	return recorded, nil
}
