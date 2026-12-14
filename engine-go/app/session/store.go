package session

import (
	"context"
	"log/slog"
	"sync"

	"t20engine/domain/live"
	"t20engine/infra/events"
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
	// É o retrato SOLTO, para o gesto que só mexe na fila. O gesto que também
	// escreve na FICHA usa o da unidade (ver `unit.go`).
	snapshots SessionSnapshots
	// units abre a unidade de trabalho de um gesto: uma transação para a fila e
	// a ficha juntas (ALE-373).
	units Units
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
	snapshots SessionSnapshots, units Units, newID func() string,
	sheet live.SheetVitals, turnEffects live.SheetTurnEffects, bus *events.Bus,
) *Store {
	return &Store{
		seqs:        map[int64]uint64{},
		newID:       newID,
		sheet:       sheet,
		turnEffects: turnEffects,
		snapshots:   snapshots,
		units:       units,
		bus:         bus,
	}
}

// snapshotsFor devolve o retrato que ESTE gesto tem de usar: o da unidade
// aberta, quando o contexto carrega uma, e o do store no resto das vezes.
//
// Sem isto o `WithUnit` era meia rede (ALE-376). Ele já fazia um `Do` aninhado
// REUSAR a transação, mas o store seguia gravando pelo retrato do construtor —
// que é outra conexão do pool. O gesto que abria a unidade e chamava um método
// de store lá de dentro batia na própria trava e esperava o `busy_timeout`
// inteiro, que foi como este caso apareceu: 14s num teste de 0,1s.
//
// É a MESMA forma que o `boards.Store.snapshotsFor` usa, e pela mesma razão.
func (st *Store) snapshotsFor(ctx context.Context) SessionSnapshots {
	if open, ok := ctx.Value(unitKey{}).(Unit); ok && open.Snapshots != nil {
		return open.Snapshots
	}
	return st.snapshots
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

// apply roda uma mutação pura sob a trava, publica o evento e devolve o
// instantâneo para o broadcast.
//
// O EVENTO É PARÂMETRO OBRIGATÓRIO, e é isso que substitui uma promessa por uma
// garantia: não dá para mutar sem dizer O QUE aconteceu, e o compilador cobra.
//
// A publicação sai FORA da trava. O barramento é folha e poderia ser chamado de
// dentro (ver `events.Bus.Publish`), mas quem acorda agora sabe o que houve e
// pode ler o estado na hora — publicar sob a trava faria esse leitor esperar
// pelo escritor no exato instante em que foi acordado para ler.
func (st *Store) apply(ctx context.Context, sessionID int64, ev events.Event, fn func(*live.SessionRuntimeState) error) (*live.SessionRuntimeState, error) {
	clone, err := st.applyLocked(ctx, sessionID, fn)
	if err != nil {
		return nil, err
	}
	st.bus.Publish(ev)
	return clone, nil
}

// applyLocked é a parte que precisa da trava: mutar e tirar o retrato.
//
// A `seq` nasce AQUI DENTRO e não na publicação: ela numera as mutações para o
// hub reconhecer quadro atrasado, e decidir a sequência e entregar têm de ser
// atômicos.
func (st *Store) applyLocked(ctx context.Context, sessionID int64, fn func(*live.SessionRuntimeState) error) (*live.SessionRuntimeState, error) {
	st.Mu.Lock()
	defer st.Mu.Unlock()
	// A GRAVAÇÃO É A MUTAÇÃO (ALE-371): o `Mutate` lê o retrato, deixa a regra
	// mudá-lo e grava, tudo numa transação. O que não gravou não aconteceu, e o
	// erro sobe para quem clicou.
	//
	// A trava continua aqui, e agora ela guarda uma coisa só: a ORDEM. A `seq`
	// numera as mutações para o hub reconhecer quadro atrasado, e numerar fora
	// da ordem em que o banco as aceitou entregaria à tela o quadro velho por
	// último.
	saved, err := st.snapshotsFor(ctx).Mutate(ctx, sessionID, fn)
	if err != nil {
		return nil, err
	}
	saved.Seq = st.nextSeqLocked(sessionID)
	return saved, nil
}

func (st *Store) AddInitiativeEntry(ctx context.Context, sessionID int64, e live.InitiativeEntry) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID, EntryID: e.ID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			joined, err := live.NewEntryJoined(s, e, st.newID)
			return []live.SessionFact{joined}, err
		})
}

