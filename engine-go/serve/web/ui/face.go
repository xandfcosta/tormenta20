package ui

import "t20engine/serve/web/routes"

// CharacterFace é o rosto de um personagem numa tela: a imagem dele, ou as iniciais sobre a cor do nome.
type CharacterFace struct {
	Initials string
	// Gradient é o fundo, derivado do nome como a capa da campanha (`NameGradient`).
	Gradient string
	// Picture é o endereço da imagem, vazio com o monograma.
	Picture string
	// Glyph diz que ela é uma silhueta: cabe inteira, sobre a cor, em vez de cobrir a moldura.
	Glyph bool
	// Doll diz que ela é um boneco de corpo inteiro: a moldura mostra o alto dele, onde está o rosto.
	Doll bool
}

// FaceOf é o rosto de `name`, com a imagem `pictureID` quando ele tem uma.
//
//	ui.FaceOf("Druida Primal", "9f86d0…")
func FaceOf(name, pictureID string) CharacterFace {
	return CharacterFace{Initials: Monogram(name), Gradient: NameGradient(name), Picture: routes.Picture(pictureID)}
}

// Backdrop é o `style` da moldura que mostra a cor do nome atrás do rosto.
func (f CharacterFace) Backdrop() string { return "background: " + f.Gradient }
