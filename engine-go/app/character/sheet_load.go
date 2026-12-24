package character

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
)

// LoadSheet monta o agregado da ficha `c` a partir das TABELAS, que é o que a tela lê. A montagem é a do
// `sheet.Assemble`, com as linhas da campanha (as regras opcionais e o mundo), que não são da ficha.
//
//	dto, err := character.LoadSheet(ctx, q, catalogs, row)
func LoadSheet(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, c sqlcgen.Character,
) (sheet.CharacterDTO, error) {
	rows, err := tableRowsOf(ctx, q, c)
	if err != nil {
		return sheet.CharacterScalarsFrom(c), err
	}
	campaign, err := campaignOfTheSheet(ctx, q, cat, c)
	if err != nil {
		return sheet.CharacterScalarsFrom(c), err
	}
	return sheet.Assemble(rows, campaign)
}

// campaignOfTheSheet lê da campanha da ficha o que o agregado usa.
func campaignOfTheSheet(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, c sqlcgen.Character,
) (sheet.CampaignContext, error) {
	var campaign sheet.CampaignContext
	// As regras opcionais da mesa entram na ficha AQUI, e num lugar só: tudo o que calcula — a rota da ficha, os PV/PM
	// do nível, a ficha inteira que as cenas desenham — passa por este carregamento. A leitura que falha recusa, e não
	// segue com todas as regras em vigor: a mesa desligou uma, e o comando decidiria e gravaria com ela ligada.
	ignored, err := q.ListIgnoredRulesForCharacter(ctx, c.ID)
	if err != nil {
		return campaign, fmt.Errorf("ler as regras opcionais desligadas na mesa da ficha %d: %w", c.ID, err)
	}
	campaign.Ignored = engine.IgnoredRulesFrom(ignored)
	// O MUNDO DA FICHA é resolvido aqui, uma vez, e viaja no agregado. Fora de
	// campanha ele é o livro puro — que é o que o molde do elenco vê.
	world, err := RulesetFor(ctx, q, cat, c.CampaignId)
	if err != nil {
		return campaign, err
	}
	campaign.Ruleset = world.HeldBy(c.ID)
	return campaign, nil
}

// LoadAndCompute monta o agregado a partir da linha e o passa pelo motor.
//
// A ficha sai COM os situacionais que o jogador ligou, porque o `Compute` os tira
// do agregado. Este bloco dizia "ficha base, sem condicional ligada" e deixou de
// ser verdade na ALE-357 — que é quando o crachá do topo da ficha parou de
// discordar da aba Combate. Os catálogos têm de estar primados.
func LoadAndCompute(ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, row sqlcgen.Character) (engine.ComputedSheet, error) {
	dto, err := LoadSheet(ctx, q, cat, row)
	if err != nil {
		return engine.ComputedSheet{}, err
	}
	return sheet.Compute(dto)
}

// LoadRebuiltSheet monta o agregado da ficha `characterID` a partir da ficha refeita da linha do tempo, que é o que o
// gesto decide: a montagem é a mesma do `LoadSheet`, e só as linhas vêm de outro produtor.
//
//	dto, err := character.LoadRebuiltSheet(ctx, q, catalogs, characterID)
func LoadRebuiltSheet(ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64) (sheet.CharacterDTO, error) {
	_, dto, err := DecideOnSheet(ctx, q, cat, characterID)
	return dto, err
}

// DecideOnSheet refaz a ficha `characterID` e abre a decisão sobre ela, com o agregado montado. Fora de uma
// transação, tudo se lê pelo pool de leitura.
//
//	decision, dto, err := character.DecideOnSheet(ctx, gestureTx.Queries(ctx), catalogs, characterID)
func DecideOnSheet(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64,
) (*sheet.Decision, sheet.CharacterDTO, error) {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	row, err := state.Character()
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	campaign, err := campaignOfTheSheet(ctx, q, cat, row)
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	decision := sheet.DecideOn(state, campaign)
	dto, err := decision.Sheet()
	if err != nil {
		return nil, sheet.CharacterDTO{}, err
	}
	return decision, dto, nil
}

