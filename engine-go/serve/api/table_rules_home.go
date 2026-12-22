package api

import (
	"log/slog"

	"t20engine/app/boards"
	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/engine"
	"t20engine/domain/live"
	"t20engine/infra/events"
	"t20engine/infra/journal"
)

// AS REGRAS DA MESA AO VIVO, com casa própria: a iniciativa, o descanso, quem se
// move e quanto anda, os vitais espelhados no acompanhamento, e a PUBLICAÇÃO do
// quadro para as duas salas por papel.
//
// # Por que ele carrega quase tudo, e por que isso está certo
//
// Esta porta toca quase todos os campos do `*Server`: `boards`, `sessions`,
// `presence`, `sse`, `bus`, `gestureTx` e `catalogs`. Um adaptador que
// carrega quase tudo parece a divisão ter falhado, e é o contrário: a Mesa É a
// mesa ao vivo, e a mesa ao vivo é o que esses stores guardam.
//
// A diferença entre isto e receber o `*Server` não é o tamanho da lista, é o
// que ela **não** tem — o `livro`, a cena da
// Mesa dentro dela mesma, e os métodos das outras dez cenas. Aqui está escrito
// de que a mesa depende; no `*Server` estava escrito "de tudo".
//
// Ele guarda também as regras de campanha e as da ficha, porque a Mesa pergunta
// às duas: quem pode entrar nesta sessão é regra de campanha, e o painel da
// ficha embutida é regra de ficha.
type tableRules struct {
	gestureTx journal.GestureTx
	catalogs  *engine.Catalogs
	boards    *boards.Store
	sessions  *session.Store
	presence  *live.PresenceRegistry
	sse       *live.SSEHub
	bus       *events.Bus
	// liveStreamsClosing fecha quando o processo vai encerrar.
	liveStreamsClosing <-chan struct{}
	revision           func() string
	// rollDie é o dado do servidor (`Server.rollDie`), para o que a mesa rola por conta própria: o dado da marca
	// na fila (ver GLOSSARY, **marca na fila**).
	rollDie  func(faces int) (int, error)
	campaign campaignRules
	sheet    sheetRules
	// sheetScene é o adaptador da FICHA, e a Mesa o carrega por uma razão só: o
	// painel da ficha embutida. Ela pede a cena PRONTA em vez de montá-la — ver
	// o `PlayerSheet`.
	sheetScene sheetHost
	// sheetPlays, sheetCommands e sheetReads acompanham o adaptador acima: montar a cena da
	// ficha pede os gestos dela, e o painel embutido só LÊ. Passá-los zerados
	// seria guardar um ponteiro nulo esperando o primeiro gesto que alguém
	// chamasse daqui.
	sheetPlays    character.Plays
	sheetCommands character.Commands
	sheetReads    character.Reads
	sheetLog      *slog.Logger
}

func (s *Server) tableRules() tableRules {
	return tableRules{
		gestureTx: s.gestureTx, catalogs: s.catalogs,
		boards: s.boards, sessions: s.sessions, presence: s.presence,
		sse: s.sse, bus: s.bus, liveStreamsClosing: s.liveStreamsClosing, revision: func() string { return s.revision },
		campaign: s.campaignRules(), sheet: s.sheetRules(),
		sheetScene: s.sheetHost(), sheetPlays: s.characterPlays(), sheetCommands: s.characterCommands(), sheetReads: s.characterReads(),
		sheetLog: s.log,
		rollDie:  s.rollDie,
	}
}
