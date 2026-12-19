package journal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"t20engine/infra/db/sqlcgen"
)

// PortraitEvery é de quantos em quantos fatos a dona ganha um retrato: refazer o estado lê no máximo isso de fatos
// depois do último. Medido na ficha mais pesada da semente, cada fato custa ~30 µs a refazer; a campanha muda bem
// menos, e usa o mesmo intervalo.
const PortraitEvery = 50

// Recorder é o REGISTRO da linha do tempo de um tipo de dona (ver GLOSSARY, **registro**): a ÚNICA gravação de fato
// nela e o único jeito de refazer o estado dela. O que é da dona vem nos campos; o que vale para toda dona mora aqui,
// e é por ser um só que a ficha e a campanha não divergem no que garantem:
//
//   - o fato e a projeção entram no mesmo comando, e fora de comando o registro recusa;
//   - o estado que o comando refez segue cada fato gravado, e o segundo decisor do comando decide sobre ele;
//   - ao cruzar um múltiplo do `PortraitEvery`, o retrato sai do estado REFEITO, e não da projeção: uma gravação por
//     fora da projeção não entra na história;
//   - o fato antes do começo é recusado, e o começo só se grava na linha do tempo vazia.
//
// Uso, na dona:
//
//	var sheetRecorder = journal.Recorder[*CharacterState]{What: "a ficha", Timeline: journal.CharacterTimeline, ...}
//	state, err := sheetRecorder.Load(ctx, q, characterID)
//	err = sheetRecorder.Record(ctx, q, characterID, fact)
type Recorder[S any] struct {
	// What nomeia a dona nas recusas ("a ficha"), e StartedBy diz como ela começa ("o nascimento, a cópia ou a
	// gênese do boot"): a recusa diz o que faltou.
	What, StartedBy string
	// Timeline é a linha do tempo da dona de id `id`.
	Timeline func(id int64) Timeline
	// StartKinds são os fatos que trazem a dona inteira — o começo e o retrato —: refazer parte do último deles.
	StartKinds []string
	// New é o estado vazio, antes do primeiro fato.
	New func() S
	// Decode lê um fato gravado; Apply o aplica ao estado, gravado em `recordedAt`. Os dois recebem também o fato
	// recém-gravado, ainda na forma em que o comando o decidiu.
	Decode func(kind string, payload json.RawMessage) (any, error)
	Apply  func(state S, fact any, recordedAt string) error
	// Project grava o fato na projeção, pela transação do comando. O fato que não muda a projeção — o começo, o
	// retrato — não chega aqui: a projeção já é ele.
	Project func(ctx context.Context, tx sqlcgen.DBTX, id int64, fact Fact, recordedAt string) error
	// Portrait é o estado inteiro como o fato de retrato.
	Portrait func(state S) Fact
}

// keptStateKey é a chave do estado que o comando guarda: o nome da linha do tempo, que é único entre as donas.
type keptStateKey struct{ timeline string }

// keptState é o estado refeito e o último fato que ele já tem: é pela posição que o retrato sabe quando sai.
type keptState[S any] struct {
	state    S
	position int64
}

// ErrNoTimeline é a dona sem linha do tempo para refazer. Para a campanha, é a que não existe: apagá-la leva a
// linha do tempo junto, e toda campanha viva começa pela abertura ou pela gênese do boot.
var ErrNoTimeline = errors.New("sem linha do tempo")

// Load é o estado da dona refeito da linha do tempo. Dentro de um comando, uma vez: todo decisor do comando age sobre
// o que o primeiro refez, que o `Record` mantém em dia a cada fato gravado. Fora de um, cada chamada refaz pelo pool
// de leitura — é onde decide o comando que confere antes da transação (ADR 0014). A dona sem linha do tempo volta
// como `ErrNoTimeline`.
func (r Recorder[S]) Load(ctx context.Context, q *sqlcgen.Queries, id int64) (S, error) {
	kept, err := r.load(ctx, q, id)
	if err != nil {
		var none S
		return none, err
	}
	return kept.state, nil
}

