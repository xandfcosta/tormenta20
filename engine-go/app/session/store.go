package session

import (
	"context"
	"log/slog"
	"sync"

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
	// Ele lê pela transação do gesto aberto, que o contexto carrega, e pelo caderno solto fora de gesto.
	snapshots SessionSnapshots
	// gestureTx abre o gesto da Mesa: uma transação para a fila, a ficha e o tabuleiro juntos. Passar a vez
	// é UMA mudança que atravessa dois donos de dado — a fila e a ficha (o efeito que durava a vez, o mana da
	// manutenção) —, e cada um gravado por conta deixaria a vez passada com o efeito ligado na ficha de alguém.
	gestureTx journal.GestureTx
	// bus é por onde as mutações desta sessão viram notícia.
	//
	// Quem publica é o `apply`, DEPOIS de soltar a trava, e o evento diz o que
	// aconteceu em vez de só tocar o sino.
	//
	// Ponteiro e não valor porque ele é COMPARTILHADO com o tabuleiro e com o
	// servidor: um barramento por store devolveria a quem escuta o trabalho de
	// juntar as peças de novo. Nulo EXPLODE, e é para explodir: quem monta um store
	// à mão sem barramento descobre no primeiro `apply`, e não numa tela que não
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
	sessions, err := st.snapshots.LiveWithCharacter(ctx, characterID)
	if err != nil {
		slog.Warn("sessões vivas do personagem não lidas", "character_id", characterID, "err", err)
		return nil
	}
	return sessions
}

// apply roda uma mutação pura da sessão, grava o resultado no diário e publica o evento.
//
// O EVENTO É PARÂMETRO OBRIGATÓRIO, e é isso que substitui uma promessa por uma
// garantia: não dá para mutar sem dizer O QUE aconteceu, e o compilador cobra.
// O `gesture` é o nome com que o fato fica no diário (ver `resultOf`).
//
// A publicação sai FORA da trava. O barramento é folha e poderia ser chamado de
// dentro (ver `events.Bus.Publish`), mas quem acorda agora sabe o que houve e
// pode ler o estado na hora — publicar sob a trava faria esse leitor esperar
// pelo escritor no exato instante em que foi acordado para ler.
func (st *Store) apply(ctx context.Context, sessionID int64, gesture string, ev events.Event,
	fn func(*live.SessionRuntimeState) error) (*live.SessionRuntimeState, error) {
	clone, err := st.resultGesture(ctx, sessionID, gesture,
		func(_ context.Context, s *live.SessionRuntimeState) error { return fn(s) })
	if err != nil {
		return nil, err
	}
	journal.Publish(ctx, st.bus, ev)
	return clone, nil
}

// resultOf é o gesto que muda a sessão por REGRA, dito em fato: a regra roda numa cópia, e o fato é a
// diferença entre o antes e o depois (`live.DiffSession`). Gesto que não mudou nada não deixa fato.
func resultOf(gesture string, change func(*live.SessionRuntimeState) error) func(*live.SessionRuntimeState) ([]live.SessionFact, error) {
	return func(before *live.SessionRuntimeState) ([]live.SessionFact, error) {
		after := live.DetachedState(before)
		if err := change(after); err != nil {
			return nil, err
		}
		fact, changed, err := live.DiffSession(gesture, before, after)
		if err != nil || !changed {
			return nil, err
		}
		return []live.SessionFact{fact}, nil
	}
}

func (st *Store) AddInitiativeEntry(ctx context.Context, sessionID int64, e live.InitiativeEntry) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID, EntryID: e.ID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return live.JoinQueue(s, e, st.newID)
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
	return st.turnGesture(ctx, sessionID, func(ctx context.Context, d *draftDecisions) error {
		// O FIM DA VEZ vem ANTES do começo da próxima: o que durava a vez que
		// acaba tem de sair antes de alguém entrar na sua.
		if err := st.expireTurnEffects(ctx, d.draft); err != nil {
			return err
		}
		if err := d.take(live.PassTurn(d.draft)); err != nil {
			return err
		}
		if err := st.expireOwnTurnEffects(ctx, d.draft); err != nil {
			return err
		}
		if err := d.take(st.grantFirstTurnMovement(ctx, d.draft)); err != nil {
			return err
		}
		if err := d.take(st.limitsTheSickenedTurn(ctx, d.draft)); err != nil {
			return err
		}
		return d.take(st.payUpkeep(ctx, d.draft))
	})
}

