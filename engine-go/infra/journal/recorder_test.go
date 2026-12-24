package journal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"t20engine/infra/db/sqlcgen"
)

// O REGISTRO sobre um estado de brinquedo: um contador que começa num valor, soma, e se retrata inteiro. O que se
// prova aqui é o que o registro faz por QUALQUER dona — a ficha e a campanha têm as linhas do tempo de ouro delas.

type tally struct {
	Total int
	Seen
}

type tallyStarted struct{ Total int }

func (tallyStarted) FactKind() string { return "tally-started" }

type tallyAdded struct{ N int }

func (tallyAdded) FactKind() string { return "tally-added" }

type tallyPortrait struct{ Total int }

func (tallyPortrait) FactKind() string { return "tally-portrait" }

// tallyBench é o registro do contador, e o que ele viu: quantos fatos decodificou ao refazer e o que projetou.
type tallyBench struct {
	gestureTx GestureTx
	recorder  Recorder[*tally]
	decoded   int
	projected []string
}

const tallyOwner = 1

func newTallyBench(t *testing.T) *tallyBench {
	t.Helper()
	bench := &tallyBench{gestureTx: newGestureTxBench(t)}
	err := bench.gestureTx.Do(t.Context(), "abrir a dona da linha do tempo", func(ctx context.Context) error {
		conn := bench.gestureTx.Conn(ctx)
		if _, err := conn.ExecContext(ctx, insertAccount, "dona@t20.local"); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx,
			`INSERT INTO campaigns (id, name, ownerId, createdAt, updatedAt) VALUES (?, 'Contador', 1, 'd', 'd')`,
			tallyOwner)
		return err
	})
	if err != nil {
		t.Fatalf("abrir a dona: %v", err)
	}
	bench.recorder = Recorder[*tally]{
		What:       "o contador",
		StartedBy:  "o começo do contador",
		Timeline:   CampaignTimeline,
		StartKinds: []string{tallyStarted{}.FactKind(), tallyPortrait{}.FactKind()},
		New:        func() *tally { return &tally{} },
		Decode: func(kind string, payload json.RawMessage) (any, error) {
			bench.decoded++
			var fact Fact
			switch kind {
			case tallyStarted{}.FactKind():
				fact = &tallyStarted{}
			case tallyAdded{}.FactKind():
				fact = &tallyAdded{}
			case tallyPortrait{}.FactKind():
				fact = &tallyPortrait{}
			default:
				return nil, fmt.Errorf("fato desconhecido %q", kind)
			}
			err := json.Unmarshal(payload, fact)
			return fact, err
		},
		Apply: func(state *tally, fact any, _ string) error {
			switch f := fact.(type) {
			case tallyStarted:
				state.Total = f.Total
			case *tallyStarted:
				state.Total = f.Total
			case tallyAdded:
				state.Total += f.N
			case *tallyAdded:
				state.Total += f.N
			case tallyPortrait:
				state.Total = f.Total
			case *tallyPortrait:
				state.Total = f.Total
			default:
				return fmt.Errorf("o contador não sabe aplicar %T", fact)
			}
			return nil
		},
		Project: func(_ context.Context, _ sqlcgen.DBTX, _ int64, _ *tally, fact Fact, recordedAt string) error {
			if recordedAt == "" {
				return fmt.Errorf("o fato %s chegou à projeção sem carimbo", fact.FactKind())
			}
			bench.projected = append(bench.projected, fact.FactKind())
			return nil
		},
		Portrait: func(state *tally) (Fact, error) { return tallyPortrait{Total: state.Total}, nil },
	}
	return bench
}

func (b *tallyBench) do(t *testing.T, work func(ctx context.Context, q *sqlcgen.Queries) error) error {
	t.Helper()
	return b.gestureTx.Do(t.Context(), "mexer no contador", func(ctx context.Context) error {
		return work(ctx, b.gestureTx.Queries(ctx))
	})
}

