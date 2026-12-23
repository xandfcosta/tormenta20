package session

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"t20engine/app"
	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// Store é a mesa viva de cada sessão: ela mora em `Session.runtimeState`, e se lê e se grava SEMPRE
// no banco (ver `cache.go`). O mutex guarda a ORDEM das mutações e a `seq` que as numera, e cada
// mutação devolve a mesa gravada para quem chama serializar e transmitir fora da trava.
type Store struct {
	Mu sync.Mutex
	// sheet é a PORTA para o contexto da ficha: o regime escreve PV e PM de
	// personagem, mas as REGRAS dessa escrita são de lá. Nulo é caminho normal em
	// teste de regime puro — quem tem personagem na fila injeta o implementador.
	sheet live.SheetVitals
	// turnEffects é a porta do que o GIRO DA VEZ faz com os efeitos da ficha
	// (p227). Separada da `sheet` porque muda por outra razão; o mesmo
	// adaptador cumpre as duas.
	turnEffects live.SheetTurnEffects
	// seqs numera as mutações de cada sessão, para o hub reconhecer quadro
	// atrasado. Mora aqui e não no estado: hidratar do banco troca o estado, e um
	// contador que vivesse nele voltaria a zero.
	seqs  map[int64]uint64
	newID func() string
	// snapshots é o RETRATO no banco, e é ele a fonte da verdade: toda mutação
	// passa por ele antes de existir para alguém (ALE-371).
	//
	// Ele lê pela transação do gesto aberto, que o contexto carrega, e pelo pool de leitura fora de comando.
	snapshots SessionSnapshots
	// gestureTx abre o gesto da Mesa: uma transação para a fila, a ficha e o tabuleiro juntos. Passar a vez
	// é UMA mudança que atravessa dois donos de dado — a fila e a ficha (o efeito que durava a vez, o mana da
	// manutenção) —, e cada um gravado por conta deixaria a vez passada com o efeito ligado na ficha de alguém.
	gestureTx journal.GestureTx
	// bus é por onde as mutações desta sessão viram notícia.
	//
	// Quem publica é o `record`, DEPOIS de soltar a trava, e o evento diz o que
	// aconteceu em vez de só tocar o sino.
	//
	// Ponteiro e não valor porque ele é COMPARTILHADO com o tabuleiro e com o
	// servidor: um barramento por store devolveria a quem escuta o trabalho de
	// juntar as peças de novo. Nulo EXPLODE, e é para explodir: quem monta um store
	// à mão sem barramento descobre no primeiro `record`, e não numa tela que não
	// atualiza.
	bus *events.Bus
}

// NewStore recebe a PORTA da ficha por parâmetro — injetada e não
// importada, que é o que impede o regime de conhecer as regras da ficha.
func NewStore(
	snapshots SessionSnapshots, gestureTx journal.GestureTx, newID func() string,
	sheet live.SheetVitals, turnEffects live.SheetTurnEffects, bus *events.Bus,
) *Store {
	return &Store{
		seqs:        map[int64]uint64{},
		newID:       newID,
		sheet:       sheet,
		turnEffects: turnEffects,
		snapshots:   snapshots,
		gestureTx:   gestureTx,
		bus:         bus,
	}
}

// nextSeqLocked devolve a ordem da próxima mutação desta sessão. Chamada SEMPRE
// com `st.Mu` seguro, que é o que faz a numeração coincidir com a ordem real
// das mutações.
//
// O contador mora na LOJA e não no estado: hidratar do banco substitui o estado
// e zeraria um contador que vivesse nele, e aí o hub descartaria todo quadro
// seguinte por achá-los atrasados. O contador só reinicia com o processo, que é
// quando o hub também esquece o que já mandou.
func (st *Store) nextSeqLocked(sessionID int64) uint64 {
	st.seqs[sessionID]++
	return st.seqs[sessionID]
}

// LiveSessionsWithCharacter devolve as sessões NÃO ENCERRADAS que têm este personagem na fila.
//
// Só as vivas, e isso é o ponto: o aviso serve para atualizar tela aberta. Antes "viva" queria dizer
// "carregada em memória desde que o servidor subiu", o que incluía a planejada em que o mestre já
// montou a fila; lida do banco, ela é a que não foi encerrada — a mesma conta, sem depender de quem
// abriu a mesa primeiro.
// A falha de leitura não derruba o gesto que avisa: a ficha já foi gravada, e a tela se corrige no
// próximo desenho.
func (st *Store) LiveSessionsWithCharacter(ctx context.Context, characterID int64) []int64 {
	tables, err := st.TablesOf(ctx, characterID)
	if err != nil {
		slog.Warn("sessões vivas do personagem não lidas", "character_id", characterID, "err", err)
		return nil
	}
	var sessions []int64
	for _, table := range tables {
		if table.InQueue {
			sessions = append(sessions, table.SessionID)
		}
	}
	return sessions
}

