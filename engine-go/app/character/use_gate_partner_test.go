package character

import (
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
)

// A ficha que não chega ao motor não tem como saber se há parceiro a chamar, e a recusa diz isso: pedir o tipo do
// parceiro mandaria o jogador escolher uma coisa que ele talvez já escolheu.
func TestThePartnerCallWithoutTheWorldSaysSo(t *testing.T) {
	spec := book.ActivationOf("class.cavaleiro.autoridade-feudal", "")
	if spec == nil {
		t.Fatal("a Autoridade Feudal do cavaleiro não está no registro de ativações")
	}
	refusal := UseGateOf(sheet.CharacterDTO{}).partnerCallRefusal(*spec)
	if !strings.Contains(refusal, "motor") || strings.Contains(refusal, "tipo do parceiro") {
		t.Errorf("a ficha sem o mundo dela recusou %q; want a recusa que diz que ela não chegou ao motor", refusal)
	}
}
