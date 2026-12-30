package table

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	datastar "github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/serve/web/ui"
)

// OS GESTOS DO RASCUNHO.
//
// Cada um é a MESMA mutação pura que a mesa aplica, num `EditPlace` em vez de
// num tabuleiro vivo. São GÊMEOS dos da Mesa e não os mesmos: o gêmeo é fiação,
// sem uma linha de regra — quem confere a coordenada, o teto de peças e o
// tamanho da criatura continua sendo o `tabuleiro`, num lugar só.
//
// O que os separa é o que o gesto SIGNIFICA. Na mesa, arrastar propõe um
// movimento com custo e vez, e alguém confirma; aqui a peça vai para a casa e
// acabou. Fundir os dois num handler com um `if` faria a Mesa — a superfície
// mais exercitada do app — depender de uma ramificação que só o rascunho
// percorre.

// DraftRoutes registra as rotas do rascunho.
//
// O endereço é da CAMPANHA e não da mesa: o lugar é do acervo e sobrevive a
// qualquer sessão, que é a diferença entre o rascunho e a cortina.
func (s Scene) DraftRoutes(r chi.Router) {
	r.Get("/campanhas/{campaignId}/lugares/{placeId}", s.handleDraftPage)
	base := "/campanhas/{campaignId}/lugares/{placeId}/tabuleiro"
	// O TRAÇO, como na mesa: as rotas de terreno recebem de ONDE ATÉ ONDE o dedo
	// andou desde o aviso anterior. Ver `board.StrokeSquares`.
	r.Post(base+"/terreno", s.draftCommand(draftPaintsTerrain))
	r.Post(base+"/terreno/limpar", s.draftCommand(draftClearsTerrain))
	r.Post(base+"/terreno/retangulo", s.draftCommand(draftFillsRect))
	r.Post(base+"/terreno/limpar/retangulo", s.draftCommand(draftClearsRect))
	r.Post(base+"/pecas/nova", s.draftCommand(draftNewLoosePiece))
	// MOVER é o gesto que NÃO tem gêmeo na mesa, e é a diferença do draft:
	// lá o arrasto manda uma PARADA e o servidor devolve uma proposta com custo,
	// aqui ele põe a peça na casa. Ver `draftMoveDrop`.
	r.Post(base+"/pecas/{id}/mover", s.draftCommand(draftMovesToken))
	r.Post(base+"/pecas/{id}/editar", s.draftCommand(draftEditsToken))
	r.Post(base+"/pecas/{id}/duplicar", s.draftCommand(draftDuplicatesToken))
	r.Post(base+"/colar", s.draftCommand(draftPastesToken))
	r.Post(base+"/grupo/mover", s.draftCommand(draftMovesGroup))
	r.Post(base+"/pecas/{id}/remover", s.draftCommand(draftRemovesToken))
	r.Post(base+"/pecas/{id}/visibilidade", s.draftCommand(draftTogglesVisibility))
	r.Post(base+"/marcadores/novo", s.draftCommand(draftMarksTheSpot))
	r.Post(base+"/marcadores/{id}/revelar", s.draftCommand(draftRevealsMarker))
	r.Post(base+"/marcadores/{id}/cor/{cor}", s.draftCommand(draftPaintsMarker))
	r.Post(base+"/marcadores/{id}/remover", s.draftCommand(draftErasesMarker))
	r.With(middleware.RequestSize(maxMapRequest)).Post(base+"/fundo", s.draftCommand(draftPutsTheMap, draftKept))
	r.Post(base+"/pecas/{id}/imagem", s.draftCommand(draftChoosesTokenImage))
	r.Post(base+"/chao", s.draftCommand(draftChangesGround, draftGrounds))
	shelfRoutes(r, "/campanhas/{campaignId}/lugares/{placeId}"+shelfPath, s.draftShelfCommand)
	r.Post(base+"/fundo/ajustar", s.draftCommand(draftFitsTheMap))
	r.Post(base+"/fundo/tirar", s.draftCommand(draftRemovesTheMap))
	// MEDIR e LAÇAR não são comandar, e por isso as três de baixo NÃO passam pelo
	// `draftCommand`: elas não mutam nada e respondem só com sinais. Um
	// `EditPlace` aqui gravaria o acervo a cada movimento do dedo sobre a régua.
	r.Post(base+"/regua", s.handleDraftRuler)
	r.Post(base+"/gabarito", s.handleDraftTemplate)
	r.Post(base+"/marcar-area", s.handleDraftLasso)
}

