// Package pictures guarda e lê os bytes das imagens enviadas. De quem é cada uma é de quem a usa: a ficha guarda o id da
// imagem do personagem.
package pictures

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"t20engine/app"
	"t20engine/domain/picture"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// Keep guarda a imagem na transação de `q`, a do comando que passa a usá-la. A que já existe é a mesma, e fica.
func Keep(ctx context.Context, q *sqlcgen.Queries, kept picture.Picture) error {
	err := q.InsertPicture(ctx, sqlcgen.InsertPictureParams{ID: kept.ID, Mediatype: kept.MediaType, Content: kept.Content})
	if err != nil {
		return fmt.Errorf("guardar a imagem %s: %w", kept.ID, err)
	}
	return nil
}

// DropUnused apaga as imagens que nenhuma ficha mostra, na transação do comando que trocou uma. Os fatos antigos continuam
// citando o id delas, e nada os lê para mostrar imagem.
func DropUnused(ctx context.Context, q *sqlcgen.Queries) error {
	if err := q.DeletePicturesNobodyShows(ctx); err != nil {
		return fmt.Errorf("apagar as imagens que ninguém mostra: %w", err)
	}
	return nil
}

// Reads são as leituras das imagens.
type Reads struct {
	gestureTx journal.GestureTx
}

func NewReads(gestureTx journal.GestureTx) Reads { return Reads{gestureTx: gestureTx} }

// Picture é a imagem pelo id, e `app.ErrNotFound` a que não existe.
func (r Reads) Picture(ctx context.Context, id string) (picture.Picture, error) {
	row, err := r.gestureTx.Queries(ctx).GetPicture(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return picture.Picture{}, fmt.Errorf("a imagem %q não existe: %w", id, app.ErrNotFound)
	}
	if err != nil {
		return picture.Picture{}, fmt.Errorf("ler a imagem %q: %w", id, err)
	}
	return picture.Picture{ID: row.ID, MediaType: row.Mediatype, Content: row.Content}, nil
}
