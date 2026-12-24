package api

import (
	"log/slog"
	"net/http"

	"t20engine/app/boards"
	"t20engine/app/character"
	"t20engine/app/session"
	"t20engine/domain/live"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
	"t20engine/serve/web/sheetui"
)

// A MESA, com adaptador próprio, e a maior porta do projeto.
//
// O adaptador é o núcleo mais os stores do estado ao vivo, porque a Mesa É a mesa ao vivo, e ela é o que aqueles
// stores guardam. O que ela NÃO tem é o livro, os trincos por personagem e os métodos das outras cenas: aqui está
// escrito de que a Mesa depende, e recebendo o `*Server` estaria escrito "de tudo".
type tableHost struct {
	sceneCore
	boards   *boards.Store
	sessions *session.Store
	presence *live.PresenceRegistry
	bus      *events.Bus
	// liveStreamsClosing fecha quando o processo vai encerrar.
	liveStreamsClosing <-chan struct{}
	revision           func() string
	// rollDie é o dado do servidor (`Server.rollDie`), para o que a mesa rola por conta própria: o dado da marca
	// na fila (ver GLOSSARY, **marca na fila**).
	rollDie func(faces int) (int, error)
	// sheetScene é o adaptador da FICHA, com os gestos e as leituras que a cena dela pede: a Mesa os carrega só para
	// desenhar o painel da ficha embutida (ver o `PlayerSheet`).
	sheetScene    sheetHost
	sheetCommands character.Commands
	sheetReads    character.Reads
	sheetLog      *slog.Logger
}

func (s *Server) tableHost() tableHost {
	return tableHost{
		sceneCore: s.sceneCore(),
		boards:    s.boards, sessions: s.sessions, presence: s.presence, bus: s.bus,
		liveStreamsClosing: s.liveStreamsClosing, revision: func() string { return s.revision },
		rollDie:    s.rollDie,
		sheetScene: s.sheetHost(), sheetCommands: s.characterCommands(), sheetReads: s.characterReads(),
		sheetLog: s.log,
	}
}

// O adaptador cumprindo a porta da MESA (`table.Deps`).
//
// É a porta mais larga da série, e o arquivo é o lugar de dizer por quê: esta é
// a única cena que MOVIMENTA estado ao vivo. As outras leem o banco e desenham;
// esta abre e encerra cena, move peça, pinta terreno, vira turno e empurra tudo
// para quem está olhando.
//
// O sinal de que a fronteira está no lugar: nenhum destes métodos desenha nada,
// e nenhum handler da cena toca banco fora do `Queries`.

// Os quatro STORES do estado ao vivo, inteiros.
//
// Eles são tipos de OUTROS pacotes, e é isso que os deixa atravessar: a cena
// recebe o vocabulário do domínio ao vivo, não o hospedeiro com outro nome.
// Embrulhá-los método a método daria oitenta entradas na porta e nenhuma
// fronteira a mais — é a mesma concessão do `Queries`, e ela tem o mesmo sinal
// de estar no lugar.
func (h tableHost) Boards() *boards.Store            { return h.boards }
func (h tableHost) Sessions() *session.Store         { return h.sessions }
func (h tableHost) Presence() *live.PresenceRegistry { return h.presence }

func (h tableHost) Bus() *events.Bus { return h.bus }

// RollDie é o dado do servidor, o mesmo da ficha e do ataque.
func (h tableHost) RollDie(faces int) (int, error) { return h.rollDie(faces) }

// LiveStreamsClosing fecha quando o processo vai encerrar.
func (h tableHost) LiveStreamsClosing() <-chan struct{} { return h.liveStreamsClosing }

// BuildRevision é o commit deste binário.
func (h tableHost) BuildRevision() string { return h.revision() }

// ── o estado AO VIVO ─────────────────────────────────────────────────────────

// ── a escrita montada em SQL ─────────────────────────────────────────────────
//
// A coluna `notes` não tem query própria no sqlc — quem escreve é um SET
// montado. Ela mora no hospedeiro e não na cena porque cena que compõe SQL é
// cena com o banco dentro. O TÍTULO era o irmão dela e saiu na ALE-344: ele
// mora no `app/session`, que é onde uma escrita sem consulta gerada pode morar.

// ── a casca e a ficha embutida ───────────────────────────────────────────────
//
// O `BookAddress` NÃO está aqui: ele vem embutido do `sceneCore`
// (`scene_core.go`), junto com as outras cinco assinaturas que MAIS DE UMA cena
// pede. Declarar um segundo daria ao `*Server` dois nomes para a mesma coisa.

// PlayerSheet é a ficha EMBUTIDA de quem senta à mesa.
//
// A Mesa pede o painel PRONTO em vez de montar a cena da ficha: montá-la lá
// obrigaria a Mesa a cumprir a `sheetui.Deps` INTEIRA — e ela não usa nenhum
// dos métodos — só para desenhar um painel. (Sem número aqui de propósito: a
// porta está encolhendo fatia a fatia, e um número escrito à mão sobre uma
// família que muda envelhece sozinho.) Nulo é caminho normal, e a falha é
// silenciosa de propósito: estar numa mesa é mais importante que ver a própria
// ficha dentro dela.
func (h tableHost) PlayerSheet(r *http.Request, characterID int64, loaded *sheet.CharacterDTO) *sheetui.View {
	embedded, _, err := sheetui.New(h.sheetScene, h.sheetCommands, h.sheetReads, h.sheetLog).LoadFrom(
		r.Context(), currentUser(r).ID, characterID, loaded, sheetui.AskedTab(""), "", sheetui.Signals{})
	if err != nil {
		return nil
	}
	embedded.Embedded = true
	return &embedded
}
