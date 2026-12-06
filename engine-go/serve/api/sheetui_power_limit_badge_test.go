package api

import (
	"strings"
	"testing"
)

// A LINHA DO PODER DIZ O LIMITE DE USOS. O Brado Assustador se usa uma vez por cena (p41): a ficha cobra esse
// limite, e a linha diz quanto já foi usado. O Frenesi se usa uma vez por rodada (p42): quem conta rodadas é a
// mesa, e a linha só escreve o crachá.
func TestThePowerLineSaysHowOftenItCanBeUsed(t *testing.T) {
	f, id := barbaro(t, 5)
	choiceCom(t, f, id, `["class.barbaro.brado-assustador","class.barbaro.frenesi"]`, `[]`)

	screen := sheetTab(t, f, id, "abilities")
	for _, written := range []string{"usado 0/1 cena", "1/rodada"} {
		if !strings.Contains(screen, written) {
			t.Errorf("a aba de habilidades não diz %q nos poderes do bárbaro", written)
		}
	}
}
