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
	return err
}
