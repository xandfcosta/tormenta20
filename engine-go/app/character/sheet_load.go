package character

import (
	"context"
	"fmt"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// Sheet monta o agregado da ficha `c` a partir das TABELAS, que é o que a tela lê. A montagem é a do
// `sheet.Assemble`, com as linhas da campanha (as regras opcionais e o mundo), que não são da ficha.
//
//	dto, err := reads.Sheet(ctx, row)
func (r Reads) Sheet(ctx context.Context, c sqlcgen.Character) (sheet.CharacterDTO, error) {
	q := r.gestureTx.Queries(ctx)
	state, err := sheetFromTables(ctx, q, c)
	if err != nil {
		return sheet.CharacterDTO{}, err
	}
	campaign, err := campaignOfTheSheet(ctx, q, r.catalogs, state)
	if err != nil {
		return sheet.CharacterDTO{}, err
	}
	return sheet.Assemble(state, campaign)
}

// campaignOfTheSheet lê da campanha da ficha o que o agregado usa.
func campaignOfTheSheet(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, state *sheet.CharacterState,
) (sheet.CampaignContext, error) {
	var campaign sheet.CampaignContext
	if cat == nil {
		return campaign, fmt.Errorf("o catálogo de regras não está carregado, e a ficha %d não tem como ser montada", state.ID)
	}
	// As regras opcionais da mesa entram na ficha AQUI, e num lugar só: tudo o que calcula — a rota da ficha, os PV/PM
	// do nível, a ficha inteira que as cenas desenham — passa por este carregamento. A leitura que falha recusa, e não
	// segue com todas as regras em vigor: a mesa desligou uma, e o comando decidiria e gravaria com ela ligada.
	ignored, err := q.ListIgnoredRulesForCharacter(ctx, state.ID)
	if err != nil {
		return campaign, fmt.Errorf("ler as regras opcionais desligadas na mesa da ficha %d: %w", state.ID, err)
	}
	campaign.Ignored = engine.IgnoredRulesFrom(ignored)
	// O MUNDO DA FICHA é resolvido aqui, uma vez, e viaja no agregado. Fora de
	// campanha ele é o livro puro — que é o que o molde do elenco vê.
	world, err := rulesetFor(ctx, q, cat, state.CampaignID)
	if err != nil {
		return campaign, err
	}
	campaign.Ruleset = world.HeldBy(state.ID)
	if campaign.Companions, err = companionsOf(ctx, q, state.ID); err != nil {
		return campaign, err
	}
	borrowed, err := partnersBorrowedBy(ctx, q, []int64{state.ID})
	if err != nil {
		return campaign, err
	}
	campaign.Borrowed = borrowed[state.ID]
	return campaign, nil
}

// Computed monta o agregado a partir da linha e o passa pelo motor.
//
// A ficha sai COM os situacionais que o jogador ligou, porque o `Compute` os tira
// do agregado. Este bloco dizia "ficha base, sem condicional ligada" e deixou de
// ser verdade na ALE-357 — que é quando o crachá do topo da ficha parou de
// discordar da aba Combate. Os catálogos têm de estar primados.
func (r Reads) Computed(ctx context.Context, row sqlcgen.Character) (engine.ComputedSheet, error) {
	dto, err := r.Sheet(ctx, row)
	if err != nil {
		return engine.ComputedSheet{}, err
	}
	return sheet.Compute(dto)
}

// RebuiltSheet monta o agregado da ficha `characterID` a partir da ficha refeita da linha do tempo, que é o que o
// gesto decide: a montagem é a mesma do `Sheet`, e só as linhas vêm de outro produtor.
//
//	dto, err := reads.RebuiltSheet(ctx, characterID)
func (r Reads) RebuiltSheet(ctx context.Context, characterID int64) (sheet.CharacterDTO, error) {
	_, dto, err := DecideOnSheet(ctx, r.gestureTx.Queries(ctx), r.catalogs, characterID)
	return dto, err
}

// DecideOnSheet refaz a ficha `characterID` e abre a decisão sobre ela, com o agregado montado. Fora de uma
// transação, tudo se lê pelo pool de leitura.
//
//	opened, dto, err := character.DecideOnSheet(ctx, gestureTx.Queries(ctx), catalogs, characterID)
func DecideOnSheet(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64,
) (*OpenedSheet, sheet.CharacterDTO, error) {
	rebuilt, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	campaign, err := campaignOfTheSheet(ctx, q, cat, rebuilt.CharacterState)
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	decision := sheet.DecideOn(rebuilt.CharacterState, campaign, dbvalue.NowISO())
	dto, err := decision.Sheet()
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	return &OpenedSheet{Decision: decision, decidedOn: rebuilt, loansBefore: rebuilt.Loans}, dto, nil
}

// DecideOnLeavingCampaign abre a ficha `characterID` já decidida a sair da campanha (`sheet.Decision.LeaveCampaign`), para o
// comando que apaga a campanha gravar com ela. A saída não pergunta nada ao livro nem à mesa, e por isso não os lê.
//
//	opened, err := character.DecideOnLeavingCampaign(ctx, q, copyID)
func DecideOnLeavingCampaign(ctx context.Context, q *sqlcgen.Queries, characterID int64) (*OpenedSheet, error) {
	rebuilt, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return nil, err
	}
	decision := sheet.DecideOn(rebuilt.CharacterState, sheet.CampaignContext{}, dbvalue.NowISO())
	if err := decision.LeaveCampaign(); err != nil {
		return nil, err
	}
	return &OpenedSheet{Decision: decision, decidedOn: rebuilt, loansBefore: rebuilt.Loans}, nil
}

// Classes são as classes da ficha `characterID` e o nível de cada uma, lidas das tabelas: o que a tela que só
// mostra "Guerreiro 3 / Ladino 2" pede, sem montar a ficha inteira. A conta é a do agregado (`sheet.ClassesFrom`).
//
//	classes, err := reads.Classes(ctx, characterID)
func (r Reads) Classes(ctx context.Context, characterID int64) ([]sheet.ClassDTO, error) {
	levelChoices, err := r.gestureTx.Queries(ctx).ListLevelChoicesByCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas de nível da ficha %d: %w", characterID, err)
	}
	return classesFrom(levelChoices), nil
}

// ClassesOfMany são as classes de cada ficha pedida, numa leitura só, para a tela que lista um grupo.
//
//	classes, err := reads.ClassesOfMany(ctx, ids)
func (r Reads) ClassesOfMany(ctx context.Context, characterIDs []int64) (map[int64][]sheet.ClassDTO, error) {
	levelChoices, err := r.gestureTx.Queries(ctx).ListLevelChoicesByCharacters(ctx, characterIDs)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas de nível de %d fichas: %w", len(characterIDs), err)
	}
	choicesByCharacter := map[int64][]sqlcgen.CharacterLevelChoice{}
	for _, row := range levelChoices {
		choicesByCharacter[row.Characterid] = append(choicesByCharacter[row.Characterid], row)
	}
	classes := make(map[int64][]sheet.ClassDTO, len(choicesByCharacter))
	for id, choices := range choicesByCharacter {
		classes[id] = classesFrom(choices)
	}
	return classes, nil
}

func classesFrom(rows []sqlcgen.CharacterLevelChoice) []sheet.ClassDTO {
	choices := make([]sheet.LevelChoiceDTO, len(rows))
	for i, row := range rows {
		choices[i] = levelChoiceOf(row)
	}
	return sheet.ClassesFrom(choices)
}
