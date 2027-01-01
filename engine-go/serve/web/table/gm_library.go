package table

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"t20engine/app"
	"t20engine/domain/account"
	"t20engine/domain/board"
	"t20engine/domain/library"
	"t20engine/domain/live"
	"t20engine/domain/picture"
	"t20engine/domain/search"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// A BIBLIOTECA do mestre (ver GLOSSARY): as imagens que o app traz, os chãos do lugar e as imagens da conta dele. É módulo
// da mesa e página à parte. O que se escolhe nela vai para o mapa pelos gestos do tabuleiro (`piece_image.go`,
// `map_background.go`); aqui ficam os da própria estante, que são enviar e apagar.

// librarySignals nascem com a página. `piece_for` é a peça que espera uma imagem, e vazio é a Biblioteca de sempre;
// `library_kept` é a imagem da conta escolhida em Minhas, e `library_open`, o painel do rascunho. `held_face` e `held_hue`
// desenham, na faixa do celular, a imagem que espera a casa.
const librarySignals = "library_tab: 'creatures', library_query: '', library_group: '', library_note: '', library_problem: '', " +
	"library_kept: '', library_kept_name: '', library_warning: '', library_borderless: false, library_height: 0.5, " +
	"piece_for: '', piece_for_name: '', piece_image: '', library_open: false, held_face: '', held_hue: ''"

// shelfGesture é um gesto da estante: mexe na conta de quem pede, e vale na mesa e no rascunho.
type shelfGesture = func(st Scene, r *http.Request, userID int64, signals ui.SignalPatch) error

// shelfRoutes são os gestos da estante numa superfície; `answer` é como ela responde.
func shelfRoutes(r chi.Router, base string, answer func(shelfGesture) http.HandlerFunc) {
	r.With(middleware.RequestSize(maxMapRequest)).Post(base, answer(keepsPicture))
	r.Post(base+"/{pictureId}/usos", answer(warnsAboutErasing))
	r.Post(base+"/{pictureId}/apagar", answer(erasesPicture))
	r.Post(base+"/{pictureId}/boneco", answer(standsPicture))
}

// LibraryRoutes são os gestos da estante na mesa; a página é do `SidePageRoutes`, e os do rascunho, do `DraftRoutes`.
func (s Scene) LibraryRoutes(r chi.Router) {
	shelfRoutes(r, sessionPattern+shelfPath, func(gesture shelfGesture) http.HandlerFunc {
		return s.gmCommand(func(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
			return nil, gesture(st, c.R, c.User, c.Signals)
		})
	})
}

// shelfPath é onde moram as imagens da conta, depois do endereço da sessão ou do lugar.
const shelfPath = "/" + string(pageLibrary) + "/imagens"

func keepsPicture(st Scene, r *http.Request, userID int64, signals ui.SignalPatch) error {
	signals.Text("library_note", "")
	var sent struct {
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
		return fmt.Errorf("a imagem não chegou inteira, envie de novo: %w", err)
	}
	_, err := st.keepsSentPicture(r.Context(), userID, sent.Name, sent.Picture)
	return err
}

// warnsAboutErasing é o primeiro toque do Apagar: diz o que se perde, e o segundo toque é que apaga.
func warnsAboutErasing(st Scene, r *http.Request, userID int64, signals ui.SignalPatch) error {
	where, err := st.shelf.WhereShown(r.Context(), userID, chi.URLParam(r, "pictureId"))
	if err != nil {
		return err
	}
	warning := "Ela sai da sua conta, e não dá para desfazer."
	if len(where) > 0 {
		warning = "Em uso em: " + strings.Join(where, "; ") + ". Apagar a tira de lá também, e não dá para desfazer."
	}
	signals.Text("library_warning", warning)
	return nil
}

// standsPicture põe em pé as peças que mostram a imagem, ou lhes devolve a borda.
func standsPicture(st Scene, r *http.Request, userID int64, _ ui.SignalPatch) error {
	var asked struct {
		Borderless bool    `json:"borderless"`
		Height     float64 `json:"height"`
	}
	if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
		return fmt.Errorf("a altura do boneco não chegou inteira: %w", err)
	}
	id := chi.URLParam(r, "pictureId")
	if err := st.refusesForeignPicture(r.Context(), userID, id); err != nil {
		return err
	}
	var height *float64
	if asked.Borderless {
		height = &asked.Height
	}
	return st.shelf.Stand(r.Context(), userID, id, height)
}

