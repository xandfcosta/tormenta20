package character

import (
	"context"

	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// TableTurn é a PORTA DA VEZ (decisão do dono): a sessão diz se o gesto da ficha cabe na vez do personagem, cobra
// a vez e põe na mesa o que o gesto rolou. O comando da ficha pergunta ANTES de decidir, e cobra DENTRO da transação em que grava a decisão: a vez
// cobrada por uma montaria que não subiu, ou a montaria sem a vez cobrada, seriam as duas metades de um gesto.
//
// Quem a cumpre é o `session.Store`, e por isso os nomes são os dele. Fora de uma cena de ação ela não recusa nem
// cobra (p252).
type TableTurn interface {
	CharacterActionFits(ctx context.Context, characterID int64, cost engine.ActionCost) error
	SpendCharacterAction(ctx context.Context, characterID int64, cost engine.ActionCost) error
	// CharacterActionOnceFits e SpendCharacterActionOnce são o par de cima para o gesto que também é "uma vez por
	// turno" (ver GLOSSARY, **ação da magia**): a marca `onceKey` já gasta na vez recusa com `refusal`.
	CharacterActionOnceFits(ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string) error
	SpendCharacterActionOnce(ctx context.Context, characterID int64, cost engine.ActionCost, onceKey, refusal string) error
	// CharacterMovementFits e GiveCharacterMovement são a ação de movimento a mais que um poder dá (p54).
	CharacterMovementFits(ctx context.Context, characterID int64) error
	GiveCharacterMovement(ctx context.Context, characterID int64) error
	// CharacterHasAttackInProgress diz se o personagem tem um ataque proposto que ainda não acabou.
	CharacterHasAttackInProgress(ctx context.Context, characterID int64) (bool, error)
	// RecordRollOnTheTablesOf põe na faixa da mesa a rolagem que o gesto fez (ver GLOSSARY, **rolagem informada**).
	RecordRollOnTheTablesOf(ctx context.Context, characterID int64, roll live.InformedRoll) error
}
