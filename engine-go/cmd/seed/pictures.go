package main

import (
	"context"
	"embed"
	"fmt"
)

// seedPictures são as imagens dos personagens da semente. Elas são desenho deste projeto: o repositório é público, e só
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