func (st *Store) AddInitiativeEntry(ctx context.Context, sessionID int64, e live.InitiativeEntry) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID, EntryID: e.ID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.JoinQueue(s, e, st.newID)
		})
}

// BringToQueue põe na fila as linhas de personagem que ainda não estão nela, num gesto só: ou entram todas, ou
// nenhuma, e a recusa diz de quem foi. Quem já está é pulado, e por isso o mestre que aceitou um jogador atrasado
// clica de novo e leva só o que faltava.
func (st *Store) BringToQueue(ctx context.Context, sessionID int64, party []live.InitiativeEntry) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			d := draftOf(s)
			for _, entry := range party {
				if slices.ContainsFunc(d.draft.Initiative, func(row live.InitiativeEntry) bool {
					return row.CharacterID != nil && *row.CharacterID == *entry.CharacterID
				}) {
					continue
				}
				if err := d.take(live.JoinQueue(d.draft, entry, st.newID)); err != nil {
					return nil, fmt.Errorf("%s não coube na fila, e ninguém entrou: %w", entry.Label, err)
				}
			}
			return d.facts, nil
		})
}

func (st *Store) UpsertInitiativeEntry(ctx context.Context, sessionID int64, e live.InitiativeEntry) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID, EntryID: e.ID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.JoinQueueAsCharacter(s, e, st.newID)
		})
}

func (st *Store) UpdateInitiativeEntry(ctx context.Context, sessionID int64, entryID string, patch live.EntryPatch) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantChanged{SessionID: sessionID, EntryID: entryID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.PatchEntry(s, entryID, patch)
		})
}

// TogglePoolEye esconde da mesa, ou volta a mostrar, um poço da linha (`live.TogglePoolEye`).
func (st *Store) TogglePoolEye(ctx context.Context, sessionID int64, entryID, pool string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantChanged{SessionID: sessionID, EntryID: entryID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.TogglePoolEye(s, entryID, pool)
		})
}

func (st *Store) RemoveInitiativeEntry(ctx context.Context, sessionID int64, entryID string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantLeft{SessionID: sessionID, EntryID: entryID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.LeaveQueue(s, entryID)
		})
}

// NextTurn passa a vez, e é UM gesto: a fila, os efeitos que acabam com a vez,
// a manutenção das sustentadas e o teste de sangramento gravam na MESMA
// transação (ALE-373).
//
// TUDO-OU-NADA, e isto é decisão do dono que inverteu a de antes. Aqui as
// escritas da ficha eram engolidas com `_ =`, e a razão escrita era boa: "uma
// mesa travada no turno de alguém é pior que uma manutenção não cobrada". O
// preço dela era pior — a vez passava com o efeito ainda ligado na ficha, sem
// ninguém saber (ALE-372). Agora a escrita que falha RECUSA o clique.
//
// LER TAMBÉM: qualquer erro do banco recusa, e não só os de escrita. Quem não
// consegue ler a ficha não sabe o que expirar nem o que cobrar, e seguir é
// afirmar que não havia nada — decisão do dono, e é o princípio que sustenta a
// fatia inteira: sem o banco não temos certeza de nada.
func (st *Store) NextTurn(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	return st.turnGesture(ctx, sessionID, func(d *draftDecisions, sheets live.GestureSheets) error {
		// O FIM DA VEZ vem ANTES do começo da próxima: o que durava a vez que
		// acaba tem de sair antes de alguém entrar na sua.
		if err := expireTurnEffects(ctx, d.draft, sheets); err != nil {
			return err
		}
		if err := d.take(live.PassTurn(d.draft)); err != nil {
			return err
		}
		if err := expireOwnTurnEffects(ctx, d.draft, sheets); err != nil {
			return err
		}
		if err := d.take(grantFirstTurnMovement(ctx, d.draft, sheets)); err != nil {
			return err
		}
		if err := d.take(limitsTheSickenedTurn(ctx, d.draft, sheets)); err != nil {
			return err
		}
		return d.take(payUpkeep(ctx, d.draft, sheets))
	})
}

// turnGesture é o corpo comum de quem gira a vez: os passos decidem numa cópia da sessão (`draftDecisions`) e sobre
// as fichas do gesto, o teste de sangramento de quem entrou fecha a lista, e a sessão e as fichas se gravam juntas.
func (st *Store) turnGesture(ctx context.Context, sessionID int64,
	steps func(*draftDecisions, live.GestureSheets) error) (*live.SessionRuntimeState, error) {
	return st.decideWithSheets(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(s *live.SessionRuntimeState, sheets live.GestureSheets) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := steps(d, sheets); err != nil {
				return nil, err
			}
			if err := d.take(openBleedingCheck(ctx, d.draft, sheets)); err != nil {
				return nil, err
			}
			return d.facts, nil
		})
}

