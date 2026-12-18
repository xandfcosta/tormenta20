package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"t20engine/app/boards"
	"t20engine/app/campaign"
	"t20engine/app/character"
	"t20engine/app/combat"
	"t20engine/app/initiative"
	"t20engine/app/rest"
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/config"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/events"
	"t20engine/infra/journal"
	"t20engine/serve/web/table"
)

// Server é a RAIZ DE COMPOSIÇÃO: ele guarda o que o app inteiro precisa e
// cumpre a porta de cada cena.
type Server struct {
	// liveStreamsClosing fecha quando o processo vai encerrar. Ver `CloseLiveStreams`.
	liveStreamsClosing chan struct{}
	closeStreamsOnce   sync.Once
	// revision é o commit deste binário, ou vazio quando ele não foi compilado de um
	// checkout. Ver `buildRevision`.
	revision string

	// fixedD20 é o d20 que a BANCADA crava, e zero em produção, onde o dado é o
	// `engine.RollDie`. Ele é lido na hora de rolar, e não na de montar, porque a cena da
	// Mesa é montada uma vez só no construtor. Só o d20: os outros dados continuam
	// rolando, para um caso que crava o ataque não cravar também o dano.
	fixedD20 int

	// backups são os backups que o admin abriu para consulta, e nulo no app montado SOBRE um backup: lá
	// dentro não se abre outro. backupWhen é a data desse backup, e vazio na produção.
	backups    *backupViews
	backupWhen string

	// log recebe o que um handler não pode responder ao cliente: a causa de um
	// 500. É campo, e não o `slog` global, para o teste ler o que foi registrado.
	log *slog.Logger
	cfg config.Config
	// pools são os dois lados do banco. O de escrita só sai cru para o backup do admin: o `VACUUM INTO` não é
	// comando de jogo.
	pools db.Pools
	// gestureTx é a transação do comando, uma para o servidor inteiro: todo caso de uso que grava a recebe, e o
	// que o servidor lê fora de comando pede a ela o caderno, que é o do pool de leitura.
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs       // nulo só na bancada que o desliga de propósito
	sessions  *session.Store         // a fila e a cena de cada sessão, em memória
	boards    *boards.Store          // os tabuleiros táticos vivos por sessão
	presence  *live.PresenceRegistry // quem está online em cada sala
	sse       *live.SSEHub           // os leitores SSE por sessão e papel
	// bus é o barramento: o que acontece numa mesa vira notícia tipada, e quem
	// desenha cena escuta.
	bus  *events.Bus
	book servedBook // o PDF do book, quando `LIVRO_PDF` aponta para um
	// tableScene é a cena da Mesa, montada UMA vez — ver o construtor.
	tableScene table.Scene
	// tableMemory é a memória efêmera da Mesa por `(sessão, pessoa)`, e é campo
	// do servidor porque DOIS a querem: a cena, que a lê e escreve, e o ciclo da
	// sessão, que a esvazia quando a sessão deixa de existir. Um `table.New` que
	// a montasse por dentro não teria como ser esquecido (ALE-377).
	tableMemory *table.EphemeralTableState
	// watchRequests embrulha cada pedido dos dois roteadores, e só a BANCADA o preenche: é por onde o
	// detector das gravações sem evento (`write_watch_test.go`) vigia todo pedido, inclusive o que um teste
	// manda direto ao roteador. Em produção fica nulo, e o roteador nem o pendura.
	watchRequests func(http.Handler) http.Handler
}

// Aqui moravam o contador `inBackground` e o `WaitForBackground`, que faziam o
// encerramento esperar o trabalho disparado DEPOIS da resposta.
//
// **O terreno deles sumiu** (ALE-375): o único trabalho que eles contavam era a
// gravação do tabuleiro em goroutine, e ela virou parte da mutação. Não há mais
// nada que rode depois da resposta, então não há o que esperar — e um contador
// que ninguém incrementa faz o `Shutdown` parecer que espera algo.
//
// O que eles protegiam, para quem for reintroduzir trabalho em segundo plano:
// uma goroutine que ninguém espera escreve num banco que o encerramento já
// fechou. Em produção isso corta a última gravação da noite; no TESTE o sintoma
// é pior de ler — o `t.TempDir()` falha com "directory not empty", porque o
// SQLite recria `-wal`/`-shm` depois do `RemoveAll`, e a mensagem fala da
// LIMPEZA e não do defeito. Trabalho novo em goroutine traz o contador de volta.

