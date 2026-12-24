package character

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// OS POÇOS DE UM GRUPO INTEIRO, em seis consultas.
//
// # Por que existe um caminho em lote
//
// O `RefreshCharacterVitals` roda a cada desenho da Mesa, inclusive a cada tique
// do fluxo. Enquanto o máximo era coluna, ele era UMA consulta — `SELECT id,
// hpMax, mpMax FROM characters WHERE id IN (…)`. Com o máximo derivado, chamar
// o `LoadSheet` por personagem daria nove consultas cada um: numa mesa de seis, 54
// por desenho. O cálculo em si não custa nada (uma ficha de nível 20 com tudo
// ligado computa em 17 µs); o que custa é ir ao banco.
//
// # O que o poço precisa, e o que ele NÃO precisa
//
// O `engine.VitalContextFor` lê os escalares da linha e as relações que mexem no
// poço: as classes (o poço é por nível de classe), a raça, os poderes concedidos
// (a Bênção do Mana soma PM), os itens e os efeitos ativos — os dois últimos
// porque o `ActiveItemsFor` dobra efeito com modificador em item, e um bônus de
// Constituição de qualquer origem mexe no PV. Perícias, magias, regras ignoradas
// e estado de jogo não entram em poço nenhum, e é o que deixa este caminho ser
// curto: das relações da própria `engine.Character`, só as perícias não chegam
// ao contexto vital.
//
// Isso é uma SEGUNDA maneira de chegar ao mesmo número, que é a família de
// defeito que a ALE-355 inteira existe para apagar. O que impede as duas de
// divergirem é o `TestTheBatchPoolsMatchTheOneByOnePools`: para cada personagem
// da semente, o lote tem de dar o mesmo que o `LoadSheet`. **Ele não é opcional** —
// foi ele que apontou o quarto carregamento acima, que este cabeçalho já dizia
// ser desnecessário.