// ── MEDIR o rascunho ─────────────────────────────────────────────────────────
//
// A régua e o gabarito são desenhados no rascunho porque não são `GMOnly` e o
// trilho inteiro veio junto com o `gmTools`. As rotas PRECISAM vir junto: sem
// elas o trilho oferece um gesto que o servidor não atende — 404, tela que não
// muda, e nada explicando por quê. Quem varre isso é o
// `TestEveryDraftToolHasARoute`.
//
// E elas pertencem aqui e não só ao combate: *"cabe a bola de fogo nesta
// sala?"* é pergunta de PREPARAÇÃO — é montando a cripta que se decide o
// tamanho dela.

// handleDraftRuler é o gêmeo mais fino do arquivo: ele não olha o tabuleiro.
//
// A régua lê as paradas dos SINAIS e devolve a leitura de cada perna mais o
// total, e nada disso depende de o mapa ser a mesa ou o acervo. O que muda em
// relação ao da Mesa é só a trava — e ela muda de natureza, que é a razão de o
// gêmeo existir em vez de a rota ser registrada duas vezes.
func (s Scene) handleDraftRuler(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.draftGm(w, r); !ok {
		return
	}
	stops, err := rulerStops(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeSignals(w, r, polylineReading(stops))
}

// handleDraftTemplate desenha a área e diz quem ela pega (T20 p225).
//
// A cena vem do `PlaceScene` e NÃO passa pelo `BoardForRole`, ao contrário da
// Mesa. Lá a redação por papel existe porque quem pergunta "quem o cone pega?"
// não pode descobrir por aí a peça que a cortina esconde DELE; aqui não há
// outro papel — o rascunho é privativo por construção, e quem não mestra a
// campanha não chega até esta linha (`draftGm`).
//
// A peça ESCONDIDA entra na conta de propósito, e é a consequência que vale
// dizer: montando a emboscada, o mestre pergunta se a bola de fogo pega o
// assassino que a mesa ainda não vê. Redigir aqui esconderia dele a resposta que
// ele veio buscar.
func (s Scene) handleDraftTemplate(w http.ResponseWriter, r *http.Request) {
	c, ok := s.draftGm(w, r)
	if !ok {
		return
	}
	requested, origin, mira, err := pointsFromBody(r)
	if err != nil {
		http.Error(w, "a origem e a mira do gabarito precisam ser dois pares de números", http.StatusBadRequest)
		return
	}
	kind, err := urlTemplate(requested.Shape)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// A MIRA ainda não foi dada quando ela é a própria origem: o cone e a linha
	// precisam apontar para algum lado, e escolher um pelo servidor seria
	// inventar a decisão que falta.
	if pointsTemplate(kind) && mira == origin {
		writeSignals(w, r, ui.SignalPatch{}.Text("template_path", "").Text("template_text", "Clique de novo para apontar."))
		return
	}
	squares := engine.AreaSquares(origin, engine.Area{
		Kind: kind, Size: templateSize(requested.Size),
		Direction: templateDirection(origin, mira),
	})
	// A cena pode ter sumido entre desenhar a tela e medir — outro navegador do
	// mestre pode ter apagado o lugar. O desenho sai de qualquer jeito; o que
	// falta é a lista de quem ele pega, e "ninguém" é a resposta honesta para um
	// mapa que não existe mais.
	scene, err := s.campaignReads.PlaceScene(r.Context(), c.CampaignID, c.PlaceID)
	if err != nil {
		scene = nil
	}
	writeSignals(w, r, ui.SignalPatch{}.
		Text("template_path", squaresPath(squares)).
		Text("template_text", takesTemplateWho(scene, squares)))
}

// handleDraftLasso devolve os ids das peças dentro do laço, como o `handleMarcarArea` da Mesa.
func (s Scene) handleDraftLasso(w http.ResponseWriter, r *http.Request) {
	c, ok := s.draftGm(w, r)
	if !ok {
		return
	}
	_, from, to, err := pointsFromBody(r)
	if err != nil {
		http.Error(w, "os cantos do laço precisam ser dois pares de números", http.StatusBadRequest)
		return
	}
	scene, err := s.campaignReads.PlaceScene(r.Context(), c.CampaignID, c.PlaceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeSignals(w, r, ui.SignalPatch{}.Text(markedTokensSignal, strings.Join(board.TokensInRectangle(scene, from, to), ",")))
}

// handleDraftPage desenha a cena guardada, pronta para montar.
func (s Scene) handleDraftPage(w http.ResponseWriter, r *http.Request) {
	c, ok := s.draftGm(w, r)
	if !ok {
		return
	}
	view, err := s.draftPageOf(r.Context(), c)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	// SEM `Init`, ao contrário da Mesa: não há stream. O rascunho tem um leitor
	// só e nada acontece nele que não tenha sido esta pessoa fazendo — uma
	// conexão SSE aberta aqui ficaria esperando um evento que ninguém publica.
	s.deps.WritePage(w, r, http.StatusOK, ui.Page{
		Title:   "Rascunho · " + view.Place,
		Signals: tableSignalsExpr(s.deps.BuildRevision()),
	}, draftBody(view))
}

// draftCommand é o gateway dos gestos: trava, muta, redesenha.
//
// Irmão do `boardCommand` e separado dele porque as três pontas são outras. A
// trava é da CAMPANHA e não da sessão; não há quem avisar, porque não há
// mesa esperando; e a resposta redesenha UMA região, porque a página do rascunho
// tem uma só — a Mesa manda nove.
func (s Scene) draftCommand(
	mutate func(Scene, draftCtx, *board.BoardState) error, alsoDraws ...draftPart,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := s.draftGm(w, r)
		if !ok {
			return
		}
		// A leitura dos sinais vem ANTES do `NewSSE`, e a ordem é obrigatória: o
		// `NewSSE` assume a resposta e fecha o corpo do pedido. A ordem inversa passa
		// VERDE em teste de handler e falha no servidor de verdade.
		_, err := s.campaignCommands.EditPlace(r.Context(), c.Who, c.CampaignID, c.PlaceID,
			func(b *board.BoardState) error { return mutate(s, c, b) })

		s.answersDraft(w, r, c, err, ui.SignalPatch{}, alsoDraws...)
	}
}

// draftShelfCommand é o gesto que mexe na conta, e não no lugar: a estante e o tabuleiro se redesenham, porque apagar uma
// imagem pode tirar o mapa daqui.
func (s Scene) draftShelfCommand(gesture shelfGesture) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, ok := s.draftGm(w, r)
		if !ok {
			return
		}
		signals := ui.SignalPatch{}
		err := gesture(s, r, c.Who.ID, signals)
		s.answersDraft(w, r, c, err, signals, draftKept)
	}
}

