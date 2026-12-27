package sheet

import (
	"strings"

	"t20engine/domain/book"
)

// O QUE UM PODER SABE DA FICHA — duas leituras que a decisão de ativar precisa,
// e que a TELA também desenha.
//
// Elas moravam na cena e subiram com o gesto: a decisão de usar um
// poder e o botão que a mostra têm de concordar, e duas cópias concordariam só
// até alguém mexer numa.

// ClassPowerLevel é o nível que vale para este poder: o da CLASSE, e não o do
// personagem (T20 p40).
//
// Um bárbaro 5/ladino 5 tem a Fúria de um bárbaro de nível 5, e não a de um
// personagem de nível 10. A classe é reconhecida pelo pedaço do id
// (`class.barbaro.furia`), na forma de chave que os ids dos catálogos usam
// (`book.KeyOfName`) — e a dobra de acento por trás dela é a mesma da busca do
// livro, para não haver duas tabelas de acento no projeto. O poder treinado vale como no próximo nível (p277).
func ClassPowerLevel(dto CharacterDTO, activationID string) int {
	for _, class := range dto.Classes {
		if strings.Contains(activationID, "."+book.KeyOfName(class.ClassName)+".") {
			return dto.Training.ClassLevelOf(activationID, int(class.Level))
		}
	}
	return int(dto.Level)
}

// PowerMaxSteps é quantos degraus esta ficha pode pagar no poder: o nível da
// classe que o fornece e, no custo variável, o atributo que o verbete escreve
// (p224). Os três leitores — o gesto, o seletor e a postura — passam
// por aqui, para o teto que a tela mostra ser o que o servidor aceita.
//
//	PowerMaxSteps(dto, *book.ActivationOf("class.nobre.gritar-ordens", "")) // Car − 1, até nível − 1
func PowerMaxSteps(dto CharacterDTO, spec book.Activation) int {
	if spec.Scaling == nil {
		return 0
	}
	attributes := map[string]int{}
	if spec.Scaling.CapAttribute != "" {
		if computed, err := Compute(dto); err == nil {
			for key, attr := range computed.Attributes {
				attributes[key] = attr.Total
			}
		}
	}
	return book.MaxSteps(*spec.Scaling, ClassPowerLevel(dto, spec.ID), attributes)
}

// PowerUse é quanto um poder já foi usado nesta cena e neste dia.
type PowerUse struct{ Scene, Day int }

// PowerUses agrupa os usos gravados por poder.
func PowerUses(dto CharacterDTO) map[string]PowerUse {
	outside := map[string]PowerUse{}
	for _, u := range dto.PowerUses {
		account := outside[u.PowerID]
		if u.Scope == "scene" {
			account.Scene = int(u.Used)
		} else {
			account.Day = int(u.Used)
		}
		outside[u.PowerID] = account
	}
	return outside
}
