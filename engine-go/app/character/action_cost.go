package character

import (
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

// stanceActionCost é o que ASSUMIR aquela postura custa da vez a esta ficha.
//
// Postura desconhecida cai em LIVRE, que não cobra nada: quem recusa a postura
// que não existe é o `enterStance`, com a frase dele, e recusar aqui daria
// duas mensagens para o mesmo não.
func stanceActionCost(powerID string, dto sheet.CharacterDTO) engine.ActionCost {
	stance, found := book.StancesFromCatalog()[powerID]
	if !found {
		return engine.ActionFree
	}
	spec := book.ActivationOf(stance.ID, "")
	if spec == nil {
		return engine.ActionFree
	}
	return activationCost(*spec, dto)
}

// activationCost é a ação que o poder custa a esta ficha, com o que os itens empunhados mudam nela
// (o Alaúde Élfico, p158). Ação vazia é LIVRE.
func activationCost(spec book.Activation, dto sheet.CharacterDTO) engine.ActionCost {
	held, _ := book.ActivationHeld(spec, dto.WieldedCatalogIDs())
	if held.Action == "" {
		return engine.ActionFree
	}
	return engine.ActionCost(held.Action)
}