func erasesPicture(st Scene, r *http.Request, userID int64, signals ui.SignalPatch) error {
	id := chi.URLParam(r, "pictureId")
	if err := st.refusesForeignPicture(r.Context(), userID, id); err != nil {
		return err
	}
	if err := st.shelf.Erase(r.Context(), app.Caller{ID: userID}, id); err != nil {
		return err
	}
	signals.Text("library_warning", "").Text("library_kept", "")
	return nil
}

// libraryPiece é o que um item da Biblioteca carrega para o mapa, no clique e no arrasto.
type libraryPiece struct {
	Name  string `json:"name"`
	Look  string `json:"look"`
	Image string `json:"image"`
	// Borderless e Height são a borda e a altura da imagem da conta, para o diálogo abrir nelas.
	Borderless bool    `json:"borderless"`
	Height     float64 `json:"height"`
}

// libraryView é o que a Biblioteca oferece; as imagens da conta estão no tabuleiro (`BoardView.KeptPictures`), com quem as divide.
type libraryView struct {
	Shelves []libraryShelf
	Grounds []libraryGround
}

// libraryPanel é a Biblioteca desenhada para um tabuleiro: o da mesa ou o do rascunho.
type libraryPanel struct {
	libraryView
	Board BoardView
	// Pictures é o endereço das imagens da conta nesta superfície.
	Pictures string
	// Apart é a página à parte, onde não há mapa.
	Apart bool
}

func (v View) libraryPanel() libraryPanel {
	return libraryPanel{libraryView: v.Library, Board: v.Board, Pictures: v.SessionBase() + shelfPath, Apart: v.Page == pageLibrary}
}

// libraryShelf é uma aba de imagens prontas, libraryGroup, um grupo dela, e libraryItem, um item do grupo.
type libraryShelf struct {
	Tab, Label string
	Groups     []libraryGroup
}

type libraryGroup struct {
	library.Group
	Items []libraryItem
}

type libraryItem struct {
	Piece   libraryPiece
	Address string
	Pose    library.Pose
	Hue     int
}

// libraryGround é um chão, com o endereço da textura dele, vazio no que é só tinta.
type libraryGround struct {
	board.PlaceGround
	Address string
}

func libraryViewOf(asset func(file string) string) libraryView {
	inGroup := map[string][]libraryItem{}
	for _, collection := range library.Collections {
		for _, entry := range collection.Entries {
			look := "npc"
			if entry.Group.Kind == library.Object {
				look = "object"
			}
			inGroup[entry.Group.ID] = append(inGroup[entry.Group.ID], libraryItem{
				Piece:   libraryPiece{Name: entry.Name, Look: look, Image: readyMark + entry.ID},
				Address: asset(entry.Thumbnail()), Pose: entry.Pose, Hue: board.AppearanceOf(entry.Name).Hue,
			})
		}
	}
	creatures, objects := libraryShelf{Tab: "creatures", Label: "Criaturas"}, libraryShelf{Tab: "objects", Label: "Objetos"}
	for _, group := range library.Groups {
		shelf := &creatures
		if group.Kind == library.Object {
			shelf = &objects
		}
		shelf.Groups = append(shelf.Groups, libraryGroup{Group: group, Items: inGroup[group.ID]})
	}
	view := libraryView{Shelves: []libraryShelf{creatures, objects}}
	for _, ground := range board.PlaceGrounds {
		offered := libraryGround{PlaceGround: ground}
		if ground.Textured {
			offered.Address = asset(ground.Texture())
		}
		view.Grounds = append(view.Grounds, offered)
	}
	return view
}

// libraryFinds é o filtro de um item: o nome dele, sem acento e sem caixa, contém o que se busca.
func libraryFinds(name string) string {
	return fmt.Sprintf("%q.includes($library_query)", search.Fold(name))
}

// writesLibraryQuery dobra o que se digita como o `search.Fold` dobra o nome.
const writesLibraryQuery = `$library_query = evt.target.value.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().trim()`

// siftsShelf mostra da aba o grupo escolhido e o que tem o nome buscado, e marca a imagem da peça à espera. É um efeito por aba,
// e não uma expressão em cada item: são centenas, e o Datastar ligaria uma a uma na abertura da mesa.
const siftsShelf = "window.cena.siftLibrary(el, $library_query, $library_group, $piece_for !== '' ? $piece_image : '')"

// onLibraryTab é a condição de uma aba.
func onLibraryTab(tab string) string { return fmt.Sprintf("$library_tab === '%s'", tab) }

