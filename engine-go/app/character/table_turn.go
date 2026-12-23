package character

import (
	"context"

	"t20engine/domain/engine"
)

// TableTurn é a PORTA DA VEZ (decisão do dono): a sessão diz se o gesto da ficha cabe na vez do personagem e cobra
// a vez. O comando da ficha pergunta ANTES de decidir, e cobra DENTRO da transação em que grava a decisão: a vez
// cobrada por uma montaria que não subiu, ou a montaria sem a vez cobrada, seriam as duas metades de um gesto.
//
// Quem a cumpre é o `session.Store`, e por isso os nomes são os dele. Fora de uma cena de ação ela não recusa nem
// cobra (p252).
type TableTurn interface {
	CharacterActionFits(ctx context.Context, characterID int64, cost engine.ActionCost) error
	SpendCharacterAction(ctx context.Context, characterID int64, cost engine.ActionCost) error
}