func (st *Store) UpsertInitiativeEntry(ctx context.Context, sessionID int64, e live.InitiativeEntry) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantJoined{SessionID: sessionID, EntryID: e.ID},
		func(s *live.SessionRuntimeState) ([]live.SessionFact, error) {
			fact, err := live.CharacterEntryFact(s, e, st.newID)
			return []live.SessionFact{fact}, err
		})
}

func (st *Store) UpdateInitiativeEntry(ctx context.Context, sessionID int64, entryID string, patch live.EntryPatch) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantChanged{SessionID: sessionID, EntryID: entryID},
		func(*live.SessionRuntimeState) ([]live.SessionFact, error) {
			return []live.SessionFact{live.EntryPatched{EntryID: entryID, Patch: patch}}, nil
		})
}

func (st *Store) RemoveInitiativeEntry(ctx context.Context, sessionID int64, entryID string) (*live.SessionRuntimeState, error) {
	return st.record(ctx, sessionID, events.CombatantLeft{SessionID: sessionID, EntryID: entryID},
		func(*live.SessionRuntimeState) ([]live.SessionFact, error) {
			return []live.SessionFact{live.EntryLeft{EntryID: entryID}}, nil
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
	return st.turnGesture(ctx, sessionID, func(ctx context.Context, u Unit, s *live.SessionRuntimeState) error {
		// O FIM DA VEZ vem ANTES do começo da próxima: o que durava a vez que
		// acaba tem de sair antes de alguém entrar na sua.
		if err := st.expireTurnEffects(ctx, u, s); err != nil {
			return err
		}
		live.AdvanceTurn(s)
		if err := st.expireOwnTurnEffects(ctx, u, s); err != nil {
			return err
		}
		if err := grantFirstTurnMovement(ctx, u, s); err != nil {
			return err
		}
		if err := limitsTheSickenedTurn(ctx, u, s); err != nil {
			return err
		}
		return st.payUpkeep(ctx, u, s)
	})
}

// turnGesture é o corpo comum de quem gira a vez: abre a unidade, muta o
// retrato dentro dela e só publica DEPOIS de a transação fechar — anunciar
// antes seria contar à mesa um turno que o disco ainda pode recusar.
//
// O CONTEXTO QUE DESCE DAQUI CARREGA A UNIDADE (ALE-374), e é isso que arma a
// rede do `Units.Do`: quem for chamado lá de dentro e abrir um `Do` REUSA a
// transação aberta em vez de pedir a segunda conexão do pool — que é o impasse
// da ALE-371, `SQLITE_BUSY` depois do `busy_timeout` inteiro. Sem esta linha a
// reentrância existe escrita e nunca dispara, porque nenhum contexto carrega
// unidade nenhuma.
func (st *Store) turnGesture(
	ctx context.Context, sessionID int64,
	change func(context.Context, Unit, *live.SessionRuntimeState) error,
) (*live.SessionRuntimeState, error) {
	clone, err := st.unitGesture(ctx, sessionID,
		func(inUnit context.Context, u Unit, s *live.SessionRuntimeState) error {
			if err := change(inUnit, u, s); err != nil {
				return err
			}
			return st.openBleedingCheck(inUnit, u, s)
		})
	if err != nil {
		return nil, err
	}
	st.bus.Publish(events.TurnAdvanced{SessionID: sessionID})
	return clone, nil
}

// unitGesture muda a mesa e o que mais o gesto gravar na MESMA transação.
func (st *Store) unitGesture(
	ctx context.Context, sessionID int64,
	change func(context.Context, Unit, *live.SessionRuntimeState) error,
) (*live.SessionRuntimeState, error) {
	return st.inUnit(ctx, sessionID, func(inUnit context.Context, u Unit) (*live.SessionRuntimeState, error) {
		return u.Snapshots.Mutate(inUnit, sessionID,
			func(s *live.SessionRuntimeState) error { return change(inUnit, u, s) })
	})
}

// record é o gesto que já fala em FATOS: a decisão sai como fatos, e a
// projeção e os fatos entram no mesmo commit (ver `SessionSnapshots.Record`).
// Publica fora da trava, como o `apply`.
func (st *Store) record(ctx context.Context, sessionID int64, ev events.Event,
	decide func(*live.SessionRuntimeState) ([]live.SessionFact, error)) (*live.SessionRuntimeState, error) {
	clone, err := st.inUnit(ctx, sessionID, func(inUnit context.Context, u Unit) (*live.SessionRuntimeState, error) {
		return u.Snapshots.Record(inUnit, sessionID, decide)
	})
	if err != nil {
		return nil, err
	}
	st.bus.Publish(ev)
	return clone, nil
}

// inUnit abre a unidade do gesto sob a trava e numera o retrato que ela gravou.
func (st *Store) inUnit(ctx context.Context, sessionID int64,
	write func(context.Context, Unit) (*live.SessionRuntimeState, error)) (*live.SessionRuntimeState, error) {
	st.Mu.Lock()
	defer st.Mu.Unlock()
	var clone *live.SessionRuntimeState
	err := st.units.Do(ctx, func(u Unit) error {
		saved, err := write(WithUnit(ctx, u), u)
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

// PreviousTurn volta a vez. Ele também é gesto de turno — a mesma unidade. Quem volta
// recebe o turno como o deixou, mas o efeito que a vez passada derrubou não
// ressuscita: isso exigiria guardar tudo o que foi derrubado, e voltar é conserto de mesa.
func (st *Store) PreviousTurn(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	return st.turnGesture(ctx, sessionID, func(ctx context.Context, u Unit, s *live.SessionRuntimeState) error {
		live.RewindTurn(s)
		if err := grantFirstTurnMovement(ctx, u, s); err != nil {
			return err
		}
		return limitsTheSickenedTurn(ctx, u, s)
	})
}

// RestartCombat esvazia a fila e os turnos, pelo caminho das MUTAÇÕES.
//
// Ele escrevia direto na coluna (`queries.ResetSessionTracker`) e depois dava
// `Forget` no cache, e o comentário do `Lifecycle` explicava por que as duas
// metades eram obrigatórias. Passando pelo `apply`, as duas somem: o `Mutate`
// grava e o store instala o estado novo no cache — não há cache velho a
// esquecer (ALE-377).
//
// E o que isso compra de verdade é a UNIDADE: o `apply` usa o
// `snapshotsFor(ctx)`, então um gesto que abra a transação leva o esvaziamento
// junto. Escrevendo pelo caderno cru, o mesmo gesto bateria na própria trava e
// esperaria o `busy_timeout` (ALE-371).
//
// A proposta de ataque sem resposta some junto, e ela não aconteceu: o que ela pagou volta.
func (st *Store) RestartCombat(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	var moved *int64
	clone, err := st.unitGesture(ctx, sessionID,
		func(inUnit context.Context, u Unit, s *live.SessionRuntimeState) error {
			var err error
			if moved, err = givesTheProposalBack(inUnit, u, s, s.PendingAttack); err != nil {
				return err
			}
			*s = *live.EmptyRuntimeState()
			return nil
		})
	if err != nil {
		return nil, err
	}
	st.bus.Publish(events.InitiativeReset{SessionID: sessionID})
	st.wakeTheSheet(moved)
	return clone, nil
}

func (st *Store) Reset(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.InitiativeReset{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { live.ResetInitiative(s); return nil })
}

func (st *Store) StartScene(ctx context.Context, sessionID int64, kind live.SceneKind) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.SceneStarted{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { live.StartScene(s, kind); return nil })
}

// MarkUnarmedMiss soma um erro desarmado do Até Acertar (p76) contra o oponente.
func (st *Store) MarkUnarmedMiss(ctx context.Context, sessionID int64, attacker, target string) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.UntilHitChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { live.MarkUnarmedMiss(s, attacker, target); return nil })
}

// ClearUntilHit apaga os erros do lutador: ele acertou um ataque (p76).
func (st *Store) ClearUntilHit(ctx context.Context, sessionID int64, attacker string) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.UntilHitChanged{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { live.ClearUntilHit(s, attacker); return nil })
}

// MarkManaStolen marca o Roubo de Mana de `thief` contra `target` na cena, e diz se ele era
// novo: a segunda vez contra a mesma criatura não rouba nada (p74).
func (st *Store) MarkManaStolen(ctx context.Context, sessionID int64, thief, target string) (bool, error) {
	fresh := false
	_, err := st.apply(ctx, sessionID, events.ManaStolen{SessionID: sessionID}, func(s *live.SessionRuntimeState) error {
		fresh = live.MarkManaStolen(s, thief, target)
		return nil
	})
	return fresh, err
}

// DismissBanner recolhe a faixa do Estandarte do cavaleiro até o fim da cena.
func (st *Store) DismissBanner(ctx context.Context, sessionID, knightID int64) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.BannerDismissed{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { return live.DismissBanner(s, knightID) })
}

func (st *Store) EndScene(ctx context.Context, sessionID int64) (*live.SessionRuntimeState, error) {
	return st.apply(ctx, sessionID, events.SceneEnded{SessionID: sessionID},
		func(s *live.SessionRuntimeState) error { live.EndScene(s); return nil })
}
