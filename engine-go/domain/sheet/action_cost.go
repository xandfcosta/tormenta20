package sheet

import (
	"t20engine/domain/book"
	"t20engine/domain/engine"
)

// StanceActionCost é o que ASSUMIR aquela postura custa da vez a esta ficha.
//
// Postura desconhecida cai em LIVRE, que não cobra nada: quem recusa a postura
// que não existe é o `Decision.AssumeStance`, com a frase dele, e recusar aqui daria
// duas mensagens para o mesmo não.
func StanceActionCost(powerID string, dto CharacterDTO) engine.ActionCost {
	stance, found := book.StancesFromCatalog()[powerID]
	if !found {
		return engine.ActionFree
	}
	spec := book.ActivationOf(stance.ID, "")
	if spec == nil {
		return engine.ActionFree
	}
	return ActivationCost(*spec, dto)
}

// ActivationCost é a ação que o poder custa a esta ficha, com o que os itens empunhados mudam nela
// (o Alaúde Élfico, p158). Ação vazia é LIVRE.
func ActivationCost(spec book.Activation, dto CharacterDTO) engine.ActionCost {
	held, _ := book.ActivationHeld(spec, dto.WieldedCatalogIDs())
	if held.Action == "" {
		return engine.ActionFree
	}
	return engine.ActionCost(held.Action)
}