// PoolsForCharacters deriva o poço de cada id pedido.
//
// Personagem que não existe simplesmente não aparece no mapa — quem chama já
// tem de lidar com isso, porque a lista de ids vem de uma mesa onde uma ficha
// pode ter sido apagada.
func PoolsForCharacters(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, ids []int64,
) (map[int64]sheet.Pools, error) {
	if len(ids) == 0 {
		return map[int64]sheet.Pools{}, nil
	}
	if cat == nil {
		return nil, fmt.Errorf("sem catálogo primado não há poço a derivar para %d fichas", len(ids))
	}
	partials, err := partialSheetsForPools(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	damages, err := q.ListCharacterDamage(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler o dano de %d fichas: %w", len(ids), err)
	}
	damage := make(map[int64]sqlcgen.CharacterDamage, len(damages))
	for _, d := range damages {
		damage[d.Characterid] = d
	}

	// O MUNDO DE CADA FICHA, com uma consulta por campanha DISTINTA: a mesa
	// inteira costuma dividir um mundo só (ALE-387).
	campaignOf := make(map[int64]sql.NullInt64, len(partials))
	for id, dto := range partials {
		campaignOf[id] = dto.CampaignID
	}
	worlds, err := RulesetsFor(ctx, q, cat, campaignOf)
	if err != nil {
		return nil, err
	}

	pools := make(map[int64]sheet.Pools, len(partials))
	for id, dto := range partials {
		ec, err := sheet.EngineCharacterFrom(dto)
		if err != nil {
			return nil, fmt.Errorf("montar o personagem do motor (%d): %w", id, err)
		}
		derived := worlds[id].VitalsForCharacter(ec)
		p := sheet.Pools{HpMax: int64(derived.PvMax), MpMax: int64(derived.PmMax)}
		p.HpCurrent = sheet.WithinHitPoints(p.HpMax-damage[id].Hpdamage, p.HpMax)
		p.MpCurrent = sheet.WithinPool(p.MpMax-damage[id].Mpspent, p.MpMax)
		p.TempMp = int64(dto.TempMp())
		pools[id] = p
	}
	return pools, nil
}

// partialSheetsForPools monta o agregado MÍNIMO de cada ficha em cinco
// consultas: a linha, as raças, as classes, os itens e os efeitos ativos.
//
// Ele devolve um `CharacterDTO` e não uma estrutura própria de propósito: o
// `EngineCharacterFrom` passa por JSON, e usar o mesmo tipo faz o lote entrar no
// motor pela MESMA porta que a ficha inteira. Uma estrutura paralela seria a
// segunda tradução, e ela divergiria no dia em que um campo novo entrasse.
func partialSheetsForPools(
	ctx context.Context, q *sqlcgen.Queries, ids []int64,
) (map[int64]sheet.CharacterDTO, error) {
	rows, err := q.ListCharactersByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler %d fichas: %w", len(ids), err)
	}
	partials := make(map[int64]sheet.CharacterDTO, len(rows))
	for _, c := range rows {
		partials[c.ID] = sheet.CharacterScalarsFrom(c)
	}

	levelChoices, err := q.ListLevelChoicesByCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas de %d fichas: %w", len(ids), err)
	}
	choicesByCharacter := map[int64][]sqlcgen.CharacterLevelChoice{}
	for _, row := range levelChoices {
		choicesByCharacter[row.Characterid] = append(choicesByCharacter[row.Characterid], row)
	}
	// As CLASSES saem das mesmas escolhas, pela conta do agregado (`sheet.ClassesFrom`), e não de uma consulta a mais.
	for id, dto := range partials {
		dto = sheet.WithLevelChoices(dto, sheet.LevelChoicesFrom(choicesByCharacter[id]))
		dto.Classes = sheet.ClassesFrom(choicesByCharacter[id])
		partials[id] = dto
	}

	// Os PODERES CONCEDIDOS entram no poço: a Bênção do Mana soma PM. Eles moram em tabela própria, e sem
	// esta leitura o lote computaria o devoto sem nenhum.
	granted, err := q.ListGrantedPowersByCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler os poderes concedidos de %d fichas: %w", len(ids), err)
	}
	for _, row := range granted {
		dto := partials[row.Characterid]
		dto.GodPowers = append(dto.GodPowers, row.Powerid)
		partials[row.Characterid] = dto
	}

	races, err := q.ListRacesByCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler as raças de %d fichas: %w", len(ids), err)
	}
	for _, r := range races {
		dto := partials[r.Characterid]
		dto.Races = append(dto.Races, sheet.RaceDTO{Race: r.Race})
		partials[r.Characterid] = dto
	}

	items, err := q.ListItemsByCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler os itens de %d fichas: %w", len(ids), err)
	}
	encantos, err := q.EnchantsOfCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler os encantos de %d fichas: %w", len(ids), err)
	}
	porItem, choices := map[int64][]string{}, sheet.OverlayChoices{}
	for _, row := range encantos {
		porItem[row.Itemid] = append(porItem[row.Itemid], row.Enchantid)
		choices.Add(row.Itemid, row.Enchantid, row.Choice)
	}
	oversized, err := q.OversizedWeaponsOfCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler as armas de categoria maior de %d fichas: %w", len(ids), err)
	}
	itemChoices, err := q.ItemChoicesOfCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas dos itens de %d fichas: %w", len(ids), err)
	}
	choiceOf := map[int64]string{}
	for _, row := range itemChoices {
		choiceOf[row.Itemid] = row.Choice
	}
	improvementRows, err := q.ImprovementChoicesOfCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas das melhorias de %d fichas: %w", len(ids), err)
	}
	madeRows, err := q.ItemsMadeByOwnerOfCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler as marcas de feita por mim de %d fichas: %w", len(ids), err)
	}
	madeByOwner := map[int64]bool{}
	for _, row := range madeRows {
		madeByOwner[row.Itemid] = true
	}
	improvementChoices := sheet.OverlayChoices{}
	for _, row := range improvementRows {
		improvementChoices.Add(row.Itemid, row.Improvementid, sql.NullString{String: row.Choice, Valid: true})
	}
	for _, it := range items {
		dto := partials[it.Characterid]
		dto.Items = append(dto.Items, sheet.ItemDTO{
			ID: it.ID, CatalogID: dbvalue.NullToPtr(it.Catalogid), Name: it.Name,
			Quantity: it.Quantity, Slots: it.Slots, Equipped: dbvalue.NullToPtr(it.Equipped),
			Improvements: it.Improvements, Material: dbvalue.NullToPtr(it.Material),
			Enchants: porItem[it.ID], EnchantChoices: choices[it.ID], Choice: choiceOf[it.ID],
			ImprovementChoices: improvementChoices[it.ID], MadeByOwner: madeByOwner[it.ID],
			Oversized: slices.Contains(oversized, it.ID),
		})
		partials[it.Characterid] = dto
	}

	effects, err := q.ListActiveEffectsByCharacters(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("ler os efeitos de %d fichas: %w", len(ids), err)
	}
	for _, ef := range effects {
		dto := partials[ef.Characterid]
		dto.ActiveEffects = append(dto.ActiveEffects, sheet.EffectDTO{
			ID: ef.ID, CatalogID: ef.Catalogid, Scope: ef.Scope,
			Modifiers: sheet.StoredModifiersOf(ef.Modifiers), CreatedAt: ef.Createdat,
		})
		partials[ef.Characterid] = dto
	}
	return partials, nil
}
