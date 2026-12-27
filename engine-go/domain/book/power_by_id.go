package book

import (
	"sync"

	"t20engine/domain/catalog/transcript"
)

// PowerByID responde "que poder é este id?" para todo poder do livro: o de classe, o geral, o concedido pelo deus e o
// único de origem. A ficha guarda só o id, e quem perguntava a um catálogo de cada vez esquecia algum.
//
// O poder que não é de classe vem na mesma forma, com ClassName vazio.
//
//	power, found := PowerByID("zumbificar") // {Name: "Zumbificar", ClassName: "", …}
func PowerByID(id string) (ClassPower, bool) {
	power, found := everyPowerByID()[id]
	return power, found
}

// PowerWithChoice é o poder de id dado quando ele pede escolha. O que não é de classe nunca é concedido por nível.
//
//	PowerWithChoice("foco-em-pericia") // {Name: "Foco em Perícia", Choice: perícia treinada}
func PowerWithChoice(id string) (ClassPower, bool) {
	power, found := PowerByID(id)
	return power, found && power.Choice != nil
}

var everyPowerByID = sync.OnceValue(func() map[string]ClassPower {
	powers := map[string]ClassPower{}
	for _, origin := range Origins() {
		if unique := origin.UniquePower; unique.ID != "" {
			powers[unique.ID] = ClassPower{
				ID: unique.ID, Name: unique.Name, Description: unique.Description, BookPage: origin.BookPage, Choice: unique.Choice,
			}
		}
	}
	for _, granted := range transcript.GrantedPowers {
		power := ClassPower{ID: granted.ID, Name: granted.Name, Description: granted.Description, BookPage: granted.BookPage}
		if granted.Choice != nil {
			power.Choice = powerChoiceFromTranscript(granted.Choice)
		}
		powers[granted.ID] = power
	}
	for id, general := range GeneralPowers() {
		powers[id] = ClassPower{
			ID: general.ID, Name: general.Name, Description: general.Description, BookPage: general.BookPage,
			Choice: general.Choice, Prerequisites: general.Prerequisites, MinLevel: general.MinLevel,
		}
	}
	for id, power := range ClassPowers() {
		powers[id] = power
	}
	return powers
})
