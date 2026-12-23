package character

import (
	"context"
	"fmt"

	"t20engine/app"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// AS POSTURAS.
//
// Entrar em Fúria não é uma escrita: a irmã do grupo cai, o PM sai, o pagamento é registrado, os condicionais da
// postura sobem e as CONCESSÕES dela (a reserva de PV temporários da Alma de Bronze, p41) se aplicam. O registro
// do pagamento existe para SAIR não devolver PM — é para isso que a tabela `character_stances` serve.
//
// TUDO NUMA DECISÃO SÓ, com a vez cobrada na mesma transação: o que falha no meio desfaz a entrada inteira — a
// concessão que falha leva junto o PM e a postura —, porque uma ação é um commit (ver "O diário" em
// docs/infra.md). Houve uma regra contrária, a da concessão aplicada depois do commit para não derrubar a postura
// paga; ela valia enquanto cada escrita tinha a sua transação, e caiu com o gesto único.

// EnterStance entra numa postura com os degraus escolhidos, e cobra da vez a ação que ela pede: livre na Fúria
// (p40), padrão na Inspiração (p44), movimento nas Posturas de Combate (p54).
//
//	err := cmds.EnterStance(ctx, who, 7, "class.barbaro.furia", 1)
func (cmds Commands) EnterStance(ctx context.Context, who app.Caller, characterID int64, powerID string, steps int) error {
	return cmds.decideOnTheTurn(ctx, who, characterID, "entrar na postura "+powerID,
		func(d *sheet.Decision, dto *sheet.CharacterDTO) (onTheTable, error) {
			return cmds.costsTheTurn(ctx, characterID, engine.TurnCharge{Action: sheet.StanceActionCost(powerID, *dto)}, func() error {
				return d.AssumeStance(dto, powerID, steps)
			})
		})
}

// chargeMp tira o PM da ficha, sem deixar o saldo abaixo de zero.
//
// O piso é do funil e vale para todo gesto, mas a razão dele é desta cobrança: a
// decisão que autorizou o gasto foi tomada com o saldo LIDO antes, e cobrar até
// o fundo é melhor que gravar um PM negativo, que a tela desenharia como barra
// para trás. A cobrança FICA dentro da transação — o `_txlock=immediate`
// serializa a escrita, mas a leitura que autorizou o gasto aconteceu fora dela.
func chargeMp(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs,
	row sqlcgen.Character, howMuch int,
) error {
	if howMuch <= 0 {
		return nil
	}
	// PELO FUNIL DE GASTO, que drena a poça temporária antes do poço (p106).
	// Com `MpCurrent -= n` direto, o bardo com a poça do Golpe Mágico cheia
	// pagaria a postura com o mana de verdade e ficaria com a poça intocada.
	_, err := sheet.SpendMana(ctx, q, cat, row, howMuch)
	return err
}

// inTx roda o corpo na transação do gesto, com o contexto e o caderno dela, e o `which` entra na mensagem de
// falha: um "abrir a transação" sem o gesto não diz qual dos três estourou. O corpo recebe o contexto DO GESTO
// porque o de fora não o carrega: o fato da ficha gravado por ele sairia fora da transação.
func (p Plays) inTx(ctx context.Context, which string, body func(context.Context, *sqlcgen.Queries) error) error {
	return p.gestureTx.Do(ctx, which, func(ctx context.Context) error { return body(ctx, p.gestureTx.Queries(ctx)) })
}

// OpenTheGuard grava a penalidade na Defesa que a investida CONFIRMADA deixa em
// quem investiu: –2, ou –5 na Imprudente, "até o seu próximo turno" (p235,
// p42, ALE-499). Quem a expira é a virada da vez dele, ou o fim da cena.
//
// Chave única por ficha (`engine.ChargeEffectID`): investir de novo reescreve
// a linha, e duas guardas abertas não somam — é a mesma guarda.
func (p Plays) OpenTheGuard(ctx context.Context, characterID int64, charge string) error {
	mods := engine.ChargeGuardModifiers(charge)
	if len(mods) == 0 {
		return nil
	}
	return p.writeTheGuard(ctx, characterID, engine.ChargeEffectID, mods)
}

// OpenTheImpulsiveGuard grava o –5 na Defesa que o Golpe Imprudente confirmado deixa "até o início de seu
// próximo turno" (p77, ALE-651), pelo mesmo caminho da guarda da investida e com a chave dele: as duas são
// guardas diferentes, e o livro não diz que uma cobre a outra.
func (p Plays) OpenTheImpulsiveGuard(ctx context.Context, characterID int64) error {
	return p.writeTheGuard(ctx, characterID, engine.ImpulsiveStrikeEffectID, engine.ImpulsiveStrikeGuardModifiers())
}

// writeTheGuard grava uma guarda aberta, que a volta da vez de quem a abriu expira.
func (p Plays) writeTheGuard(ctx context.Context, characterID int64, effectID string, mods []engine.Modifier) error {
	if _, err := sheet.ApplyEffect(ctx, p.gestureTx.Queries(ctx), characterID, sheet.EffectLine{
		Source: "rule", CatalogID: effectID, Scope: engine.OwnTurnScope(),
		Modifiers: sheet.ModifiersColumn(mods),
	}); err != nil {
		return fmt.Errorf("gravar a guarda aberta do personagem %d: %w", characterID, err)
	}
	return nil
}
