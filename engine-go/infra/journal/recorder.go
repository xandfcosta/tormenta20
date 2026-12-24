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
//   - a gravação recebe o estado sobre o qual o comando decidiu, e recusa se a linha do tempo andou desde a
//     posição que ele viu (`ErrTimelineMoved`); o fato que não depende do que a dona tem se grava sem leitura, e o
//     comando que decide sobre a dona sem gravar fato nela confere a posição do mesmo jeito (`ConfirmUnmoved`);
//   - o estado que o comando refez segue cada fato gravado, e o segundo decisor do comando decide sobre ele;
//   - ao cruzar um múltiplo do `PortraitEvery`, o retrato sai do estado REFEITO, e não da projeção: uma gravação por
//     fora da projeção não entra na história;
//   - o fato antes do começo é recusado, e o começo só se grava na linha do tempo vazia.
//
// Uso, na dona:
//
//	var sheetRecorder = journal.Recorder[*CharacterState]{What: "a ficha", Timeline: journal.CharacterTimeline, ...}
//	state, err := sheetRecorder.Load(ctx, q, characterID)
//	err = sheetRecorder.Record(ctx, q, state, fact)
type Recorder[S Rebuilt] struct {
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
	// retrato — não chega aqui: a projeção já é ele. `before` é o estado que o comando guarda, ainda sem este fato, e
	// o vazio (nil) quando a gravação não refez a dona (`RecordWithoutReading`).
	Project func(ctx context.Context, tx sqlcgen.DBTX, id int64, before S, fact Fact, recordedAt string) error
	// Portrait é o estado inteiro como o fato de retrato.
	Portrait func(state S) (Fact, error)
}

// Seen é a POSIÇÃO VISTA (ver GLOSSARY): de que dona é o estado refeito e até que fato da linha do tempo dela ele
// já tem. O estado da dona a EMBUTE, e é por ela que a gravação sabe se a linha andou desde a decisão.
//
// Ela mora no estado, e não num valor que o comando carrega ao lado, porque o estado já viaja do decisor até a
// gravação: um segundo valor seria um segundo parâmetro a esquecer, ou a trocar pelo de outra dona.
type Seen struct {
	id       int64
	position int64
	rebuilt  bool
}

func (s *Seen) seen() *Seen { return s }

// Rebuilt é o estado de uma dona que o registro refaz: o que embute `Seen`. O método é fechado do pacote, então só
// o que embute o `Seen` o cumpre.
type Rebuilt interface{ seen() *Seen }

// ErrTimelineMoved é a linha do tempo que andou entre a decisão e a gravação: o comando decidiu sobre uma dona que
// não existe mais. Quem decidiu fora da transação refaz e decide de novo (`RetryWhenTimelineMoved`).
var ErrTimelineMoved = errors.New("a linha do tempo andou desde a decisão")

// MovedTimelineAttempts é quantas vezes o comando decide antes de desistir. Cada derrota quer dizer que OUTRO gesto
// gravou, então quem disputa com N gestos perde no máximo N vezes: o limite é o de gestos no mesmo instante numa
// dona só, e cobre com folga a mesa cheia, onde todo jogador e o mestre mexem na mesma sessão. No caso comum a
// primeira tentativa grava, e o número não custa nada.
const MovedTimelineAttempts = 20

// RetryWhenTimelineMoved repete `attempt` — refazer, decidir e gravar — enquanto a gravação recusar por
// `ErrTimelineMoved`, até `MovedTimelineAttempts` vezes. Ela não reabre nada: a tentativa refaz a dona fora da
// transação, e é por isso que só serve ao comando que decide antes dela (ADR 0014). Dentro de um comando aberto a
// linha não anda — a trava de escrita é dele —, e a repetição nunca dispara.
//
//	err := journal.RetryWhenTimelineMoved(func() error {
//		state, err := recorder.Load(ctx, reads, id)
//		…
//		return gestureTx.Do(ctx, "renomear", func(ctx context.Context) error { return recorder.Record(ctx, q, state, fact) })
//	})
func RetryWhenTimelineMoved(attempt func() error) error {
	var err error
	for range MovedTimelineAttempts {
		if err = attempt(); !errors.Is(err, ErrTimelineMoved) {
			return err
		}
	}
	return fmt.Errorf("a decisão perdeu %d vezes para outra gravação na mesma linha do tempo: %w",
		MovedTimelineAttempts, err)
}

// keptStateKey é a chave do estado que o comando guarda: o nome da linha do tempo, que é único entre as donas.
type keptStateKey struct{ timeline string }

// ErrNoTimeline é a dona sem linha do tempo para refazer. Para a campanha, é a que não existe: apagá-la leva a
// linha do tempo junto, e toda campanha viva começa pela abertura ou pela gênese do boot.
var ErrNoTimeline = errors.New("sem linha do tempo")