func (b *tallyBench) start(t *testing.T, total int) {
	t.Helper()
	if err := b.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		return b.recorder.Start(ctx, q, tallyOwner, func() (Fact, error) { return tallyStarted{Total: total}, nil })
	}); err != nil {
		t.Fatalf("começar o contador: %v", err)
	}
}

// add soma `n` num comando que decide sobre o contador refeito dentro dele.
func (b *tallyBench) add(t *testing.T, n int) error {
	t.Helper()
	return b.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		state, err := b.recorder.Load(ctx, q, tallyOwner)
		if err != nil {
			return err
		}
		return b.recorder.Record(ctx, q, state, tallyAdded{N: n})
	})
}

// decided é o contador refeito FORA de comando, como o comando que decide antes da transação o refaz (ADR 0014).
func (b *tallyBench) decided(t *testing.T) *tally {
	t.Helper()
	state, err := b.recorder.Load(t.Context(), b.gestureTx.Queries(t.Context()), tallyOwner)
	if err != nil {
		t.Fatalf("refazer o contador fora de comando: %v", err)
	}
	return state
}

func (b *tallyBench) kinds(t *testing.T) []string {
	t.Helper()
	recorded, err := TimelineOf(t.Context(), b.gestureTx.Queries(t.Context()), CampaignTimeline(tallyOwner))
	if err != nil {
		t.Fatalf("ler a linha do tempo: %v", err)
	}
	kinds := make([]string, len(recorded))
	for i, fact := range recorded {
		kinds[i] = fact.Kind
	}
	return kinds
}

// A LINHA DO TEMPO COMEÇA PELO FATO DE COMEÇO, e só por ele: o fato gravado antes é recusado, porque uma gênese
// gravada ali esconderia a dona que escapou do começo, e o começo repetido também, porque ele é sempre o primeiro.
func TestTheRecorderStartsOnlyAnEmptyTimelineAndRefusesFactsBeforeIt(t *testing.T) {
	bench := newTallyBench(t)

	err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		return bench.recorder.RecordWithoutReading(ctx, q, tallyOwner, tallyAdded{N: 1})
	})
	if err == nil || !strings.Contains(err.Error(), "não tem linha do tempo") {
		t.Errorf("o fato antes do começo foi gravado (erro %v)", err)
	}

	bench.start(t, 10)
	err = bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		return bench.recorder.Start(ctx, q, tallyOwner, func() (Fact, error) { return tallyStarted{Total: 99}, nil })
	})
	if err == nil || !strings.Contains(err.Error(), "já tem 1 fatos") {
		t.Errorf("o começo repetido foi gravado (erro %v)", err)
	}
	if got := bench.kinds(t); strings.Join(got, ",") != "tally-started" {
		t.Errorf("a linha do tempo é %v; want só o começo", got)
	}
}

// FORA DE COMANDO NÃO SE GRAVA: o fato sairia num commit e a projeção em outro.
func TestTheRecorderRefusesToRecordOutsideACommand(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)

	ctx := t.Context()
	err := bench.recorder.RecordWithoutReading(ctx, bench.gestureTx.Queries(ctx), tallyOwner, tallyAdded{N: 1})
	if err == nil || !strings.Contains(err.Error(), "pede um comando aberto") {
		t.Errorf("gravou fora de comando (erro %v)", err)
	}
}

// DENTRO DO COMANDO, O ESTADO REFEITO SEGUE OS FATOS: o segundo decisor do comando decide sobre o que o primeiro
// gravou, sem refazer do banco, e cada fato gravado chega à projeção com o carimbo dele.
func TestTheRecorderKeepsTheRebuiltStateInStepWithinACommand(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)

	err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		first, err := bench.recorder.Load(ctx, q, tallyOwner)
		if err != nil {
			return err
		}
		if err := bench.recorder.Record(ctx, q, first, tallyAdded{N: 5}, tallyAdded{N: 2}); err != nil {
			return err
		}
		decodedBefore := bench.decoded
		again, err := bench.recorder.Load(ctx, q, tallyOwner)
		if err != nil {
			return err
		}
		if again != first || again.Total != 17 {
			t.Errorf("o segundo decisor viu %+v (o mesmo estado: %v); want o mesmo, com 17", again, again == first)
		}
		if bench.decoded != decodedBefore {
			t.Errorf("o segundo decisor refez do banco (%d fatos decodificados)", bench.decoded-decodedBefore)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("o comando falhou: %v", err)
	}
	if got := strings.Join(bench.projected, ","); got != "tally-added,tally-added" {
		t.Errorf("a projeção recebeu %q; want os dois fatos, e não o começo", got)
	}
}

