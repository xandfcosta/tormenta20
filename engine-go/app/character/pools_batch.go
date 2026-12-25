package character

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"t20engine/domain/sheet"
)

// OS POÇOS DE UM GRUPO INTEIRO, numa consulta por relação.
//
// A Mesa os pede a cada desenho, inclusive a cada tique do fluxo, e montar a ficha inteira de cada um multiplicaria as
// consultas pelo grupo. O cálculo não custa nada; o que custa é ir ao banco. O lote lê então só o que move um poço
// (`sheetsWithPools`), e a conta é a da ficha inteira: a leitura é a mesma que a ficha usa, e a montagem é o
// `sheet.Assemble`.
//
// Perícias, magias, regras ignoradas e estado de jogo não entram em poço nenhum. Quem confere que isso continua
// verdade é o `TestTheBatchPoolsMatchTheOneByOnePools`, com cada personagem da semente.

// Pools deriva o poço de cada id pedido.
//
// Personagem que não existe simplesmente não aparece no mapa — quem chama já
// tem de lidar com isso, porque a lista de ids vem de uma mesa onde uma ficha
// pode ter sido apagada.
func (r Reads) Pools(ctx context.Context, ids []int64) (map[int64]sheet.Pools, error) {
	if len(ids) == 0 {
		return map[int64]sheet.Pools{}, nil
	}
	if r.catalogs == nil {
		return nil, fmt.Errorf("sem catálogo primado não há poço a derivar para %d fichas", len(ids))
	}
	q := r.gestureTx.Queries(ctx)
	rows, err := q.ListCharactersByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler %d fichas: %w", len(ids), err)
	}
	sheets, err := sheetsWithPools(ctx, q, rows)
	if err != nil {
		return nil, err
	}
	// O MUNDO DE CADA FICHA, com uma consulta por campanha DISTINTA: a mesa inteira costuma dividir um mundo só.
	campaignOf := make(map[int64]*int64, len(sheets))
	for id, state := range sheets {
		campaignOf[id] = state.CampaignID
	}
	worlds, err := rulesetsFor(ctx, q, r.catalogs, campaignOf)
	if err != nil {
		return nil, err
	}
	// O parceiro que outro passou pode mexer no máximo (o que soma PV), como o da própria ficha.
	borrowed, err := partnersBorrowedBy(ctx, q, slices.Collect(maps.Keys(sheets)))
	if err != nil {
		return nil, err
	}
	pools := make(map[int64]sheet.Pools, len(sheets))
	for id, state := range sheets {
		dto, err := sheet.Assemble(state, sheet.CampaignContext{Ruleset: worlds[id], Borrowed: borrowed[id]})
		if err != nil {
			return nil, fmt.Errorf("montar os poços da ficha %d: %w", id, err)
		}
		pools[id] = dto.Pools()
	}
	return pools, nil
}
