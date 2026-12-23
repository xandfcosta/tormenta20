package character

import (
	"context"

	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// TableTurn é a PORTA DA VEZ (decisão do dono): a sessão confere se o gesto da ficha cabe na vez do personagem e
// devolve a cobrança, e põe na mesa o que o gesto rolou. O comando pergunta ANTES de decidir, e cobra DENTRO da
// transação em que grava a decisão: a vez cobrada por uma montaria que não subiu, ou a montaria sem a vez
// cobrada, seriam as duas metades de um gesto.
//
// Quem a cumpre é o `session.Store`, e por isso os nomes são os dele. Fora de uma cena de ação ela não recusa nem
// cobra (p252).
type TableTurn interface {
	// ChargeForTheTurn confere a cobrança da vez (ver GLOSSARY, **cobrança da vez**) e a devolve, para correr na
	// transação do comando.
	ChargeForTheTurn(ctx context.Context, characterID int64, charge engine.TurnCharge) (func(context.Context) error, error)
	// CharacterHasAttackInProgress diz se o personagem tem um ataque proposto que ainda não acabou.
	CharacterHasAttackInProgress(ctx context.Context, characterID int64) (bool, error)
	// RecordRollOnTheTablesOf põe na faixa da mesa a rolagem que o gesto fez (ver GLOSSARY, **rolagem informada**).
	RecordRollOnTheTablesOf(ctx context.Context, characterID int64, roll live.InformedRoll) error
}