// RecordPendingMigrations grava as fichas que uma migração de dados marcou. Ver
// `character.RecordPendingMigrations`.
func (s *Server) RecordPendingMigrations(ctx context.Context) error {
	return s.characterPlays().RecordPendingMigrations(ctx)
}

// RecordMissingGeneses grava a gênese das fichas e das campanhas de antes do diário. Ver
// `character.RecordMissingGeneses` e `campaign.Lifecycle.RecordMissingGeneses`.
func (s *Server) RecordMissingGeneses(ctx context.Context) error {
	if err := s.characterPlays().RecordMissingGeneses(ctx); err != nil {
		return err
	}
	return s.campaignLifecycle().RecordMissingGeneses(ctx)
}

// SyncLevelChoices situa as escolhas por nível de toda ficha. Ver `character.SyncAllLevelChoices`.
func (s *Server) SyncLevelChoices(ctx context.Context) error {
	return s.characterPlays().SyncAllLevelChoices(ctx)
}

// CloseLiveStreams encerra os fluxos ao vivo, o da mesa e o da ficha solta, e é o que deixa o
// `Shutdown` terminar.
//
// O `Shutdown` espera toda requisição em curso, e um fluxo aberto não termina sozinho:
// com um jogador só conectado, o desligamento gastava o prazo inteiro e acabava forçado.
// É um canal próprio, e não o contexto da requisição, porque cancelar o contexto de
// todas cortaria no meio as gravações que o `Shutdown` existe para esperar.
func (s *Server) CloseLiveStreams() {
	s.closeStreamsOnce.Do(func() { close(s.liveStreamsClosing) })
	// Os backups abertos têm fluxos próprios, e seguram o encerramento como os daqui.
	if s.backups != nil {
		s.backups.closeAll()
	}
}

// characterChanged avisa as mesas AO VIVO e a ficha solta aberta que uma ficha mudou.
//
// Sem ele, o mestre aplica "Caído" pela ficha do combatente e a tela do jogador
// não fica sabendo — e o motor deriva Defesa e perícias da condição, então os
// dois passam a ver números diferentes do mesmo personagem sem nada dizer que
// discordam.
//
// A busca é por sessão VIVA e só as que têm o personagem na fila: avisar mesa
// que não o tem mandaria todo cliente da casa refazer busca a cada ficha salva.
func (sr sheetRules) characterChanged(ctx context.Context, characterID int64) {
	// O AVISO PARA AS CENAS DO SERVIDOR é por PERSONAGEM e não por sessão: quem
	// escuta é o stream da Mesa de quem tem essa ficha aberta, e a busca por
	// sessão viva abaixo responde outra pergunta — a do hub SSE, que fala com a
	// sala inteira.
	//
	// O aviso sai DEPOIS DO COMMIT: o comando da ficha e o da Mesa avisam de dentro do gesto, e quem acorda relê
	// o banco por outra conexão, que antes do commit ainda vê a ficha velha.
	journal.AfterCommit(ctx, func() {
		sr.bus.Publish(events.CharacterChanged{CharacterID: characterID})
		for _, sessionID := range sr.sessions.LiveSessionsWithCharacter(ctx, characterID) {
			sr.sse.Emit(sessionID, "", "character-changed", characterChangedNotice{CharacterID: characterID})
		}
		sr.remeasurePieces(ctx, characterID)
	})
}

// characterChangedNotice é o aviso `character-changed` que vai pelo SSE da sala.
type characterChangedNotice struct {
	CharacterID int64 `json:"characterId"`
}

