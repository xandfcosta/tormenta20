package accounts

import (
	"context"
	"fmt"

	"t20engine/app/pictures"
	"t20engine/domain/account"
	"t20engine/domain/picture"
	"t20engine/infra/db/sqlcgen"
)

// AS IMAGENS DA CONTA: as que o mestre enviou, e que valem em todas as campanhas dele (ADR 0021).

// KeepPicture guarda a imagem na conta, com o nome do arquivo, e devolve o id dela.
//
//	id, err := commands.KeepPicture(ctx, gm, "moinho.png", uploaded)
func (c Commands) KeepPicture(ctx context.Context, userID int64, file string, content []byte) (string, error) {
	kept, err := pictures.Accept(content, picture.MaxMapBytes)
	if err != nil {
		return "", err
	}
	err = c.gestureTx.Do(ctx, "guardar a imagem na conta", func(ctx context.Context) error {
		q := c.gestureTx.Queries(ctx)
		if err := pictures.Keep(ctx, q, kept); err != nil {
			return err
		}
		if err := q.KeepAccountPicture(ctx, sqlcgen.KeepAccountPictureParams{Userid: userID, Pictureid: kept.ID, Name: account.PictureName(file)}); err != nil {
			return fmt.Errorf("guardar a imagem %s na conta %d: %w", kept.ID, userID, err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	c.pictureKept()
	return kept.ID, nil
}

// StandPicture põe em pé, sem borda, toda peça que mostra a imagem da conta, na altura `height`; nula, a borda volta. Quem avisa as
// mesas é o `library.Shelf`.
func (c Commands) StandPicture(ctx context.Context, userID int64, pictureID string, height *float64) error {
	if err := picture.CheckDollHeight(height); err != nil {
		return err
	}
	return c.gestureTx.Do(ctx, "pôr em pé a imagem da conta", func(ctx context.Context) error {
		q := c.gestureTx.Queries(ctx)
		var err error
		if height == nil {
			err = q.BorderAccountPicture(ctx, sqlcgen.BorderAccountPictureParams{Userid: userID, Pictureid: pictureID})
		} else {
			err = q.StandAccountPicture(ctx, sqlcgen.StandAccountPictureParams{Userid: userID, Pictureid: pictureID, Height: *height})
		}
		if err != nil {
			return fmt.Errorf("guardar o boneco da imagem %q na conta %d: %w", pictureID, userID, err)
		}
		return nil
	})
}

// ForgetPicture tira a imagem da conta, e os bytes dela saem quando ninguém mais a mostra. Quem limpa os tabuleiros e os
// lugares antes é o `library.Shelf`.
func (c Commands) ForgetPicture(ctx context.Context, userID int64, pictureID string) error {
	return c.gestureTx.Do(ctx, "apagar a imagem da conta", func(ctx context.Context) error {
		q := c.gestureTx.Queries(ctx)
		if err := q.ForgetAccountPicture(ctx, sqlcgen.ForgetAccountPictureParams{Userid: userID, Pictureid: pictureID}); err != nil {
			return fmt.Errorf("apagar a imagem %q da conta %d: %w", pictureID, userID, err)
		}
		return pictures.DropUnused(ctx, q)
	})
}

// Pictures são as imagens da conta, da última enviada para a primeira.
func (r Reads) Pictures(ctx context.Context, userID int64) ([]account.KeptPicture, error) {
	rows, err := r.gestureTx.Queries(ctx).ListAccountPictures(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("ler as imagens da conta %d: %w", userID, err)
	}
	kept := make([]account.KeptPicture, 0, len(rows))
	for _, row := range rows {
		picture := account.KeptPicture{ID: row.Pictureid, Name: row.Name}
		if row.Height.Valid {
			picture.DollHeight = &row.Height.Float64
		}
		kept = append(kept, picture)
	}
	return kept, nil
}

// DollsOfCampaign são os bonecos de quem mestra a campanha: a altura de cada imagem dele que fica em pé, pelo id.
func (r Reads) DollsOfCampaign(ctx context.Context, campaignID int64) (map[string]float64, error) {
	rows, err := r.gestureTx.Queries(ctx).ListDollsOfCampaign(ctx, campaignID)
	if err != nil {
		return nil, fmt.Errorf("ler os bonecos da campanha %d: %w", campaignID, err)
	}
	heights := make(map[string]float64, len(rows))
	for _, row := range rows {
		heights[row.Pictureid] = row.Height
	}
	return heights, nil
}

// KeepsPicture diz se a imagem é da conta: o id vem do cliente, e o de outra não se usa.
func (r Reads) KeepsPicture(ctx context.Context, userID int64, pictureID string) (bool, error) {
	kept, err := r.gestureTx.Queries(ctx).AccountKeepsPicture(ctx, sqlcgen.AccountKeepsPictureParams{Userid: userID, Pictureid: pictureID})
	if err != nil {
		return false, fmt.Errorf("procurar a imagem %q na conta %d: %w", pictureID, userID, err)
	}
	return kept, nil
}