// armsThePiece deixa o item escolhido à espera da casa, que o clique seguinte no mapa diz. No desktop é a ferramenta de peça
// nova, com o cartão dela; no celular o cartão cobriria o mapa, e quem espera é o `HeldPieceTool`.
func armsThePiece(l libraryPanel) string {
	return fmt.Sprintf("$new_token_name = piece.name; $new_token_look = piece.look; $new_token_image = piece.image; "+
		"$new_token_image_name = piece.name; $new_token_hp = 0; $map_card = false; $tool = %s ? %q : %q; %s",
		onWideScreen, NewPieceTool, HeldPieceTool, uncoversTheMap(l))
}

const onWideScreen = "window.matchMedia('(min-width: 64rem)').matches"

// uncoversTheMap mostra, na tela estreita, o mapa que a Biblioteca cobre: fecha o painel do rascunho, e na mesa passa ao
// Tabuleiro. A página à parte não tem mapa.
func uncoversTheMap(l libraryPanel) string {
	switch {
	case l.Apart:
		return ""
	case l.Board.Draft:
		return onWideScreen + " || ($library_open = false)"
	default:
		return onThePhone + " && " + showsBarSurface(superficieDoTabuleiro)
	}
}

// picksFromLibrary é o clique num item, ouvido na grade inteira. Com uma peça à espera, a imagem é dela.
func picksFromLibrary(l libraryPanel, otherwise string) string {
	return fmt.Sprintf("const item = evt.target.closest('[data-library-piece]'); if (item) { "+
		"const piece = JSON.parse(item.dataset.libraryPiece); "+
		"const face = item.querySelector('span'); $held_face = item.querySelector('img').src; "+
		"$held_hue = face.dataset.pose === 'glyph' ? face.style.getPropertyValue('--matiz') : ''; "+
		"if ($piece_for !== '') { %s } else { %s } }", givesTheImage(l, "piece.image"), otherwise)
}

// givesTheImage manda a imagem à peça que a espera, encerra a escolha e volta ao mapa.
func givesTheImage(l libraryPanel, image string) string {
	return fmt.Sprintf("@post('%s' + $piece_for + '/imagem', {payload: {image: %s}}); $piece_for = ''; %s", l.Board.gesture("pecas/"), image, uncoversTheMap(l))
}

// takesFromShelf é o que o clique faz sem peça à espera: na mesa, liga a ferramenta; na página à parte não há mapa.
func takesFromShelf(l libraryPanel) string {
	if l.Apart {
		return "$library_note = 'Arraste até o mapa da mesa, que está na outra janela.'"
	}
	return armsThePiece(l)
}

const choosesKept = "$library_kept = piece.image.replace('" + pictureMark + "', ''); $library_kept_name = piece.name; $library_warning = ''; " +
	"$library_borderless = piece.borderless; $library_height = piece.height"

// keptAsPiece é a imagem da conta escolhida, na forma que o `armsThePiece` lê.
const keptAsPiece = "const piece = {name: $library_kept_name, look: 'npc', image: '" + pictureMark + "' + $library_kept}; "

// dollDialogID é o diálogo da borda e da altura de uma imagem da conta.
const dollDialogID = "library-doll"

// opensTheDoll põe no palco a imagem escolhida; quem abre o diálogo é o `command` do botão.
var opensTheDoll = fmt.Sprintf("window.cena.showDoll('%s', '%s' + $library_kept + '?largura=%d')", dollDialogID, routes.Pictures, pieceImageWidth)

func standsTheKept(l libraryPanel) string {
	return fmt.Sprintf("@post('%s/' + $library_kept + '/boneco', {payload: {borderless: $library_borderless, height: $library_height}})", l.Pictures)
}

func overTheKept(l libraryPanel, verb string) string {
	return fmt.Sprintf("@post('%s/' + $library_kept + '/%s', {payload: {}})", l.Pictures, verb)
}

// sendsToLibrary manda cada arquivo que a ilha leu, ou junta a razão de ele não servir. Os pedidos não se cancelam: são vários
// arquivos do mesmo campo.
func sendsToLibrary(l libraryPanel) string {
	return fmt.Sprintf("const read = evt.detail; if (read.starts) { $library_problem = '' } "+
		"if (read.refused) { $library_problem = ($library_problem + ' ' + read.note).trim(); $library_note = '' } else { $library_note = read.note } "+
		"read.picture && @post('%s', {requestCancellation: 'disabled', payload: {name: read.name, picture: read.picture}})", l.Pictures)
}

