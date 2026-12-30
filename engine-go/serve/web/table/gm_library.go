package table

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"t20engine/app"
	"t20engine/domain/account"
	"t20engine/domain/board"
	"t20engine/domain/library"
	"t20engine/domain/live"
	"t20engine/domain/search"
	"t20engine/serve/web/routes"
	"t20engine/serve/web/ui"
)

// A BIBLIOTECA do mestre (ver GLOSSARY): as silhuetas que o app traz, os chãos do lugar e as imagens da conta dele. É módulo
// da mesa e página à parte. O que se escolhe nela vai para o mapa pelos gestos do tabuleiro (`piece_image.go`,
// `map_background.go`); aqui ficam os da própria estante, que são enviar e apagar.

// librarySignals nascem com a página. `piece_for` é a peça que espera uma imagem, e vazio é a Biblioteca de sempre;
// `library_kept` é a imagem da conta escolhida em Minhas.
const librarySignals = "library_tab: 'creatures', library_query: '', library_note: '', library_problem: '', " +
	"library_kept: '', library_kept_name: '', library_warning: '', " +
	"piece_for: '', piece_for_name: '', piece_image: ''"

// LibraryRoutes são os gestos da estante; a página é do `SidePageRoutes`.
func (s Scene) LibraryRoutes(r chi.Router) {
	base := sessionPattern + "/" + string(pageLibrary) + "/imagens"
	r.With(middleware.RequestSize(maxMapRequest)).Post(base, s.gmCommand(keepsPicture))
	r.Post(base+"/{pictureId}/usos", s.gmCommand(warnsAboutErasing))
	r.Post(base+"/{pictureId}/apagar", s.gmCommand(erasesPicture))
}