// remeasurePieces mede a ficha de novo para as peças dela nos tabuleiros abertos: o interruptor
// ligado, a condição posta e o voo sustentado que cai na virada da vez mudam o deslocamento no
// meio da cena (ALE-654). A ficha só é computada quando há peça dela em algum tabuleiro.
//
// QUEM RESPONDE ONDE HÁ PEÇA É O STORE DOS TABULEIROS, que guarda as peças. Pela Mesa este método roda
// no aviso de depois do commit, e ali a trava da sessão já está SOLTA: o `lockedGesture` a solta antes de
// a transação fechar. Quem mudar essa ordem faz o aviso pedir de novo a trava que o gesto segura.
//
// Falha em LOG, e não no gesto: a ficha já foi gravada, e recusar o interruptor porque o mapa não
// acompanhou desfaria uma coisa certa por causa de outra.
func (sr sheetRules) remeasurePieces(ctx context.Context, characterID int64) {
	if sr.boards == nil {
		return
	}
	sessions, err := sr.boards.SessionsWithPieceOf(ctx, characterID)
	if err != nil {
		slog.Warn("tabuleiro: sessões com peça da ficha não lidas", "character_id", characterID, "err", err)
		return
	}
	if len(sessions) == 0 {
		return
	}
	movement, err := boards.MovementOf(ctx, sr.gestureTx.Queries(ctx), sr.catalogs, characterID)
	if err != nil {
		slog.Warn("tabuleiro: ficha não medida para as peças", "character_id", characterID, "err", err)
		return
	}
	for _, sessionID := range sessions {
		if err := sr.boards.RemeasureCharacter(ctx, sessionID, characterID, movement); err != nil {
			slog.Warn("tabuleiro: peças não medidas de novo", "character_id", characterID, "session_id", sessionID, "err", err)
		}
	}
}

// NewServer monta o servidor. Os pools já chegam abertos, e o banco migrado, pelo `db.OpenPools`;
// `catalogs` pode ser nulo, e quem depende de regra confere.
func NewServer(cfg config.Config, pools db.Pools, catalogs *engine.Catalogs) *Server {
	return withBackups(newServer(cfg, pools, sqlcgen.New(pools.Writes), sqlcgen.New(pools.Reads), catalogs, ""))
}

// NewPreparedServer é o `NewServer` do processo de verdade: as consultas saem PREPARADAS, e o SQLite deixa de
// compilar o SQL a cada chamada — os quatro comandos de um gesto da sessão numa transação foram de ~140 µs
// para ~80 µs (medido no NVMe). Preparar as 213 consultas custa ~6 ms, e por isso os testes, que montam um
// servidor por caso, ficam no `NewServer`: pagariam isso milhares de vezes. Que toda consulta prepara contra o
// esquema migrado prova o `TestEveryQueryPreparesAgainstTheMigratedSchema`, e o e2e sobe este caminho.
//
// As consultas se preparam UMA vez em cada pool, porque a preparada pertence ao pool em que nasceu.
//
//	srv, err := api.NewPreparedServer(ctx, cfg, pools, primeCatalogs())
func NewPreparedServer(ctx context.Context, cfg config.Config, pools db.Pools, catalogs *engine.Catalogs) (*Server, error) {
	writes, err := sqlcgen.Prepare(ctx, pools.Writes)
	if err != nil {
		return nil, fmt.Errorf("preparar as consultas de escrita do banco %s: %w", cfg.DatabasePath, err)
	}
	reads, err := sqlcgen.Prepare(ctx, pools.Reads)
	if err != nil {
		return nil, fmt.Errorf("preparar as consultas de leitura do banco %s: %w", cfg.DatabasePath, err)
	}
	return withBackups(newServer(cfg, pools, writes, reads, catalogs, "")), nil
}

func withBackups(srv *Server) *Server {
	srv.backups = newBackupViews(srv)
	return srv
}

