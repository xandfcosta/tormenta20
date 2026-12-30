package table

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"t20engine/domain/account"
	"t20engine/domain/board"
	"t20engine/domain/engine"
	"t20engine/domain/picture"
	"t20engine/serve/web/routes"
)

// O MAPA DE FUNDO na mesa e no rascunho (ver GLOSSARY). Quem lê o arquivo e o reduz é o navegador (`lib/picture-upload.ts`);
// a imagem vai para a conta do mestre, e o tabuleiro cita o id dela.

// mapView é o mapa pronto para desenhar.
type mapView struct {
	// Address é a original, e Versions, o `srcset`: o navegador baixa a menor que ainda fica nítida na largura mostrada.
	Address  string
	Versions string
	board.MapFit
}

func mapViewOf(background *board.MapBackground) *mapView {
	if background == nil {
		return nil
	}
	versions := make([]string, 0, len(picture.VersionWidths)+1)
	for _, width := range picture.VersionWidths {
		versions = append(versions, fmt.Sprintf("%s %dw", routes.PictureVersion(background.PictureID, width), width))
	}
	original := routes.Picture(background.PictureID)
	versions = append(versions, fmt.Sprintf("%s %dw", original, picture.MaxSide))
	return &mapView{Address: original, Versions: strings.Join(versions, ", "), MapFit: background.MapFit}
}

// shownWidth é a largura do mapa ao abrir, para o navegador escolher a versão antes de os sinais ligarem.
func (m mapView) shownWidth() string { return fmt.Sprintf("%.0fpx", m.Width*DefaultSquare) }

// showTexture põe no tabuleiro o endereço da textura do chão dele.
func (v *BoardView) showTexture(asset func(file string) string) {
	if file := board.GroundNamed(v.Chao).Texture(); file != "" {
		v.Texture = asset(file)
	}
}

// maxMapRequest é o teto do corpo do pedido: a imagem no teto, em base64, com folga para o resto.
const maxMapRequest = 2 * picture.MaxMapBytes

// MapBackgroundRoutes são os gestos do mapa na mesa. Os do rascunho estão no `DraftRoutes`.
func (s Scene) MapBackgroundRoutes(r chi.Router) {
	base := sessionPattern + "/tabuleiro/fundo"
	r.With(middleware.RequestSize(maxMapRequest)).Post(base, s.gmBoardCommand(putsTheMap))
	r.Post(base+"/ajustar", s.gmBoardCommand(fitsTheMap))
	r.Post(base+"/tirar", s.gmBoardCommand(removesTheMap))
}

// mapRequest é o pedido de pôr um mapa: ou a imagem enviada agora (`picture`, com o nome do arquivo), ou uma que já está na
// conta (`kept`). `from` é a casa do canto superior esquerdo.
type mapRequest struct {
	Name    string             `json:"name"`
	Picture string             `json:"picture"`
	Kept    string             `json:"kept"`
	From    struct{ X, Y int } `json:"from"`
}

// askedMap é a imagem que o pedido traz e onde pô-la. A enviada agora entra na conta aqui.
func (s Scene) askedMap(r *http.Request, userID int64) (pictureID string, corner engine.Square, err error) {
	var asked mapRequest
	if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
		return "", engine.Square{}, fmt.Errorf("o mapa não chegou inteiro, envie de novo: %w", err)
	}
	corner = engine.Square{X: asked.From.X, Y: asked.From.Y}
	if asked.Kept != "" {
		return asked.Kept, corner, s.refusesForeignPicture(r.Context(), userID, asked.Kept)
	}
	pictureID, err = s.keepsSentPicture(r.Context(), userID, asked.Name, asked.Picture)
	return pictureID, corner, err
}

// keepsSentPicture põe na conta a imagem que a ilha escreveu no pedido, e devolve o id dela. A recusa diz qual arquivo é.
func (s Scene) keepsSentPicture(ctx context.Context, userID int64, name, written string) (string, error) {
	content, err := picture.Decode(written)
	if err != nil {
		return "", fmt.Errorf("“%s”: %w", name, err)
	}
	id, err := s.accounts.KeepPicture(ctx, userID, name, content)
	if err != nil {
		return "", fmt.Errorf("“%s”: %w", name, err)
	}
	return id, nil
}

func askedFit(r *http.Request) (board.MapFit, error) {
	var fit board.MapFit
	if err := json.NewDecoder(r.Body).Decode(&fit); err != nil {
		return fit, fmt.Errorf("não entendi o encaixe do mapa: %w", err)
	}
	return fit, nil
}

func putsTheMap(st Scene, c commandCtx) (*board.BoardState, error) {
	pictureID, corner, err := st.askedMap(c.R, c.User)
	if err != nil {
		return nil, err
	}
	return st.deps.Boards().PutMapBackground(c.R.Context(), c.SessionID, c.BoardID, pictureID, corner)
}

func fitsTheMap(st Scene, c commandCtx) (*board.BoardState, error) {
	fit, err := askedFit(c.R)
	if err != nil {
		return nil, err
	}
	return st.deps.Boards().FitMapBackground(c.R.Context(), c.SessionID, c.BoardID, fit)
}

func removesTheMap(st Scene, c commandCtx) (*board.BoardState, error) {
	return st.deps.Boards().RemoveMapBackground(c.R.Context(), c.SessionID, c.BoardID)
}

func draftPutsTheMap(st Scene, c draftCtx, b *board.BoardState) error {
	pictureID, corner, err := st.askedMap(c.R, c.Who.ID)
	if err != nil {
		return err
	}
	board.PutMapBackground(b, pictureID, corner.X, corner.Y)
	return nil
}

func draftFitsTheMap(_ Scene, c draftCtx, b *board.BoardState) error {
	fit, err := askedFit(c.R)
	if err != nil {
		return err
	}
	return board.FitMapBackground(b, fit)
}

func draftRemovesTheMap(_ Scene, _ draftCtx, b *board.BoardState) error {
	board.RemoveMapBackground(b)
	return nil
}

// keptPictures são as imagens da conta do mestre, para o cartão oferecê-las. A leitura que falha deixa o cartão só com o envio,
// em vez de derrubar a Mesa.
func (s Scene) keptPictures(ctx context.Context, userID int64) []account.KeptPicture {
	kept, err := s.accountReads.Pictures(ctx, userID)
	if err != nil {
		log.Printf("mesa: ler as imagens da conta %d falhou (%v)", userID, err)
	}
	return kept
}