func keepsPicture(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
	c.Signals.Text("library_note", "")
	var sent struct {
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(c.R.Body).Decode(&sent); err != nil {
		return nil, fmt.Errorf("a imagem não chegou inteira, envie de novo: %w", err)
	}
	_, err := st.keepsSentPicture(c.R.Context(), c.User, sent.Name, sent.Picture)
	return nil, err
}

// warnsAboutErasing é o primeiro toque do Apagar: diz o que se perde, e o segundo toque é que apaga.
func warnsAboutErasing(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
	where, err := st.shelf.WhereShown(c.R.Context(), c.User, chi.URLParam(c.R, "pictureId"))
	if err != nil {
		return nil, err
	}
	warning := "Ela sai da sua conta, e não dá para desfazer."
	if len(where) > 0 {
		warning = "Em uso em: " + strings.Join(where, "; ") + ". Apagar a tira de lá também, e não dá para desfazer."
	}
	c.Signals.Text("library_warning", warning)
	return nil, nil
}

func erasesPicture(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
	id := chi.URLParam(c.R, "pictureId")
	if err := st.refusesForeignPicture(c.R.Context(), c.User, id); err != nil {
		return nil, err
	}
	if err := st.shelf.Erase(c.R.Context(), app.Caller{ID: c.User}, id); err != nil {
		return nil, err
	}
	c.Signals.Text("library_warning", "").Text("library_kept", "")
	return nil, nil
}

// libraryPiece é o que um item da Biblioteca carrega para o mapa, no clique e no arrasto.
type libraryPiece struct {
	Name  string `json:"name"`
	Look  string `json:"look"`
	Image string `json:"image"`
}

// libraryView é o que a Biblioteca oferece; as imagens da conta estão no tabuleiro (`BoardView.KeptMaps`), com quem as divide.
type libraryView struct {
	Shelves []libraryShelf
	Grounds []libraryGround
}

// libraryShelf é uma aba de silhuetas, e libraryItem, um item dela.
type libraryShelf struct {
	Tab, Label string
	Items      []libraryItem
}

type libraryItem struct {
	Piece   libraryPiece
	Address string
	Hue     int
}

// libraryGround é um chão, com o endereço da textura dele, vazio no que é só tinta.
type libraryGround struct {
	board.PlaceGround
	Address string
}

func libraryViewOf(asset func(file string) string) libraryView {
	creatures, objects := libraryShelf{Tab: "creatures", Label: "Criaturas"}, libraryShelf{Tab: "objects", Label: "Objetos"}
	for _, entry := range library.Entries {
		shelf, look := &creatures, "npc"
		if entry.Kind == library.Object {
			shelf, look = &objects, "object"
		}
		shelf.Items = append(shelf.Items, libraryItem{
			Piece:   libraryPiece{Name: entry.Name, Look: look, Image: silhouetteMark + entry.ID},
			Address: asset(entry.File()), Hue: board.AppearanceOf(entry.Name).Hue,
		})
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

// onLibraryTab é a condição de uma aba.
func onLibraryTab(tab string) string { return fmt.Sprintf("$library_tab === '%s'", tab) }

// armsThePiece liga a ferramenta de peça nova com o item escolhido: o clique seguinte no mapa diz a casa.
const armsThePiece = "$new_token_name = piece.name; $new_token_look = piece.look; $new_token_image = piece.image; " +
	"$new_token_image_name = piece.name; $new_token_hp = 0; $map_card = false; $tool = '" + NewPieceTool + "'"

// picksFromLibrary é o clique num item, ouvido na grade inteira. Com uma peça à espera, a imagem é dela.
func picksFromLibrary(v View, otherwise string) string {
	return fmt.Sprintf("const item = evt.target.closest('[data-library-piece]'); if (item) { "+
		"const piece = JSON.parse(item.dataset.libraryPiece); "+
		"if ($piece_for !== '') { %s } else { %s } }", givesTheImage(v, "piece.image"), otherwise)
}

// givesTheImage manda a imagem à peça que a espera e encerra a escolha.
func givesTheImage(v View, image string) string {
	return fmt.Sprintf("@post('%s/pecas/' + $piece_for + '/imagem', {payload: {image: %s}}); $piece_for = ''",
		tableBoardBase(v.CampaignID, v.SessionID), image)
}

// takesFromShelf é o que o clique faz sem peça à espera: na mesa, liga a ferramenta; na página à parte não há mapa.
func takesFromShelf(v View) string {
	if v.Page == pageLibrary {
		return "$library_note = 'Arraste até o mapa da mesa, que está na outra janela.'"
	}
	return armsThePiece
}

const choosesKept = "$library_kept = piece.image.replace('" + pictureMark + "', ''); $library_kept_name = piece.name; $library_warning = ''"

// keptAsPiece é a imagem da conta escolhida, na forma que o `armsThePiece` lê.
const keptAsPiece = "const piece = {name: $library_kept_name, look: 'npc', image: '" + pictureMark + "' + $library_kept}; "

func (v View) libraryPictures() string {
	return v.SessionBase() + "/" + string(pageLibrary) + "/imagens"
}

func overTheKept(v View, verb string) string {
	return fmt.Sprintf("@post('%s/' + $library_kept + '/%s', {payload: {}})", v.libraryPictures(), verb)
}

// sendsToLibrary manda cada arquivo que a ilha leu, ou junta a razão de ele não servir. Os pedidos não se cancelam: são vários
// arquivos do mesmo campo.
func sendsToLibrary(v View) string {
	return fmt.Sprintf("const read = evt.detail; if (read.starts) { $library_problem = '' } "+
		"if (read.refused) { $library_problem = ($library_problem + ' ' + read.note).trim(); $library_note = '' } else { $library_note = read.note } "+
		"read.picture && @post('%s', {requestCancellation: 'disabled', payload: {name: read.name, picture: read.picture}})", v.libraryPictures())
}

// putsKeptAsMap põe a imagem escolhida debaixo da grade e abre o cartão de encaixar.
func putsKeptAsMap(v View) string {
	return fmt.Sprintf("@post('%s/fundo', {payload: {kept: $library_kept, from: %s}}); $map_card = true; $tool = ''",
		tableBoardBase(v.CampaignID, v.SessionID), mapCorner)
}

// dropsPieceAttr leva à rota o item que a ilha recebeu no mapa, como o `creatureDropAttr`. O item solto é Médio e sem PV: quem
// quer outros números usa a ferramenta de peça nova.
func dropsPieceAttr(v View) string {
	return fmt.Sprintf("@post('%s/pecas/nova', {payload: {from: evt.detail.square, new_token_name: evt.detail.piece.name, "+
		"new_token_size: 'Médio', new_token_look: evt.detail.piece.look, new_token_image: evt.detail.piece.image}})",
		tableBoardBase(v.CampaignID, v.SessionID))
}

// chosenImage é a imagem que o mestre escolheu para a peça, escrita como os gestos a mandam.
func chosenImage(p boardToken) string {
	switch {
	case p.Chosen == nil:
		return ""
	case p.Chosen.PictureID != "":
		return pictureMark + p.Chosen.PictureID
	default:
		return silhouetteMark + p.Chosen.SilhouetteID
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
func changesTheGround(v View, ground string) string {
	return fmt.Sprintf("@post('%s/chao', {payload: {ground: '%s'}})", tableBoardBase(v.CampaignID, v.SessionID), ground)
}

func keptPiece(kept account.KeptPicture) libraryPiece {
	return libraryPiece{Name: kept.Name, Look: "npc", Image: pictureMark + kept.ID}
}

// Os endereços dos créditos.
const (
	silhouettesSource  = "https://game-icons.net"
	silhouettesLicence = "https://creativecommons.org/licenses/by/3.0/"
	texturesSource     = "https://ambientcg.com"
)

func creditedNames(credit library.Credit) string { return strings.Join(credit.Names, ", ") }

func startsOnFirstShelf(tab string) ui.ShownStart {
	if tab == "creatures" {
		return ui.StartsShown
	}
	return ui.StartsHidden
}
