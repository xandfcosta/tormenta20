package table

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"t20engine/domain/board"
	"t20engine/domain/library"
)

// A IMAGEM DE UMA PEÇA e o CHÃO do lugar, escolhidos na Biblioteca. O rascunho põe peça com imagem pela rota dele de peça nova
// (`tokenFromLooseDraft`).

// A imagem viaja num texto só, com a origem na frente: a silhueta do app ou a imagem da conta.
const (
	silhouetteMark = "silhouette:"
	pictureMark    = "picture:"
)

// askedTokenImage lê a imagem pedida, e nil quando o texto é vazio. A imagem da conta tem de ser de quem pede: o id vem do
// cliente.
//
//	image, err := s.askedTokenImage(ctx, gm, "silhouette:goblin")
func (s Scene) askedTokenImage(ctx context.Context, userID int64, asked string) (*board.TokenImage, error) {
	if asked == "" {
		return nil, nil
	}
	if id, ok := strings.CutPrefix(asked, silhouetteMark); ok && library.Find(id) != nil {
		return &board.TokenImage{SilhouetteID: id}, nil
	}
	id, ok := strings.CutPrefix(asked, pictureMark)
	if !ok {
		return nil, fmt.Errorf("a imagem %q não está na biblioteca", asked)
	}
	if err := s.refusesForeignPicture(ctx, userID, id); err != nil {
		return nil, err
	}
	return &board.TokenImage{PictureID: id}, nil
}

// refusesForeignPicture recusa a imagem que não é da conta.
func (s Scene) refusesForeignPicture(ctx context.Context, userID int64, pictureID string) error {
	mine, err := s.accountReads.KeepsPicture(ctx, userID, pictureID)
	if err == nil && !mine {
		return errors.New("esta imagem não está na sua conta: envie o arquivo")
	}
	return err
}

func choosesTokenImage(st Scene, c commandCtx) (*board.BoardState, error) {
	c.R.Body = http.MaxBytesReader(nil, c.R.Body, 1<<20)
	var asked struct {
		Image string `json:"image"`
	}
	if err := datastar.ReadSignals(c.R, &asked); err != nil {
		return nil, fmt.Errorf("não entendi a imagem da peça: %w", err)
	}
	image, err := st.askedTokenImage(c.R.Context(), c.User, asked.Image)
	if err != nil {
		return nil, err
	}
	return st.deps.Boards().ChooseTokenImage(c.R.Context(), c.SessionID, c.BoardID, chi.URLParam(c.R, "tokenId"), image)
}

func changesGround(st Scene, c commandCtx) (*board.BoardState, error) {
	c.R.Body = http.MaxBytesReader(nil, c.R.Body, 1<<20)
	var asked struct {
		Ground string `json:"ground"`
	}
	if err := datastar.ReadSignals(c.R, &asked); err != nil {
		return nil, fmt.Errorf("não entendi o chão: %w", err)
	}
	return st.deps.Boards().ChangeGround(c.R.Context(), c.SessionID, c.BoardID, asked.Ground)
}
