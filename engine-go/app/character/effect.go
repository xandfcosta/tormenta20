package character

import (
	"context"
	"fmt"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// ApplyTempHpPool liga uma reserva de PV temporários.
//
// Ela era uma TRANSAÇÃO de quatro passos — listar os efeitos, planejar um
// "vale-o-maior", apagar/zerar as poças deslocadas, gravar a nova — e virou um
// `UPSERT` só quando aquela regra deixou de existir (ALE-347). A **p106** manda
// SOMAR os pontos temporários, e o `domain/sheet/temp_pools.go` explica por que a
// ordem de drenagem é escolha nossa e o empilhamento é do motor.
//
// O `UPSERT` continua fazendo o trabalho que sobrou: reentrar na mesma Fúria
// REESCREVE a poça daquele poder em vez de abrir uma segunda, porque a chave é
// (personagem, catálogo, escopo). Fonte repetida não empilha; fontes
// diferentes, sim.
func (p Plays) ApplyTempHpPool(
	ctx context.Context, characterID int64, source, catalogID, scope string, howMuch int, note string,
) (sheet.EffectDTO, error) {
	eff, err := sheet.ApplyEffect(ctx, p.gestureTx.Queries(ctx), characterID, sheet.EffectLine{
		Source: source, CatalogID: catalogID, Scope: scope,
		Modifiers: sheet.TempPoolColumn(sheet.TempHpTarget, howMuch, note),
	})
	if err != nil {
		return sheet.EffectDTO{}, fmt.Errorf("gravar a poça de %d PV temporários de %q: %w", howMuch, catalogID, err)
	}
	return eff, nil
}

// ApplyTempPool liga a reserva que a concessão dá — de PV ou de PM, pelo `Kind` dela —
// pela mesma gravação da `ApplyTempHpPool`: fonte repetida reescreve, fontes diferentes somam.
//
//	p.ApplyTempPool(ctx, characterID, "power", "class.cavaleiro.estandarte", *spec.Grant, 3)
func (p Plays) ApplyTempPool(
	ctx context.Context, characterID int64, source, catalogID string, grant book.PowerGrant, howMuch int,
) (sheet.EffectDTO, error) {
	if grant.Kind != book.GrantTempMP {
		return p.ApplyTempHpPool(ctx, characterID, source, catalogID, grant.Scope, howMuch, "PV temporários")
	}
	eff, err := sheet.ApplyEffect(ctx, p.gestureTx.Queries(ctx), characterID, sheet.EffectLine{
		Source: source, CatalogID: catalogID, Scope: grant.Scope,
		Modifiers: sheet.TempPoolColumn(sheet.TempMpTarget, howMuch, "PM temporários"),
	})
	if err != nil {
		return sheet.EffectDTO{}, fmt.Errorf("gravar a poça de %d PM temporários de %q: %w", howMuch, catalogID, err)
	}
	return eff, nil
}

// GrantAmount é quanto a concessão dá a esta ficha, pela conta do verbete
// (`PowerGrant.AmountFor`) com o atributo computado.
func (p Plays) GrantAmount(ctx context.Context, row sqlcgen.Character, grant book.PowerGrant) (int, bool) {
	if p.catalogs == nil {
		return 0, false
	}
	dto, err := sheet.LoadRebuilt(ctx, p.gestureTx.Queries(ctx), p.catalogs, row.ID)
	if err != nil {
		return 0, false
	}
	computed, err := sheet.Compute(dto)
	if err != nil {
		return 0, false
	}
	attr, found := computed.Attributes[grant.Attribute]
	if !found {
		return 0, false
	}
	return grant.AmountFor(int(row.Level), attr.Total), true
}

// TempHpAmount é quanto de PV temporário um poder concede: o NÍVEL do
// personagem mais o total computado do atributo-chave.
//
// Devolve `false` em vez de erro quando não dá para responder — motor ausente,
// ficha que não computa, atributo que o poder cita e a ficha não tem. Quem
// chama trata os três do mesmo jeito: não concede nada. Uma concessão de zero
// gravaria uma linha de efeito que a aba mostraria valendo nada.
func (p Plays) TempHpAmount(ctx context.Context, row sqlcgen.Character, attribute string) (int, bool) {
	if p.catalogs == nil {
		return 0, false
	}
	dto, err := sheet.LoadRebuilt(ctx, p.gestureTx.Queries(ctx), p.catalogs, row.ID)
	if err != nil {
		return 0, false
	}
	computed, err := sheet.Compute(dto)
	if err != nil {
		return 0, false
	}
	attr, found := computed.Attributes[attribute]
	if !found {
		return 0, false
	}
	return int(row.Level) + attr.Total, true
}