// draftDecisions é a sessão que um gesto de VÁRIOS passos decide numa cópia (decisão do dono): cada passo lê o que
// os anteriores decidiram, e a lista vai inteira ao `Record`, que a aplica de novo no estado de verdade. A regra
// não muda o estado que recebe; sem a cópia, o passo seguinte leria a sessão de antes do gesto.
type draftDecisions struct {
	draft *live.SessionRuntimeState
	facts []live.SessionFact
}

func draftOf(s *live.SessionRuntimeState) *draftDecisions {
	return &draftDecisions{draft: live.DetachedState(s)}
}

// take aplica na cópia os fatos que um passo decidiu, e os guarda para o `Record`.
func (d *draftDecisions) take(facts []live.SessionFact, err error) error {
	if err := live.AppliedTo(d.draft)(facts, err); err != nil {
		return err
	}
	d.facts = append(d.facts, facts...)
	return nil
}

// record é o gesto da sessão: a decisão sai como fatos, e a projeção e os fatos entram no mesmo commit (ver
// `SessionSnapshots.Record`). É o `DecideWith` do gesto que só mexe na sessão.
func (st *Store) record(ctx context.Context, sessionID int64, ev events.Event,
	decide func(*live.SessionRuntimeState) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	return st.DecideWith(ctx, sessionID, ev,
		func(s *live.SessionRuntimeState) ([]live.SessionFact, Beside, error) {
			facts, err := decide(s)
			return facts, nil, err
		})
}

// Beside é o que o gesto grava FORA da sessão, na mesma transação: as fichas do gesto.
type Beside func(ctx context.Context) error