// O RETRATO SAI AO CRUZAR UM MÚLTIPLO DE 50 FATOS, e refazer parte dele: o estado refeito num comando novo lê só o
// retrato e os fatos de depois, e dá o mesmo total.
func TestTheRecorderTakesAPortraitEveryFiftyFactsAndRebuildsFromIt(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)
	for range 60 {
		if err := bench.add(t, 1); err != nil {
			t.Fatalf("somar: %v", err)
		}
	}

	kinds := bench.kinds(t)
	portraits := []int{}
	for i, kind := range kinds {
		if kind == "tally-portrait" {
			portraits = append(portraits, i+1)
		}
	}
	if len(portraits) != 1 || portraits[0] != 51 {
		t.Fatalf("os retratos estão nas posições %v de %d fatos; want um só, na 51", portraits, len(kinds))
	}

	bench.decoded = 0
	var total int
	if err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		state, err := bench.recorder.Load(ctx, q, tallyOwner)
		if err != nil {
			return err
		}
		total = state.Total
		return nil
	}); err != nil {
		t.Fatalf("refazer: %v", err)
	}
	if total != 70 {
		t.Errorf("o contador refeito tem %d; want 70", total)
	}
	if want := len(kinds) - 50; bench.decoded != want {
		t.Errorf("refazer decodificou %d fatos; want %d, do retrato em diante", bench.decoded, want)
	}
}

// A GRAVAÇÃO CONFERE A POSIÇÃO VISTA: o comando que decidiu sobre o contador na posição 1 e chega para gravar com a
// linha na 2 decidiu sobre um contador que não existe mais. O registro recusa, e nada do que ele decidiu é gravado.
func TestTheRecorderRefusesWhenTheTimelineMovedSinceTheDecision(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)
	stale := bench.decided(t)
	if err := bench.add(t, 1); err != nil {
		t.Fatalf("a outra aba somar: %v", err)
	}

	err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		return bench.recorder.Record(ctx, q, stale, tallyAdded{N: 5})
	})
	if !errors.Is(err, ErrTimelineMoved) {
		t.Fatalf("gravar sobre a decisão velha devolveu %v; want ErrTimelineMoved", err)
	}
	if got := strings.Join(bench.kinds(t), ","); got != "tally-started,tally-added" {
		t.Errorf("a linha do tempo é %q; want o começo e a soma da outra aba, sem a decisão velha", got)
	}
	if got := strings.Join(bench.projected, ","); got != "tally-added" {
		t.Errorf("a projeção recebeu %q; want só a soma da outra aba", got)
	}
}

// A DECISÃO TOMADA FORA DO COMANDO GRAVA MAIS DE UMA VEZ nele: a segunda gravação não é a linha andando, é a
// mesma decisão seguindo, e o resto do comando decide sobre o estado que ela já tem.
func TestTheDecisionTakenBeforeTheCommandRecordsTwiceAndStaysInStep(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)
	state := bench.decided(t)

	err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		if err := bench.recorder.Record(ctx, q, state, tallyAdded{N: 5}); err != nil {
			return err
		}
		if err := bench.recorder.Record(ctx, q, state, tallyAdded{N: 2}); err != nil {
			return err
		}
		again, err := bench.recorder.Load(ctx, q, tallyOwner)
		if err != nil {
			return err
		}
		if again != state || again.Total != 17 {
			t.Errorf("o resto do comando viu %+v (o mesmo estado: %v); want o da decisão, com 17", again, again == state)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("o comando falhou: %v", err)
	}
}