// tableRowsOf lê das tabelas as linhas da ficha `c`.
func tableRowsOf(ctx context.Context, q *sqlcgen.Queries, c sqlcgen.Character) (sheet.RowSet, error) {
	rows := sheet.RowSet{Character: c}
	steps := sheet.RowSteps{Verb: "ler", CharacterID: c.ID}
	read := steps.Read
	id := c.ID
	read("as escolhas de nível", func() (e error) { rows.LevelChoices, e = q.ListLevelChoicesByCharacter(ctx, id); return })
	read("as raças", func() (e error) { rows.Races, e = q.ListRacesByCharacter(ctx, id); return })
	read("os poderes concedidos", func() (e error) { rows.GrantedPowers, e = q.ListCharacterGrantedPowers(ctx, id); return })
	read("as perícias", func() (e error) { rows.Expertises, e = q.ListExpertisesByCharacter(ctx, id); return })
	read("os itens", func() (e error) { rows.Items, e = q.ListItemsByCharacter(ctx, id); return })
	read("os encantos", func() (e error) { rows.Enchants, e = q.EnchantsOfCharacter(ctx, id); return })
	read("as armas maiores", func() (e error) { rows.Oversized, e = q.OversizedWeaponsOfCharacter(ctx, id); return })
	read("as escolhas dos itens", func() (e error) { rows.ItemChoices, e = q.ItemChoicesOfCharacter(ctx, id); return })
	read("as escolhas das melhorias", func() (e error) {
		rows.ImprovementChoices, e = q.ImprovementChoicesOfCharacter(ctx, id)
		return
	})
	read("os itens feitos pelo dono", func() (e error) { rows.MadeByOwner, e = q.ItemsMadeByOwnerOfCharacter(ctx, id); return })
	read("as doses", func() (e error) { rows.Doses, e = q.DosesOfCharacter(ctx, id); return })
	read("as magias", func() (e error) { rows.Spells, e = q.ListSpellsByCharacter(ctx, id); return })
	read("os efeitos", func() (e error) { rows.Effects, e = q.ListActiveEffectsByCharacter(ctx, id); return })
	read("as conjurações dos efeitos", func() (e error) {
		rows.CastAugments, e = q.ListEffectCastAugmentsByCharacter(ctx, id)
		return
	})
	read("as cargas dos efeitos", func() (e error) { rows.Charges, e = q.ListEffectChargesByCharacter(ctx, id); return })
	read("os situacionais", func() (e error) { rows.Conditionals, e = q.ListCharacterConditionals(ctx, id); return })
	read("as condições", func() (e error) { rows.Conditions, e = q.ListCharacterActiveConditions(ctx, id); return })
	read("os usos de poder", func() (e error) { rows.PowerUses, e = q.ListCharacterPowerUses(ctx, id); return })
	read("as posturas", func() (e error) { rows.Stances, e = q.ListCharacterStances(ctx, id); return })
	read("a montaria", func() (e error) { rows.Mount, e = q.GetCharacterMount(ctx, id); return })
	read("a forma selvagem", func() (e error) { rows.WildShape, e = q.GetCharacterWildShape(ctx, id); return })
	if len(rows.WildShape) > 0 {
		read("a forma primal", func() (e error) { rows.Primal, e = q.GetCharacterWildShapePrimal(ctx, id); return })
	}
	// AUSÊNCIA de linha quer dizer INTACTO: só quem apanhou tem registro (00014).
	read("o dano", func() error {
		damage, e := q.GetCharacterDamage(ctx, id)
		if errors.Is(e, sql.ErrNoRows) {
			return nil
		}
		rows.Damage = sqlcgen.CharacterDamage{Characterid: id, Hpdamage: damage.Hpdamage, Mpspent: damage.Mpspent}
		return e
	})
	return rows, steps.Err
}

// ClassesOf são as classes da ficha `characterID` e o nível de cada uma, lidas das tabelas: o que a tela que só
// mostra "Guerreiro 3 / Ladino 2" pede, sem montar a ficha inteira. A conta é a do agregado (`sheet.ClassesFrom`).
//
//	classes, err := character.ClassesOf(ctx, q, characterID)
func ClassesOf(ctx context.Context, q *sqlcgen.Queries, characterID int64) ([]sheet.ClassDTO, error) {
	levelChoices, err := q.ListLevelChoicesByCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas de nível da ficha %d: %w", characterID, err)
	}
	return sheet.ClassesFrom(levelChoices), nil
}

// ClassesOfMany são as classes de cada ficha pedida, numa leitura só, para a tela que lista um grupo.
//
//	classes, err := character.ClassesOfMany(ctx, q, ids)
func ClassesOfMany(ctx context.Context, q *sqlcgen.Queries, characterIDs []int64) (map[int64][]sheet.ClassDTO, error) {
	levelChoices, err := q.ListLevelChoicesByCharacters(ctx, characterIDs)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas de nível de %d fichas: %w", len(characterIDs), err)
	}
	choicesByCharacter := map[int64][]sqlcgen.CharacterLevelChoice{}
	for _, row := range levelChoices {
		choicesByCharacter[row.Characterid] = append(choicesByCharacter[row.Characterid], row)
	}
	classes := make(map[int64][]sheet.ClassDTO, len(choicesByCharacter))
	for id, choices := range choicesByCharacter {
		classes[id] = sheet.ClassesFrom(choices)
	}
	return classes, nil
}