// draftPart é uma região da Biblioteca que o gesto também muda.
type draftPart = func(draftView) templ.Component

func draftGrounds(v draftView) templ.Component { return gmLibraryGrounds(v.libraryPanel()) }
func draftKept(v draftView) templ.Component    { return gmLibraryKept(v.libraryPanel()) }

// answersDraft redesenha o rascunho e diz a recusa, ou a apaga.
func (s Scene) answersDraft(w http.ResponseWriter, r *http.Request, c draftCtx, err error, signals ui.SignalPatch, alsoDraws ...draftPart) {
	sse := datastar.NewSSE(w, r)
	sentence := ""
	if err != nil {
		sentence = err.Error()
	}
	// REDESENHA NOS DOIS CAMINHOS, inclusive na recusa: é o que mostra que a
	// cena continua como estava, ao lado da frase que diz por quê. Sem isso
	// uma recusa deixa a tela mostrando o gesto que o servidor não aceitou.
	if view, readErr := s.draftPageOf(r.Context(), c); readErr == nil {
		for _, draws := range append([]draftPart{draftBoardRegion}, alsoDraws...) {
			if fragment, drawErr := ui.RenderFragment(r.Context(), draws(view)); drawErr == nil {
				_ = sse.PatchElements(fragment)
			}
		}
	}
	_ = sse.MarshalAndPatchSignals(signals.Text("command_error", sentence))
}

// ── o TERRENO (T20 p238) ─────────────────────────────────────────────────────

func draftPaintsTerrain(st Scene, c draftCtx, b *board.BoardState) error {
	requested, trait, err := strokeFromBody(c.R)
	if err != nil {
		return err
	}
	species := board.KnownTerrainKind(requested.Kind)
	for _, square := range trait {
		board.PaintTerrain(b, square, species)
	}
	return nil
}

func draftClearsTerrain(st Scene, c draftCtx, b *board.BoardState) error {
	_, trait, err := strokeFromBody(c.R)
	if err != nil {
		return err
	}
	for _, square := range trait {
		board.ClearSquare(b, square)
	}
	return nil
}

func draftFillsRect(st Scene, c draftCtx, b *board.BoardState) error {
	requested, squares, err := rectFromBody(c.R)
	if err != nil {
		return err
	}
	species := board.KnownTerrainKind(requested.Kind)
	for _, square := range squares {
		board.PaintTerrain(b, square, species)
	}
	return nil
}

func draftClearsRect(st Scene, c draftCtx, b *board.BoardState) error {
	_, squares, err := rectFromBody(c.R)
	if err != nil {
		return err
	}
	for _, square := range squares {
		board.ClearSquare(b, square)
	}
	return nil
}

// ── as PEÇAS ─────────────────────────────────────────────────────────────────

