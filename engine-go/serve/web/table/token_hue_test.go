package table

import (
	"testing"

	"t20engine/domain/board"
	"t20engine/serve/web/ui"
)

// A PEÇA E O RETRATO DO HERÓI TÊM A MESMA COR. A conta do matiz está em dois lugares, porque o domínio não importa o
// kit da tela: mudar uma só daria duas cores ao mesmo personagem.
func TestTheTokenHueIsTheHeroPortraits(t *testing.T) {
	// "Ácido" separa quem percorre letras de quem percorre bytes.
	for _, name := range []string{"Thorvald", "Arwen", "Ácido", "Sombra da Noite"} {
		if token, portrait := board.AppearanceOf(name).Hue, ui.NameHue(name); token != portrait {
			t.Errorf("%s: a peça tem o matiz %d e o retrato %d; a conta é a mesma nos dois", name, token, portrait)
		}
	}
}
