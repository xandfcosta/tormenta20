package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"

	"t20engine/domain/board"
)

// seedPictures são as imagens da semente, as dos personagens e a do mapa da ponte. Elas são desenho deste projeto: o repositório é público, e só
// entra nele imagem que se possa redistribuir.
//
//go:embed pictures
var seedPictures embed.FS

// showSeedPicture põe no personagem a imagem que o elenco pede; vazio, ele fica com o monograma.
func showSeedPicture(ctx context.Context, square casaDaSeed, id int64, file string) error {
	if file == "" {
		return nil
	}
	content, err := seedPictures.ReadFile("pictures/" + file)
	if err != nil {
		return fmt.Errorf("a imagem do personagem %d: %w", id, err)
	}
	return square.SetPicture(ctx, id, content)
}

// seedDoll é um boneco da semente: o arquivo, e a posição na faixa de altura do tamanho.
type seedDoll struct {
	File   string  `json:"file"`
	Height float64 `json:"height"`
}

// standSeedDoll põe em pé a peça do personagem; sem boneco, ela mostra a imagem da ficha.
func standSeedDoll(ctx context.Context, square casaDaSeed, id int64, doll *seedDoll) error {
	if doll == nil {
		return nil
	}
	content, err := seedPictures.ReadFile("pictures/" + doll.File)
	if err != nil {
		return fmt.Errorf("o boneco do personagem %d: %w", id, err)
	}
	return square.SetPiecePicture(ctx, id, content, &doll.Height)
}

// seedBridgeMap põe o mapa de fundo na Ponte de Vectora, encaixado: a ponte da imagem cai entre os dois terrenos difíceis da
// cena.
func seedBridgeMap(ctx context.Context, square casaDaSeed, database *sql.DB) error {
	content, err := seedPictures.ReadFile("pictures/ponte.webp")
	if err != nil {
		return err
	}
	gm, err := userID(database, "mestre@t20.local")
	if err != nil {
		return err
	}
	pictureID, err := square.KeepPicture(ctx, gm, "ponte.webp", content)
	if err != nil {
		return err
	}
	background, err := json.Marshal(board.MapBackground{PictureID: pictureID, MapFit: board.MapFit{X: -7, Y: -5, Width: 18, Lines: 40}})
	if err != nil {
		return err
	}
	_, err = database.ExecContext(ctx,
		`UPDATE campaign_places SET state = json_set(state, '$.background', json(?)) WHERE name = 'Ponte de Vectora'`, string(background))
	if err != nil {
		return err
	}
	return standSeedRobber(ctx, square, database, gm)
}

// standSeedRobber põe em pé o salteador da ponte, com uma imagem da conta do mestre: um boneco baixo, ao lado do alto.
func standSeedRobber(ctx context.Context, square casaDaSeed, database *sql.DB, gm int64) error {
	content, err := seedPictures.ReadFile("pictures/anao.webp")
	if err != nil {
		return err
	}
	pictureID, err := square.KeepPicture(ctx, gm, "anao.webp", content)
	if err != nil {
		return err
	}
	if err := square.StandPicture(ctx, gm, pictureID, 0.1); err != nil {
		return err
	}
	_, err = database.ExecContext(ctx,
		`UPDATE campaign_places SET state = json_set(state, '$.tokens[0].image', json_object('pictureId', ?)) WHERE name = 'Ponte de Vectora'`, pictureID)
	return err
}