// O ESTADO QUE NÃO VEIO DO REGISTRO NÃO GRAVA: sem ter sido refeito, ele não diz posição nenhuma, e o "visto na
// posição 0" passaria por uma linha do tempo vazia.
func TestTheRecorderRefusesAStateItDidNotRebuild(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)

	err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		return bench.recorder.Record(ctx, q, &tally{}, tallyAdded{N: 1})
	})
	if err == nil || !strings.Contains(err.Error(), "não foi refeito") {
		t.Errorf("gravou sobre um estado que o registro não refez (erro %v)", err)
	}
}

// A REPETIÇÃO REFAZ E DECIDE DE NOVO: a primeira tentativa perde para a outra aba, e a segunda decide sobre o
// contador que já tem a soma dela. A tentativa que perde sempre desiste depois de `MovedTimelineAttempts`.
func TestRetryWhenTimelineMovedDecidesAgainOnTheNewState(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)

	attempts := 0
	err := RetryWhenTimelineMoved(func() error {
		attempts++
		state := bench.decided(t)
		if attempts == 1 {
			if err := bench.add(t, 1); err != nil {
				t.Fatalf("a outra aba somar: %v", err)
			}
		}
		decision := tallyAdded{N: 100 - state.Total}
		return bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
			return bench.recorder.Record(ctx, q, state, decision)
		})
	})
	if err != nil || attempts != 2 {
		t.Fatalf("a repetição devolveu %v em %d tentativas; want sucesso na segunda", err, attempts)
	}
	if total := bench.decided(t).Total; total != 100 {
		t.Errorf("o contador ficou em %d; want 100, decidido sobre o 11 da outra aba", total)
	}

	attempts = 0
	err = RetryWhenTimelineMoved(func() error {
		attempts++
		return fmt.Errorf("a aba perdeu: %w", ErrTimelineMoved)
	})
	if !errors.Is(err, ErrTimelineMoved) || attempts != MovedTimelineAttempts {
		t.Errorf("a tentativa que sempre perde devolveu %v em %d tentativas; want ErrTimelineMoved em %d",
			err, attempts, MovedTimelineAttempts)
	}
}

// O COMANDO QUE NÃO GRAVA FATO CONFERE A POSIÇÃO DO MESMO JEITO: apagar a campanha decide sobre ela, mas o que ele
// escreve não é um fato da linha do tempo. A conferência sem gravar recusa a decisão velha, aceita a de agora, e
// não escreve nada nas duas.
func TestConfirmingWithoutRecordingRefusesTheDecisionTheTimelineLeftBehind(t *testing.T) {
	bench := newTallyBench(t)
	bench.start(t, 10)
	stale := bench.decided(t)
	if err := bench.add(t, 1); err != nil {
		t.Fatalf("a outra aba somar: %v", err)
	}

	err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		return bench.recorder.ConfirmUnmoved(ctx, q, stale)
	})
	if !errors.Is(err, ErrTimelineMoved) {
		t.Errorf("conferir a decisão velha devolveu %v; want ErrTimelineMoved", err)
	}
	fresh := bench.decided(t)
	if err := bench.do(t, func(ctx context.Context, q *sqlcgen.Queries) error {
		return bench.recorder.ConfirmUnmoved(ctx, q, fresh)
	}); err != nil {
		t.Errorf("conferir a decisão de agora devolveu %v; want nil", err)
	}
	if got := strings.Join(bench.kinds(t), ","); got != "tally-started,tally-added" {
		t.Errorf("a linha do tempo é %q; want só o começo e a soma da outra aba — conferir não grava", got)
	}
	ctx := t.Context()
	if err := bench.recorder.ConfirmUnmoved(ctx, bench.gestureTx.Queries(ctx), fresh); err == nil {
		t.Error("conferir fora de comando passou; want recusa — fora da transação a linha pode andar logo depois")
	}
}
