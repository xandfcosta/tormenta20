package engine

// TurnCharge é a cobrança da vez de um gesto que sai da ficha (ver GLOSSARY, **cobrança da vez**): a ação que ele
// gasta, a marca de "uma vez por turno" quando ele é — `OnceKey`, que recusa com `OnceRefusal` na segunda vez da
// mesma vez — e a ação de movimento a mais que ele dá (a ajuda do escudeiro, p54).
//
//	engine.TurnCharge{Action: engine.ActionStandard, OnceKey: "class.barbaro.furia", OnceRefusal: "a Fúria já saiu"}
type TurnCharge struct {
	Action        ActionCost
	OnceKey       string
	OnceRefusal   string
	GivesMovement bool
}