// turnGesture é o corpo comum de quem gira a vez: os passos decidem numa cópia (`draftDecisions`), o teste de
// sangramento de quem entrou fecha a lista, e o aviso sai DEPOIS de a transação fechar — anunciar antes seria
// contar à mesa um turno que o disco ainda pode recusar.
//
// O CONTEXTO QUE DESCE DAQUI CARREGA O GESTO (ALE-374), pelo `recordReadingTheSheet`.
func (st *Store) turnGesture(ctx context.Context, sessionID int64,
	steps func(context.Context, *draftDecisions) error) (*live.SessionRuntimeState, error) {
	return st.recordReadingTheSheet(ctx, sessionID, events.TurnAdvanced{SessionID: sessionID},
		func(inGesture context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			d := draftOf(s)
			if err := steps(inGesture, d); err != nil {
				return nil, err
			}
			if err := d.take(st.openBleedingCheck(inGesture, d.draft)); err != nil {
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
	if err != nil {
		return err
	}
	for _, fact := range facts {
		if err := live.ApplySessionFact(d.draft, fact); err != nil {
			return err
		}
	}
	d.facts = append(d.facts, facts...)
	return nil
}

// resultGesture muda a mesa e o que mais o gesto gravar na MESMA transação, e o resultado na mesa vira fato no
// diário, no mesmo commit (ver `resultOf`).
func (st *Store) resultGesture(
	ctx context.Context, sessionID int64, gesture string,
	change func(context.Context, *live.SessionRuntimeState) error,
) (*live.SessionRuntimeState, error) {
	return st.lockedGesture(ctx, sessionID, func(inGesture context.Context) (*live.SessionRuntimeState, error) {
		return st.snapshots.Record(inGesture, sessionID, resultOf(gesture,
			func(s *live.SessionRuntimeState) error { return change(inGesture, s) }))
	})
}

// record é o gesto que já fala em FATOS: a decisão sai como fatos, e a
// projeção e os fatos entram no mesmo commit (ver `SessionSnapshots.Record`).
// Publica fora da trava, como o `apply`.
func (st *Store) record(ctx context.Context, sessionID int64, ev events.Event,
	decide func(*live.SessionRuntimeState) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	return st.recordReadingTheSheet(ctx, sessionID, ev,
		func(_ context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) { return decide(s) })
}

// recordReadingTheSheet é o `record` cuja decisão lê ou escreve a ficha: ela recebe o contexto QUE CARREGA O
// GESTO, e quem abrir um `Do` lá de dentro reusa a transação em vez de pedir a segunda conexão do pool — que é o
// impasse de `SQLITE_BUSY` depois do `busy_timeout` inteiro.
func (st *Store) recordReadingTheSheet(ctx context.Context, sessionID int64, ev events.Event,
	decide func(context.Context, *live.SessionRuntimeState) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	clone, err := st.lockedGesture(ctx, sessionID, func(inGesture context.Context) (*live.SessionRuntimeState, error) {
		return st.snapshots.Record(inGesture, sessionID, func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			return decide(inGesture, s)
		})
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
	return st.turnGesture(ctx, sessionID, func(ctx context.Context, d *draftDecisions) error {
		if err := d.take(live.TakeTurnBack(d.draft)); err != nil {
			return err
		}
		if err := d.take(st.grantFirstTurnMovement(ctx, d.draft)); err != nil {
			return err
		}
		return d.take(st.limitsTheSickenedTurn(ctx, d.draft))
	})
}

// RestartCombat esvazia a fila e os turnos, pelo caminho dos GESTOS: escrito direto na coluna, ele não
// deixaria fato no diário, e um gesto que já abriu a transação (o do mapa, que desamarra as peças) bateria na
// própria trava e esperaria o `busy_timeout`.
//
// A proposta de ataque sem resposta some junto, e ela não aconteceu: o que ela pagou volta.
func (st *Store) RestartCombat(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	var moved *int64
	clone, err := st.recordReadingTheSheet(ctx, sessionID, events.InitiativeReset{SessionID: sessionID},
		func(inGesture context.Context, s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			// A DEVOLUÇÃO MEXE NUMA CÓPIA DESCARTADA: o que ela devolve à fila sai junto com a fila; o que fica é o
			// que ela devolve à ficha.
			var err error
			if moved, err = st.givesTheProposalBack(inGesture, live.DetachedState(s), s.PendingAttack); err != nil {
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

func (st *Store) StartScene(ctx context.Context, sessionID int64, kind live.SceneKind) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.SceneStarted{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.StartScene(s, kind) })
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

func (st *Store) EndScene(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.SceneEnded{SessionID: sessionID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) { return live.EndScene(s) })
}