// newServer monta o app sobre um banco. `backupWhen` não vazio é o app sobre um BACKUP aberto para
// consulta (ver `backupViews`): ele entra aqui, e não depois, porque a cena da Mesa copia o núcleo das
// cenas ao ser montada, logo abaixo, e a faixa do backup sai desse núcleo.
func newServer(
	cfg config.Config, pools db.Pools, writes, reads *sqlcgen.Queries, catalogs *engine.Catalogs, backupWhen string,
) *Server {
	// UM barramento para os dois stores e para o servidor: um por store faria
	// quem escuta juntar as peças de novo.
	bus := &events.Bus{}
	// O `srv` é declarado antes do literal porque a porta dos vitais precisa
	// PERGUNTAR o motor a ele, e não recebê-lo por cópia: o `primeCatalogs` troca
	// o campo depois daqui.
	var srv *Server
	// UM adaptador para as DUAS portas da ficha: a fonte é a mesma tabela e a
	// mesma conexão, e o que as separa é o motivo de mudar, não o número de
	// structs.
	engineOfNow := func() *engine.Catalogs { return srv.catalogs }
	// A TRANSAÇÃO DO COMANDO, uma para o servidor inteiro: todo caso de uso que grava a recebe.
	gestureTx := journal.NewPreparedGestureTx(pools, writes, reads)
	// A FICHA GRAVADA PELA MESA AVISA DEPOIS DO COMMIT, e mede as peças de novo: quem acorda relê o banco por
	// outra conexão, e antes do commit leria a ficha velha. O `journal.AfterCommit` roda na hora quando não há
	// gesto aberto. A remedição é a da vez que passa e derruba o voo sustentado que ninguém pagou (ALE-654),
	// gravação que não passa pelo funil da cena (`characterChanged`).
	piecesOf := func(ctx context.Context, characterID int64) {
		srv.sheetRules().remeasurePieces(ctx, characterID)
	}
	fromSheet := sheetVitals{gestureTx: gestureTx, catalogs: engineOfNow, touched: func(ctx context.Context, characterID int64) {
		journal.AfterCommit(ctx, func() {
			bus.Publish(events.CharacterChanged{CharacterID: characterID})
			piecesOf(ctx, characterID)
		})
	}}
	srv = &Server{
		liveStreamsClosing: make(chan struct{}),
		revision:           buildRevision(),
		cfg:                cfg, pools: pools, catalogs: catalogs, backupWhen: backupWhen,
		gestureTx: gestureTx,
		log:       slog.Default(),
		// Lido UMA vez, no boot: o dígito do endereço vem do `os.Stat`, e
		// refazê-lo por requisição seria ir ao disco para responder um cabeçalho.
		book:     openServedBook(cfg),
		sessions: session.NewStore(session.NewSnapshots(gestureTx), gestureTx, live.NewUUID, fromSheet, fromSheet, bus),
		boards:   boards.NewStore(gestureTx, boards.NewSnapshots, live.NewUUID, bus),
		bus:      bus,
		presence: live.NewPresenceRegistry(),
		sse:      live.NewSSEHub(),
		// ANTES da cena e ANTES do ciclo, porque os dois a recebem: é o que faz
		// o fim de uma sessão alcançar a lente e a aba escolhida.
		tableMemory: table.NewEphemeralTableState(bus),
	}
	// A CENA DA MESA é montada UMA vez e o servidor guarda a instância: ela lê e
	// escreve a `tableMemory`, e um `table.New` por requisição daria um estado
	// novo a cada pedido.
	srv.primeCatalogs(catalogs)
	return srv
}

// primeCatalogs troca o motor e RECONSTRÓI a cena da Mesa, e as duas coisas
// andam juntas: o adaptador da Mesa COPIA o `*engine.Catalogs` quando é
// montado, então trocar o campo sem reconstruir deixa a Mesa com o motor de
// antes.
func (s *Server) primeCatalogs(catalogs *engine.Catalogs) {
	s.catalogs = catalogs
	s.tableScene = table.New(
		s.tableHost(), s.sessionLifecycle(), s.tableMemory, s.restParty(),
		s.initiativeQueue(), s.campaignCast(), s.characterPlays(), s.combatStrike(),
		s.combatRoster(), s.boardGestures())
}

// boardGestures são os gestos que escrevem no tabuleiro E na fila, e que por
// isso abrem o gesto, uma transação para os dois (ALE-376).
func (s *Server) boardGestures() boards.Gestures {
	return boards.NewGestures(s.boards, s.sessions, s.gestureTx, session.NewAccess(s.gestureTx))
}

// combatRoster diz quem está por trás de uma linha da fila — a ficha, o verbete ou o bloco —, e é montado AQUI só:
// o golpe e a Mesa (a imunidade às condições) leem a natureza do mesmo leitor.
func (s *Server) combatRoster() combat.Roster {
	return combat.NewRoster(s.gestureTx, s.catalogs)
}

// combatStrike é o caso de uso de ATACAR.
//
// O DADO é injetado aqui e não escolhido lá dentro, e é o que torna a regra
// testável: o caso de uso recebe uma função que devolve 1..faces, e a bancada
// passa um dado cravado. Em produção ela é o `engine.RollDie`, com
// aleatoriedade criptográfica pela razão que ele registra — duas mesas
// atendidas ao mesmo tempo não podem ter rolagens correlacionadas.
func (s *Server) combatStrike() combat.Strike {
	return combat.NewStrike(
		s.combatRoster(), s.sessions,
		combat.NewBoardSituations(s.boards), s.rollDie,
	)
}

