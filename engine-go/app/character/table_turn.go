package character

import (
	"context"

	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// TableTurn é a PORTA DA VEZ (decisão do dono): a sessão confere se o gesto da ficha cabe na vez do personagem, e
// decide o que ele grava nas mesas — a cobrança da vez e a rolagem. O comando pergunta ANTES de decidir a ficha, e
// grava DENTRO da transação em que grava a decisão: a vez cobrada por uma montaria que não subiu, ou a montaria sem a
// vez cobrada, seriam as duas metades de um gesto.
//
// Quem a cumpre é o `session.Store`, e por isso os nomes são os dele. Fora de uma cena de ação ela não recusa nem
// cobra (p252).
type TableTurn interface {
	// TurnChargeFits diz se a cobrança da vez cabe agora (ver GLOSSARY, **cobrança da vez**), sem cobrar.
	TurnChargeFits(ctx context.Context, characterID int64, charge engine.TurnCharge) error
	// SettleOnTheTables decide a cobrança, nula no gesto que não gasta, e a rolagem (ver GLOSSARY, **rolagem
	// informada**), nula no que não rola, e devolve a gravação, para correr na transação do comando.
	SettleOnTheTables(
		ctx context.Context, characterID int64, charge *engine.TurnCharge, roll live.InformedRoll,
	) (func(context.Context) error, error)
	// CharacterHasAttackInProgress diz se o personagem tem um ataque proposto que ainda não acabou.
	CharacterHasAttackInProgress(ctx context.Context, characterID int64) (bool, error)
}
