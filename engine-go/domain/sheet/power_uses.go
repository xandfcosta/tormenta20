package sheet

import "t20engine/domain/book"

// O QUE UM PODER SABE DA FICHA — duas leituras que a decisão de ativar precisa,
// e que a TELA também desenha.
//
// Elas moravam na cena e subiram com o gesto: a decisão de usar um
// poder e o botão que a mostra têm de concordar, e duas cópias concordariam só
// até alguém mexer numa.

// PowerLevel é o nível que vale para o poder `id`: o da CLASSE dele no poder de classe, e o do personagem em qualquer
// outro (p224 e p226). O poder treinado vale como no próximo nível (p277).
//
// Toda conta que olha o nível por causa de um poder pergunta aqui. O `dto.Level` direto acerta a ficha de uma classe só, e
// dá ao Bárbaro 5/Guerreiro 5 o teto de um bárbaro de nível 10.
//
//	PowerLevel(dto, "class.barbaro.furia") // 5, no Bárbaro 5/Guerreiro 5
func PowerLevel(dto CharacterDTO, id string) int {
	if level, ofClass := levelInClassOf(dto, id); ofClass {
		return level
	}
	return int(dto.Level)
}

// levelInClassOf é o nível na classe do poder `id`, e se ele é de uma classe da ficha.
func levelInClassOf(dto CharacterDTO, id string) (int, bool) {
	for _, class := range dto.Classes {
		if book.IsPowerOfClass(id, class.ClassName) {
			return dto.Training.ClassLevelOf(id, int(class.Level)), true
		}
	}
	return 0, false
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
	return book.MaxSteps(*spec.Scaling, PowerLevel(dto, spec.ID), attributes)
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