// rollDie é o dado do servidor: o `engine.RollDie`, ou o d20 que a bancada cravou.
func (s *Server) rollDie(faces int) (int, error) {
	if faces == 20 && s.fixedD20 > 0 {
		return s.fixedD20, nil
	}
	roll, err := engine.RollDie(faces)
	return roll.Value, err
}

// sessionLifecycle é o caso de uso do ciclo, montado com o que o servidor tem.
//
// O `*Server` o CONSTRÓI e não o cumpre: a camada de aplicação não é adaptador
// de nada — ela existe abaixo daqui, e quem a usa (esta casa e a cena) a importa
// direto.
func (s *Server) initiativeQueue() initiative.Queue {
	return initiative.NewQueue(s.gestureTx, s.catalogs, s.sessions)
}

// characterBirths é o caso de uso do nascimento, montado com o que o servidor
// tem — inclusive o `*sql.DB`, porque aqui a TRANSAÇÃO é do caso de uso.
func (s *Server) characterBirths() character.Births {
	return character.NewBirths(s.gestureTx, s.catalogs)
}

// characterPlays são os gestos da ficha em jogo, montados com o mesmo trio.
func (s *Server) characterPlays() character.Plays {
	return character.NewPlays(s.gestureTx, s.catalogs, s.rollDie)
}

// sessionAccess é a TRAVA de quem alcança campanha e sessão, montada com o que
// o servidor tem. Ela já era construída duas vezes — dentro do `Lifecycle` e
// dentro do `campaignRules` —, e é barata: uma cópia de ponteiro.
// campaignCast é o ELENCO de NPCs de uma campanha, montado com a mesma TRAVA
// que os outros gestos da campanha usam.
func (s *Server) campaignCast() campaign.Cast {
	return campaign.NewCast(s.gestureTx, s.sessionAccess(), s.bus)
}

// campaignDirectory é o acervo de campanhas: quais existem para quem pede.
func (s *Server) campaignDirectory() campaign.Directory {
	return campaign.NewDirectory(s.gestureTx)
}

// campaignLifecycle é o ciclo de uma campanha: abrir, renomear, cunhar convite, excluir.
// Ele recebe a TRAVA e autoriza sozinho.
func (s *Server) campaignLifecycle() campaign.Lifecycle {
	return campaign.NewLifecycle(s.gestureTx, s.sessionAccess(), s.sessionLifecycle(), s.bus)
}

// campaignRulebook são as regras da campanha: as opcionais, as da mesa e as melhorias da mesa.
func (s *Server) campaignRulebook() campaign.Rulebook {
	return campaign.NewRulebook(s.gestureTx, s.sessionAccess(), func() *engine.Catalogs { return s.catalogs }, s.bus)
}

// campaignSeating senta alguém à mesa: as travas, a cópia do herói e o membro.
func (s *Server) campaignPlaces() campaign.Places {
	return campaign.NewPlaces(s.gestureTx, s.boards.NewID, s.bus)
}

func (s *Server) campaignSeating() campaign.Seating {
	return campaign.NewSeating(s.gestureTx, s.bus)
}

func (s *Server) sessionAccess() session.Access {
	return session.NewAccess(s.gestureTx)
}

func (s *Server) restParty() rest.Party {
	return rest.NewParty(s.gestureTx, s.sessions, s.catalogs, s.characterPlays(), s.bus)
}

// sessionLifecycle é o ciclo com TODOS os mapas por sessão do processo: a fila
// (que ele já tem), os tabuleiros, e a memória efêmera da Mesa. Um mapa que fique
// fora desta lista sobrevive à sessão que o continha (ALE-377).
func (s *Server) sessionLifecycle() session.Lifecycle {
	return session.NewLifecycle(s.gestureTx, s.sessions, s.bus, s.tableMemory)
}

// sceneCore é montado por chamada e não guardado num campo: são três ponteiros
// copiados, e um campo daria ao `*Server` mais uma coisa para manter
// consistente com ele mesmo.
func (s *Server) sceneCore() sceneCore {
	return sceneCore{gestureTx: s.gestureTx, catalogs: s.catalogs, book: s.book.address, backupWhen: s.backupWhen}
}