func (r Recorder[S]) load(ctx context.Context, q *sqlcgen.Queries, id int64) (*keptState[S], error) {
	timeline := r.Timeline(id)
	if kept, found := KeptInGesture[*keptState[S]](ctx, keptStateKey{timeline.name}); found {
		return kept, nil
	}
	recorded, err := TimelineFromLastStart(ctx, q, timeline, r.StartKinds...)
	if err != nil {
		return nil, err
	}
	if len(recorded) == 0 {
		return nil, fmt.Errorf("%s %d não tem linha do tempo para refazer; ela começa por %s: %w", r.What, id,
			r.StartedBy, ErrNoTimeline)
	}
	kept := &keptState[S]{state: r.New()}
	for _, fact := range recorded {
		decoded, err := r.Decode(fact.Kind, fact.Payload)
		if err != nil {
			return nil, fmt.Errorf("refazer %s %d: %w", r.What, id, err)
		}
		if err := r.Apply(kept.state, decoded, fact.RecordedAt); err != nil {
			return nil, fmt.Errorf("refazer %s %d no fato %d (%s): %w", r.What, id, fact.Position, fact.Kind, err)
		}
		kept.position = fact.Position
	}
	KeepInGesture(ctx, keptStateKey{timeline.name}, kept)
	return kept, nil
}

// Record grava os fatos que um decisor tirou da dona. A dona sem linha do tempo recusa: toda dona começa pelo fato
// de começo (`Start`), e uma gênese gravada aqui esconderia a que escapou dele.
func (r Recorder[S]) Record(ctx context.Context, q *sqlcgen.Queries, id int64, facts ...Fact) error {
	if len(facts) == 0 {
		return nil
	}
	return r.append(ctx, q, id, func() (Fact, error) {
		return nil, fmt.Errorf("%s %d não tem linha do tempo, e o fato %s só se grava depois de %s", r.What, id,
			facts[0].FactKind(), r.StartedBy)
	}, facts)
}

// Start grava o primeiro fato da linha do tempo, que traz a dona inteira: o nascimento, a abertura, a gênese. Sobre
// a dona que já tem algum ele recusa — o `Append` gravaria o começo só na linha vazia, e ele sumiria sem ninguém
// saber. `first` só é montado depois dessa conferência, porque montar lê a dona inteira.
func (r Recorder[S]) Start(ctx context.Context, q *sqlcgen.Queries, id int64, first func() (Fact, error)) error {
	recorded, err := FactsIn(ctx, q, r.Timeline(id))
	if err != nil {
		return err
	}
	if recorded != 0 {
		return fmt.Errorf("%s %d já tem %d fatos, e o começo (%s) só se grava como o primeiro", r.What, id,
			recorded, r.StartedBy)
	}
	fact, err := first()
	if err != nil {
		return err
	}
	return r.append(ctx, q, id, func() (Fact, error) { return fact, nil }, nil)
}

// append grava os fatos, com o que a linha do tempo vazia ganha antes deles (como a gênese do `Append`), projeta
// cada um, faz o estado guardado segui-los e, ao cruzar um múltiplo do `PortraitEvery`, grava o retrato.
func (r Recorder[S]) append(
	ctx context.Context, q *sqlcgen.Queries, id int64, onEmpty func() (Fact, error), facts []Fact,
) error {
	conn, open := OpenTx(ctx)
	if !open {
		return fmt.Errorf("gravar na linha do tempo (%s %d) pede um comando aberto (journal.GestureTx.Do)",
			r.What, id)
	}
	timeline := r.Timeline(id)
	kept, isKept := KeptInGesture[*keptState[S]](ctx, keptStateKey{timeline.name})
	before := int64(0)
	if isKept {
		before = kept.position
	} else {
		var err error
		if before, err = FactsIn(ctx, q, timeline); err != nil {
			return err
		}
	}
	recordedAt, err := Append(ctx, q, timeline, onEmpty, facts...)
	if err != nil {
		return err
	}
	for _, fact := range facts {
		if err := r.Project(ctx, conn, id, fact, recordedAt); err != nil {
			return fmt.Errorf("projetar o fato %s (%s %d): %w", fact.FactKind(), r.What, id, err)
		}
	}
	if isKept {
		if err := r.follow(kept, id, recordedAt, facts); err != nil {
			return err
		}
	}
	if (before+int64(len(facts)))/PortraitEvery == before/PortraitEvery {
		return nil
	}
	if kept, err = r.load(ctx, q, id); err != nil {
		return err
	}
	portrait := r.Portrait(kept.state)
	if recordedAt, err = Append(ctx, q, timeline, onEmpty, portrait); err != nil {
		return err
	}
	return r.follow(kept, id, recordedAt, []Fact{portrait})
}

// follow aplica ao estado guardado os fatos que o comando acabou de gravar, para o resto do comando decidir sobre ele.
func (r Recorder[S]) follow(kept *keptState[S], id int64, recordedAt string, facts []Fact) error {
	for _, fact := range facts {
		if err := r.Apply(kept.state, fact, recordedAt); err != nil {
			return fmt.Errorf("seguir o fato %s (%s %d): %w", fact.FactKind(), r.What, id, err)
		}
		kept.position++
	}
	return nil
}