// Load é o estado da dona refeito da linha do tempo. Dentro de um comando, uma vez: todo decisor do comando age sobre
// o que o primeiro refez, que o `Record` mantém em dia a cada fato gravado. Fora de um, cada chamada refaz pelo pool
// de leitura — é onde decide o comando que confere antes da transação (ADR 0014). A dona sem linha do tempo volta
// como `ErrNoTimeline`.
func (r Recorder[S]) Load(ctx context.Context, q *sqlcgen.Queries, id int64) (S, error) {
	var none S
	timeline := r.Timeline(id)
	if kept, found := KeptInGesture[S](ctx, keptStateKey{timeline.name}); found {
		return kept, nil
	}
	recorded, err := TimelineFromLastStart(ctx, q, timeline, r.StartKinds...)
	if err != nil {
		return none, err
	}
	if len(recorded) == 0 {
		return none, fmt.Errorf("%s %d não tem linha do tempo para refazer; ela começa por %s: %w", r.What, id,
			r.StartedBy, ErrNoTimeline)
	}
	state := r.New()
	seen := state.seen()
	for _, fact := range recorded {
		decoded, err := r.Decode(fact.Kind, fact.Payload)
		if err != nil {
			return none, fmt.Errorf("refazer %s %d: %w", r.What, id, err)
		}
		if err := r.Apply(state, decoded, fact.RecordedAt); err != nil {
			return none, fmt.Errorf("refazer %s %d no fato %d (%s): %w", r.What, id, fact.Position, fact.Kind, err)
		}
		seen.position = fact.Position
	}
	seen.id, seen.rebuilt = id, true
	KeepInGesture(ctx, keptStateKey{timeline.name}, state)
	return state, nil
}

// Record grava os fatos que um decisor tirou de `decidedOn`, a dona como o `Load` a refez. Se a linha do tempo
// andou desde a posição que ela viu, a decisão foi sobre uma dona que não existe mais, e a gravação recusa com
// `ErrTimelineMoved` sem gravar nada. O estado segue os fatos gravados, e uma segunda gravação sobre ele no mesmo
// comando é a mesma decisão continuando, e não a linha andando.
func (r Recorder[S]) Record(ctx context.Context, q *sqlcgen.Queries, decidedOn S, facts ...Fact) error {
	seen := decidedOn.seen()
	if !seen.rebuilt {
		return r.notRebuilt()
	}
	if len(facts) == 0 {
		return nil
	}
	return r.append(ctx, q, seen.id, &decidedOn, func() (Fact, error) {
		return nil, fmt.Errorf("%s %d não tem linha do tempo, e o fato %s só se grava depois de %s", r.What, seen.id,
			facts[0].FactKind(), r.StartedBy)
	}, facts)
}

// ConfirmUnmoved confere, dentro do comando, que a linha do tempo não andou desde a decisão, sem gravar nada. É o
// comando que decide sobre a dona mas não escreve fato nela — apagar a campanha, abrir a sessão —: sem a
// conferência, ele agiria sobre uma dona que mudou de dono entre a decisão e a transação. Se andou, recusa com
// `ErrTimelineMoved`, como o `Record`. Fora de comando recusa, porque a linha poderia andar logo depois.
//
//	err := gestureTx.Do(ctx, "apagar a campanha", func(ctx context.Context) error {
//		if err := campaignRecorder.ConfirmUnmoved(ctx, q, campaign); err != nil {
//			return err
//		}
//		return q.DeleteCampaign(ctx, campaignID)
//	})
func (r Recorder[S]) ConfirmUnmoved(ctx context.Context, q *sqlcgen.Queries, decidedOn S) error {
	seen := decidedOn.seen()
	if !seen.rebuilt {
		return r.notRebuilt()
	}
	if _, open := OpenTx(ctx); !open {
		return fmt.Errorf("conferir a linha do tempo (%s %d) pede um comando aberto (journal.GestureTx.Do)",
			r.What, seen.id)
	}
	_, _, now, err := r.positionNow(ctx, q, seen.id)
	if err != nil {
		return err
	}
	return r.refuseIfMoved(seen.id, seen.position, now)
}

func (r Recorder[S]) notRebuilt() error {
	return fmt.Errorf("o estado de %s não foi refeito pelo registro, e não diz que posição da linha do tempo viu",
		r.What)
}

// positionNow é em que fato a linha do tempo da dona está, dentro do comando: a do estado que o comando guarda,
// que segue cada fato gravado, ou a contada no diário.
func (r Recorder[S]) positionNow(
	ctx context.Context, q *sqlcgen.Queries, id int64,
) (kept S, isKept bool, position int64, err error) {
	timeline := r.Timeline(id)
	if kept, isKept = KeptInGesture[S](ctx, keptStateKey{timeline.name}); isKept {
		return kept, true, kept.seen().position, nil
	}
	position, err = FactsIn(ctx, q, timeline)
	return kept, false, position, err
}