// draftNewLoosePiece é a peça avulsa: a porta, o baú, o barril.
//
// Ela lê a MESMA tira que a mesa lê (`loosePieceSignals`), com as mesmas
// recusas — nome obrigatório, tamanho da Tab. 5-4, aparência conhecida — e a
// MESMA montagem (`tokenFromLooseDraft`), que antes estava escrita duas vezes.
func draftNewLoosePiece(st Scene, c draftCtx, b *board.BoardState) error {
	piece, err := st.askedLoosePiece(c.R, c.Who.ID)
	if err != nil {
		return err
	}
	return board.AddToken(b, piece, st.deps.Boards().NewID)
}

// draftMovesToken põe a peça na casa, sem proposta e sem custo.
func draftMovesToken(st Scene, c draftCtx, b *board.BoardState) error {
	square, err := squareOnly(c.R)
	if err != nil {
		return err
	}
	return board.UpdateToken(b, chi.URLParam(c.R, "id"), board.TokenPatch{X: &square.X, Y: &square.Y})
}

func draftEditsToken(st Scene, c draftCtx, b *board.BoardState) error {
	var signals tokenSignals
	if err := datastar.ReadSignals(c.R, &signals); err != nil {
		return fmt.Errorf("não entendi o formulário da peça: %v", err)
	}
	name := strings.TrimSpace(signals.Name)
	if name == "" {
		return errors.New("a peça precisa de um nome")
	}
	// A MESMA recusa da mesa: quem conhece as seis categorias é a escada.
	if _, err := engine.ObjectDefense(signals.Size); err != nil {
		return err
	}
	return board.UpdateToken(b, chi.URLParam(c.R, "id"), board.TokenPatch{Label: &name, Size: &signals.Size})
}

func draftDuplicatesToken(st Scene, c draftCtx, b *board.BoardState) error {
	// O rascunho não tem fila: laço nulo, sempre peão mudo.
	return board.DuplicateToken(b, chi.URLParam(c.R, "id"), nil, st.deps.Boards().NewID)
}

// draftPastesToken põe outra igual onde o mestre está olhando. A origem é o próprio rascunho: a área de transferência é da
// página, e a página é de um lugar só.
func draftPastesToken(st Scene, c draftCtx, b *board.BoardState) error {
	area, err := clipboardFrom(c.R)
	if err != nil {
		return err
	}
	template := board.FindToken(b, area.Token)
	if template == nil {
		return errors.New("a peça copiada não está mais neste lugar")
	}
	return board.PasteToken(b, *template, nil, area.Destination.X, area.Destination.Y, st.deps.Boards().NewID)
}

// draftMovesGroup desloca as peças marcadas pelo laço.
func draftMovesGroup(st Scene, c draftCtx, b *board.BoardState) error {
	drag, err := partyDrag(c.R)
	if err != nil {
		return err
	}
	return board.MoveGroup(b, drag.ids, drag.Delta.X, drag.Delta.Y)
}

func draftRemovesToken(st Scene, c draftCtx, b *board.BoardState) error {
	return board.TakeTokenOff(b, chi.URLParam(c.R, "id"))
}

// draftTogglesVisibility esconde a peça que a mesa NÃO deve ver quando a cena
// chegar à mesa — a emboscada montada na quinta-feira.
//
// ALTERNA lendo o estado atual, como na mesa: escrever o valor desejado faria a
// tela ser a fonte da verdade de um estado que é do servidor.
func draftTogglesVisibility(st Scene, c draftCtx, b *board.BoardState) error {
	return board.ToggleTokenHidden(b, chi.URLParam(c.R, "id"))
}

// ── os MARCADORES ────────────────────────────────────────────────────────────

func draftMarksTheSpot(st Scene, c draftCtx, b *board.BoardState) error {
	square, err := squareOnly(c.R)
	if err != nil {
		return err
	}
	return board.AddNextMarker(b, square, st.deps.Boards().NewID)
}

func draftRevealsMarker(st Scene, c draftCtx, b *board.BoardState) error {
	return board.ToggleMarkerHidden(b, chi.URLParam(c.R, "id"))
}

func draftPaintsMarker(st Scene, c draftCtx, b *board.BoardState) error {
	color := chi.URLParam(c.R, "cor")
	if !board.KnownMarkerColor(color) {
		return fmt.Errorf("a cor %q não existe; as do mapa são %s", color, coresEmPortugues())
	}
	return board.UpdateMarker(b, chi.URLParam(c.R, "id"), board.NewMarkerColor(color))
}

func draftErasesMarker(st Scene, c draftCtx, b *board.BoardState) error {
	return board.EraseMarker(b, chi.URLParam(c.R, "id"))
}