// putsKeptAsMap põe a imagem escolhida debaixo da grade e abre o cartão de encaixar.
func putsKeptAsMap(l libraryPanel) string {
	return fmt.Sprintf("@post('%s', {payload: {kept: $library_kept, from: %s}}); $map_card = true; $tool = ''; %s", l.Board.gesture("fundo"), mapCorner, uncoversTheMap(l))
}

// asksForTheSquare é o que a faixa pede com o mapa à vista.
const asksForTheSquare = "Toque na casa onde entra"

// putsHeldPiece põe na casa tocada o item que esperava, e a espera acaba: o toque seguinte volta a ser o do mapa. Como o
// item solto (`dropsPieceAttr`), ele é Médio e sem PV.
func putsHeldPiece(v BoardView) string {
	return fmt.Sprintf("@post('%s', {payload: {from: {x: %s, y: %s}, new_token_name: $new_token_name, "+
		"new_token_size: 'Médio', new_token_look: $new_token_look, new_token_image: $new_token_image}}); $tool = ''",
		v.gesture("pecas/nova"), clicouEmX, clicouEmY)
}

// dropsPieceAttr leva à rota o item que a ilha recebeu no mapa, como o `creatureDropAttr`. O item solto é Médio e sem PV: quem
// quer outros números usa a ferramenta de peça nova.
func dropsPieceAttr(v BoardView) string {
	return fmt.Sprintf("@post('%s', {payload: {from: evt.detail.square, new_token_name: evt.detail.piece.name, "+
		"new_token_size: 'Médio', new_token_look: evt.detail.piece.look, new_token_image: evt.detail.piece.image}})", v.gesture("pecas/nova"))
}

// chosenImage é a imagem que o mestre escolheu para a peça, escrita como os gestos a mandam.
func chosenImage(p boardToken) string {
	switch {
	case p.Chosen == nil:
		return ""
	case p.Chosen.PictureID != "":
		return pictureMark + p.Chosen.PictureID
	default:
		return readyMark + p.Chosen.ReadyID
	}
}

func awaitsImage(p boardToken) string {
	return fmt.Sprintf("$piece_for = %q; $piece_for_name = %q; $piece_image = %q", p.ID, p.Label, chosenImage(p))
}

// libraryPageSignals são a peça que a página abre esperando imagem (`?peca=`), do menu dela numa tela sem módulos.
func libraryPageSignals(v View, tokenID string) string {
	for _, token := range v.Board.Tokens {
		if token.ID == tokenID && token.TakesImage {
			return fmt.Sprintf("{piece_for: %q, piece_for_name: %q, piece_image: %q}", token.ID, token.Label, chosenImage(token))
		}
	}
	return "{}"
}

// pieceParam é o nome da peça na query da página.
const pieceParam = "peca"

// libraryAddressFor é a página da Biblioteca à espera da imagem da peça.
func libraryAddressFor(v BoardView, tokenID string) string {
	return fmt.Sprintf("%s/%s?%s=%s", routes.Session(v.CampaignID, v.SessionID), pageLibrary, pieceParam, tokenID)
}

// textureStyle é o fundo com a textura, e vazio sem ela. O endereço vai SEM aspas: o templ as escapa duas vezes no `style`, e o
// navegador descarta a imagem sem erro nenhum.
func textureStyle(address string) string {
	if address == "" {
		return ""
	}
	return "background-image: url(" + address + ")"
}

// changesTheGround troca o chão do tabuleiro que o mestre está olhando.
func changesTheGround(l libraryPanel, ground string) string {
	return fmt.Sprintf("@post('%s', {payload: {ground: '%s'}})", l.Board.gesture("chao"), ground)
}

func keptPiece(kept account.KeptPicture) libraryPiece {
	piece := libraryPiece{Name: kept.Name, Look: "npc", Image: pictureMark + kept.ID, Height: picture.MiddleDollHeight}
	if kept.DollHeight != nil {
		piece.Borderless, piece.Height = true, *kept.DollHeight
	}
	return piece
}

const texturesSource = "https://ambientcg.com"

func creditedNames(credit library.Credit) string { return strings.Join(credit.Names, ", ") }

func startsOnFirstShelf(tab string) ui.ShownStart {
	if tab == "creatures" {
		return ui.StartsShown
	}
	return ui.StartsHidden
}