// refuseIfMoved recusa a decisão tomada no fato `saw` quando a linha do tempo já está no `now`.
func (r Recorder[S]) refuseIfMoved(id, saw, now int64) error {
	if saw != now {
		return fmt.Errorf("%s %d estava no fato %d quando o comando decidiu, e está no %d: %w", r.What, id, saw, now,
			ErrTimelineMoved)
	}
	return nil
}

// RecordWithoutReading grava o fato que não depende do que a dona tem — a passagem de campanhas, a migração, "a
// Força passa a ser 14" —, sem conferir posição: não houve decisão sobre a dona para ficar velha. A dona sem linha
// do tempo recusa: toda dona começa pelo fato de começo (`Start`), e uma gênese gravada aqui esconderia a que
// escapou dele.
func (r Recorder[S]) RecordWithoutReading(ctx context.Context, q *sqlcgen.Queries, id int64, facts ...Fact) error {
	if len(facts) == 0 {
		return nil
	}
	return r.append(ctx, q, id, nil, func() (Fact, error) {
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
	return r.append(ctx, q, id, nil, func() (Fact, error) { return fact, nil }, nil)
}

// append grava os fatos, com o que a linha do tempo vazia ganha antes deles (como a gênese do `Append`), projeta
// cada um, faz o estado do comando segui-los e, ao cruzar um múltiplo do `PortraitEvery`, grava o retrato.
//
// `decidedOn` é o estado sobre o qual o comando decidiu, ou nulo na gravação sem leitura. A posição dele se confere
// contra a da linha do tempo DENTRO da transação, que já segura a trava de escrita: entre a conferência e o `Append`
// ninguém grava. A decisão tomada fora do comando passa a ser o estado dele, para o resto do comando decidir sobre o
// que ela já tem.
func (r Recorder[S]) append(
	ctx context.Context, q *sqlcgen.Queries, id int64, decidedOn *S, onEmpty func() (Fact, error), facts []Fact,
) error {
	conn, open := OpenTx(ctx)
	if !open {
		return fmt.Errorf("gravar na linha do tempo (%s %d) pede um comando aberto (journal.GestureTx.Do)",
			r.What, id)
	}
	timeline := r.Timeline(id)
	kept, isKept, before, err := r.positionNow(ctx, q, id)
	if err != nil {
		return err
	}
	if decidedOn != nil {
		decided := *decidedOn
		if err := r.refuseIfMoved(id, decided.seen().position, before); err != nil {
			return err
		}
		if !isKept {
			KeepInGesture(ctx, keptStateKey{timeline.name}, decided)
			kept, isKept = decided, true
		}
	}
	// Seguem os fatos o estado do comando e, quando a decisão é outro objeto com a mesma posição, ela também.
	var following []S
	if isKept {
		following = append(following, kept)
	}
	if decidedOn != nil && (*decidedOn).seen() != kept.seen() {
		following = append(following, *decidedOn)
	}
	recordedAt, err := Append(ctx, q, timeline, onEmpty, facts...)
	if err != nil {
		return err
	}
	// Cada fato se projeta e só então o estado o segue: a projeção que compara o antes com o depois precisa do antes.
	for _, fact := range facts {
		if err := r.Project(ctx, conn, id, kept, fact, recordedAt); err != nil {
			return fmt.Errorf("projetar o fato %s (%s %d): %w", fact.FactKind(), r.What, id, err)
		}
		for _, state := range following {
			if err := r.follow(state, id, recordedAt, fact); err != nil {
				return err
			}
		}
	}
	if (before+int64(len(facts)))/PortraitEvery == before/PortraitEvery {
		return nil
	}
	state, err := r.Load(ctx, q, id)
	if err != nil {
		return err
	}
	portrait, err := r.Portrait(state)
	if err != nil {
		return fmt.Errorf("tirar o retrato (%s %d): %w", r.What, id, err)
	}
	if recordedAt, err = Append(ctx, q, timeline, onEmpty, portrait); err != nil {
		return err
	}
	return r.follow(state, id, recordedAt, portrait)
}

// follow aplica ao estado o fato que o comando acabou de gravar, para o resto do comando decidir sobre ele.
func (r Recorder[S]) follow(state S, id int64, recordedAt string, fact Fact) error {
	if err := r.Apply(state, fact, recordedAt); err != nil {
		return fmt.Errorf("seguir o fato %s (%s %d): %w", fact.FactKind(), r.What, id, err)
	}
	state.seen().position++
	return nil
}
