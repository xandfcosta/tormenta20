package board

import "fmt"

// TokenImage é a imagem escolhida para uma peça (ver GLOSSARY): uma imagem pronta da biblioteca ou uma da conta do
// mestre, e nunca as duas.
type TokenImage struct {
	// ReadyID é gravado como `silhouetteId`, o nome que os tabuleiros e os fatos guardados já têm.
	ReadyID   string `json:"silhouetteId,omitempty"`
	PictureID string `json:"pictureId,omitempty"`
}

// IsCharacter diz que a peça é de um personagem, pela ficha ligada ou pela espécie da peça.
func (t BoardToken) IsCharacter() bool { return t.CharacterID != nil || t.Kind == "character" }

// ChooseTokenImage dá à peça a imagem escolhida; nil volta à que lhe cabe sem escolha.
//
// A peça de PERSONAGEM é recusada: ela mostra a imagem da ficha, que é do jogador, e uma escolha do mestre aqui a esconderia.
func ChooseTokenImage(b *BoardState, tokenID string, image *TokenImage) error {
	token := FindToken(b, tokenID)
	if token == nil {
		return fmt.Errorf("peça %q não está no tabuleiro", tokenID)
	}
	if token.IsCharacter() {
		return fmt.Errorf("%s mostra a imagem da ficha: quem a troca é o dono do personagem", token.Label)
	}
	token.Image = image
	b.Version++
	return nil
}

// ShowsPicture diz se o tabuleiro mostra a imagem da conta `pictureID`, de fundo ou numa peça.
func ShowsPicture(b *BoardState, pictureID string) bool {
	if b.Background != nil && b.Background.PictureID == pictureID {
		return true
	}
	for _, token := range b.Tokens {
		if token.Image != nil && token.Image.PictureID == pictureID {
			return true
		}
	}
	return false
}

// DropPicture tira a imagem da conta de todo lugar em que o tabuleiro a mostra: o fundo volta ao chão, e a peça, à imagem
// que lhe cabe.
func DropPicture(b *BoardState, pictureID string) {
	if !ShowsPicture(b, pictureID) {
		return
	}
	if b.Background != nil && b.Background.PictureID == pictureID {
		b.Background = nil
	}
	for i := range b.Tokens {
		if image := b.Tokens[i].Image; image != nil && image.PictureID == pictureID {
			b.Tokens[i].Image = nil
		}
	}
	b.Version++
}
