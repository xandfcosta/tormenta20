package campaigns

import (
	"t20engine/domain/refusal"
)

// newView é o formulário da folha em branco (ALE-246).
//
// Ele carrega de volta o que a pessoa digitou, e isso é o mínimo: recusar um
// nome de 121 caracteres e devolver a folha VAZIA faria perder a descrição
// inteira junto — que é o campo caro de reescrever.
type newView struct {
	Name        string
	Description string
	Errors      refusal.ByField
	// Notice é a recusa do formulário inteiro, quando nenhum campo é dono do
	// problema. Mesma divisão da porta.
	Notice string
}
