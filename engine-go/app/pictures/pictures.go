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
	"t20engine/infra/imaging"
	"t20engine/infra/journal"
)

// Accept confere a imagem recebida e a devolve em WebP, com o id que ela terá. A que já veio em WebP fica como está: o
// navegador que sabe escrevê-lo já mandou o que se guarda, e escrever de novo só tiraria nitidez.
//
//	map, err := pictures.Accept(uploaded, picture.MaxMapBytes)
func Accept(content []byte, ceiling int) (picture.Picture, error) {
	received, err := picture.Check(content, ceiling)
	if err != nil {
		return picture.Picture{}, err
	}
	width, height, err := imaging.Size(content)
	if err != nil {
		return picture.Picture{}, picture.ErrNotAPicture
	}
	if max(width, height) > picture.MaxSide {
		return picture.Picture{}, fmt.Errorf("a imagem tem %d por %d pontos, e o máximo são %d de lado", width, height, picture.MaxSide)
	}
	if received.MediaType == picture.WebP {
		return received, nil
	}
	opened, err := imaging.Open(content)
	if err != nil {
		return picture.Picture{}, picture.ErrNotAPicture
	}
	converted, err := imaging.WebP(opened)
	if err != nil {
		return picture.Picture{}, err
	}
	return picture.Check(converted, ceiling)
}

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

// Version é a imagem na largura pedida, e `app.ErrNotFound` a que não existe: ou ela é maior que a original, ou ainda não
// foi feita.
func (r Reads) Version(ctx context.Context, id string, width int) ([]byte, error) {
	content, err := r.gestureTx.Queries(ctx).GetPictureVersion(ctx, sqlcgen.GetPictureVersionParams{Pictureid: id, Width: int64(width)})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("a imagem %q não tem versão de %d pontos: %w", id, width, app.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("ler a versão de %d pontos da imagem %q: %w", width, id, err)
	}
	return content, nil
}
