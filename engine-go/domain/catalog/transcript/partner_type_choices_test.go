package transcript

import (
	"reflect"
	"testing"
)

// A lista dos tipos de parceiro mora COPIADA em cada poder que a oferece, porque o transcript é o que o emissor
// escreve a partir dos valores (`TestTheTranscriptIsInCanonicalForm`), e uma variável compartilhada voltaria a ser
// literal. O risco da cópia é uma divergir em silêncio; por isso toda escolha rotulada "Tipo de parceiro" é presa à do
// poder geral Parceiro (p260), que é a lista do livro. As listas que diferem de propósito — a espécie da montaria, o
// autômato, o companheiro animal — têm rótulo próprio e ficam de fora.
func TestEveryPartnerTypeChoiceOffersTheTypesOfTheParceiroPower(t *testing.T) {
	const label = "Tipo de parceiro"
	var reference *PowerChoice
	for _, p := range GeneralPowers {
		if p.ID == "parceiro-poder" {
			reference = p.Choice
		}
	}
	if reference == nil || reference.Label != label {
		t.Fatalf("o poder geral Parceiro não escolhe %q, e a referência sumiu", label)
	}
	checked := 0
	check := func(id string, choice *PowerChoice) {
		if choice == nil || choice.Label != label {
			return
		}
		checked++
		if !reflect.DeepEqual(choice.Options, reference.Options) {
			t.Errorf("%s oferece outros tipos de parceiro que o poder geral Parceiro (p260): copie a lista dele, ou dê "+
				"outro rótulo à escolha se a diferença é do livro", id)
		}
	}
	for _, p := range ClassPowers {
		check(p.ID, p.Choice)
	}
	for _, p := range GrantedPowers {
		check(p.ID, p.Choice)
	}
	if checked == 0 {
		t.Fatal("nenhum poder de classe ou concedido escolhe o tipo de parceiro: o guarda deixou de ver o catálogo")
	}
}