// DecideWith é o gesto que muda a sessão e mais alguma coisa: `decide` decide as duas sobre a sessão refeita, sem
// gravar, e devolve os fatos da sessão e o que se grava ao lado (`Beside`). Os dois entram no mesmo commit, e a
// recusa de um desfaz o outro.
//
// A DECISÃO É FORA DA TRANSAÇÃO (ADR 0014), e por isso `decide` pode rodar mais de uma vez: se a sessão, ou o que se
// grava ao lado, andou entre a decisão e a gravação, ele decide de novo sobre o que o outro gesto deixou (ADR 0015).
// Ele só decide — o dado que se rola é rolado antes, e o que ele devolver por variável é o da última decisão.
//
// O EVENTO É PARÂMETRO OBRIGATÓRIO: não dá para mudar a sessão sem dizer O QUE aconteceu, e o compilador cobra. Ele
// sai DEPOIS do commit e fora da trava: quem acorda lê o estado na hora, e sob a trava esperaria o escritor no exato
// instante em que foi acordado para ler.
//
//	sessions.DecideWith(ctx, 9, events.SceneEnded{SessionID: 9}, func(s *live.SessionRuntimeState) ([]live.SessionFact, session.Beside, error) {
//		facts, err := live.EndScene(s)
//		return facts, sheets.Record, err
//	})
func (st *Store) DecideWith(ctx context.Context, sessionID int64, ev events.Event,
	decide func(*live.SessionRuntimeState) ([]live.SessionFact, Beside, error)) (*live.SessionRuntimeState, error) {
	var after *live.SessionRuntimeState
	err := app.DecideUntilRecorded(fmt.Sprintf("a sessão %d", sessionID), func() error {
		session, err := st.snapshots.Load(ctx, sessionID)
		if err != nil {
			return err
		}
		facts, beside, err := decide(session.Live)
		if err != nil {
			return err
		}
		after, err = st.lockedGesture(ctx, sessionID, func(inGesture context.Context) (*live.SessionRuntimeState, error) {
			if beside != nil {
				if err := beside(inGesture); err != nil {
					return nil, err
				}
			}
			return st.snapshots.Record(inGesture, sessionID, session, facts)
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	journal.Publish(ctx, st.bus, ev)
	return after, nil
}

// recordWithTheSheet é o gesto cuja decisão lê ou escreve a ficha, e ele ainda decide DENTRO da transação: a ficha
// escrita no meio da decisão tem de entrar no mesmo commit. `decide` recebe o contexto QUE CARREGA O GESTO, e quem
// abrir um `Do` lá de dentro reusa a transação em vez de pedir a segunda conexão do pool — que é o impasse de
// `SQLITE_BUSY` depois do `busy_timeout` inteiro.
func (st *Store) recordWithTheSheet(ctx context.Context, sessionID int64, ev events.Event,
	decide func(context.Context, *live.SessionRuntimeState) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	clone, err := st.lockedGesture(ctx, sessionID, func(inGesture context.Context) (*live.SessionRuntimeState, error) {
		session, err := st.snapshots.Load(inGesture, sessionID)
		if err != nil {
			return nil, err
		}
		facts, err := decide(inGesture, session.Live)
		if err != nil {
			return nil, err
		}
		return st.snapshots.Record(inGesture, sessionID, session, facts)
	})
	if err != nil {
		return nil, err
	}
	journal.Publish(ctx, st.bus, ev)
	return clone, nil
}

// lockedGesture abre o gesto da Mesa (ou reusa o aberto), toma a trava da sessão e numera o retrato que o
// trabalho gravou. O erro do trabalho desfaz o que ele gravou, e é isso que faz o gesto ser tudo-ou-nada;
// aninhado, ele volta ao ponto de retorno dele, e o resto é de quem abriu o gesto.
func (st *Store) lockedGesture(ctx context.Context, sessionID int64,
	write func(context.Context) (*live.SessionRuntimeState, error)) (*live.SessionRuntimeState, error) {
	var clone *live.SessionRuntimeState
	err := st.gestureTx.Do(ctx, "gravar o gesto da mesa", func(ctx context.Context) error {
		// A TRAVA DENTRO DA TRANSAÇÃO, e nunca antes: o gesto que começou na ficha já segura o escritor do
		// SQLite, e tomar a trava antes de pedi-lo faria quem a segura esperar quem segura o escritor.
		st.Mu.Lock()
		defer st.Mu.Unlock()
		saved, err := write(ctx)
		if err != nil {
			return err
		}
		clone = saved
		clone.Seq = st.nextSeqLocked(sessionID)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return clone, nil
}

// PreviousTurn volta a vez. Ele também é gesto de turno — o mesmo gesto. Quem volta
// recebe o turno como o deixou, mas o efeito que a vez passada derrubou não
// ressuscita: isso exigiria guardar tudo o que foi derrubado, e voltar é conserto de mesa.
func (st *Store) PreviousTurn(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	return st.turnGesture(ctx, sessionID, func(d *draftDecisions, sheets live.GestureSheets) error {
		if err := d.take(live.TakeTurnBack(d.draft)); err != nil {
			return err
		}
		if err := d.take(grantFirstTurnMovement(ctx, d.draft, sheets)); err != nil {
			return err
		}
		return d.take(limitsTheSickenedTurn(ctx, d.draft, sheets))
	})
}

// RestartCombat esvazia a fila e os turnos, pelo caminho dos GESTOS: escrito direto na coluna, ele não
// deixaria fato no diário, e um gesto que já abriu a transação (o do mapa, que desamarra as peças) bateria na
// própria trava e esperaria o `busy_timeout`.
//
// A proposta de ataque sem resposta some junto, e ela não aconteceu: o que ela pagou volta.
func (st *Store) RestartCombat(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	var moved *int64
	clone, err := st.recordWithTheSheet(ctx, sessionID, events.InitiativeReset{SessionID: sessionID},
		func(inGesture context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			// SÓ A FICHA RECEBE DE VOLTA: a sessão recomeça inteira, e o que a devolução diria à fila sairia junto.
			var err error
			if moved, _, err = st.givesTheSheetBack(inGesture, s.PendingAttack); err != nil {
				return nil, err
			}
			return live.RestartCombat(s)
		})
	if err != nil {
		return nil, err
	}
	st.wakeTheSheet(ctx, moved)
	return clone, nil
}

// MarkUnarmedMiss soma um erro desarmado do Até Acertar (p76) contra o oponente.
func (st *Store) MarkUnarmedMiss(ctx context.Context, sessionID int64, attacker, target string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.UntilHitChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.MarkUnarmedMiss(s, attacker, target)
		})
}

// ClearUntilHit apaga os erros do lutador: ele acertou um ataque (p76).
func (st *Store) ClearUntilHit(ctx context.Context, sessionID int64, attacker string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.UntilHitChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.ClearUntilHit(s, attacker)
		})
}

// MarkManaStolen marca o Roubo de Mana de `thief` contra `target` na cena, e diz se ele era
// novo: a segunda vez contra a mesma criatura não rouba nada (p74).
func (st *Store) MarkManaStolen(ctx context.Context, sessionID int64, thief, target string) (bool, error) {
	fresh := false
	_, err := st.record(ctx, sessionID, events.ManaStolen{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			facts, err := live.MarkManaStolen(s, thief, target)
			fresh = len(facts) > 0
			return facts, err
		})
	return fresh, err
}

// DismissBanner recolhe a faixa do Estandarte do cavaleiro até o fim da cena.
func (st *Store) DismissBanner(ctx context.Context, sessionID, knightID int64) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.BannerDismissed{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.DismissBanner(s, knightID)
		})
}
