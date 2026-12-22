package sheet

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// As LINHAS da ficha, que o `assembled` monta no agregado.
//
// Elas têm dois produtores, e é essa a costura: as tabelas, que a tela lê (`tableRowsOf`), e a ficha refeita da
// linha do tempo, que o gesto lê (`CharacterState.sheetRows`). A montagem é uma só para os dois, e por isso a
// pergunta "o gesto decide sobre a mesma ficha que a tela desenha?" tem resposta por construção, e não por
// cuidado: o que difere é de onde as linhas vêm, nunca o que se faz com elas.
//
// A costura é uma struct, e não uma interface com um método por tabela: a interface teria o tamanho da lista de
// tabelas, e cada produtor a escreveria inteira do mesmo jeito.

// sheetRows são as linhas de uma ficha, cada lista na ordem em que a ficha as desenha.
type sheetRows struct {
	Character          sqlcgen.Character
	LevelChoices       []sqlcgen.CharacterLevelChoice
	Races              []string
	GrantedPowers      []string
	Expertises         []sqlcgen.ListExpertisesByCharacterRow
	Items              []sqlcgen.ListItemsByCharacterRow
	Enchants           []sqlcgen.EnchantsOfCharacterRow
	Oversized          []int64
	ItemChoices        []sqlcgen.CharacterItemChoice
	ImprovementChoices []sqlcgen.CharacterItemImprovementChoice
	MadeByOwner        []int64
	Doses              []sqlcgen.DosesOfCharacterRow
	Spells             []sqlcgen.ListSpellsByCharacterRow
	Effects            []sqlcgen.ListActiveEffectsByCharacterRow
	CastAugments       []sqlcgen.EffectCastAugment
	Charges            []sqlcgen.EffectCharge
	Conditionals       []string
	Conditions         []string
	PowerUses          []sqlcgen.ListCharacterPowerUsesRow
	Stances            []sqlcgen.ListCharacterStancesRow
	Mount              []string
	WildShape          []sqlcgen.GetCharacterWildShapeRow
	Primal             []sqlcgen.GetCharacterWildShapePrimalRow
	Damage             sqlcgen.CharacterDamage
}

// tableRowsOf lê das tabelas as linhas da ficha `c`.
func tableRowsOf(ctx context.Context, q *sqlcgen.Queries, c sqlcgen.Character) (sheetRows, error) {
	rows := sheetRows{Character: c}
	steps := rowSteps{verb: "ler", characterID: c.ID}
	read := steps.read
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
	return rows, steps.err
}

// rowSteps roda as leituras das linhas em ordem e para na primeira que falha, dizendo qual foi: os dois
// produtores leem uma lista atrás da outra, e cada `if err != nil` repetido esconderia a lista.
type rowSteps struct {
	verb        string
	characterID int64
	err         error
}

func (r *rowSteps) read(what string, step func() error) {
	if r.err != nil {
		return
	}
	if err := step(); err != nil {
		r.err = fmt.Errorf("%s %s da ficha %d: %w", r.verb, what, r.characterID, err)
	}
}

// ClassesOf são as classes da ficha `characterID` e o nível de cada uma, lidas das tabelas: o que a tela que só
// mostra "Guerreiro 3 / Ladino 2" pede, sem montar a ficha inteira. A conta é a do agregado (`classesOf`).
//
//	classes, err := sheet.ClassesOf(ctx, q, characterID)
func ClassesOf(ctx context.Context, q *sqlcgen.Queries, characterID int64) ([]ClassDTO, error) {
	levelChoices, err := q.ListLevelChoicesByCharacter(ctx, characterID)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas de nível da ficha %d: %w", characterID, err)
	}
	return classesOf(levelChoices), nil
}

// ClassesOfMany são as classes de cada ficha pedida, numa leitura só, para a tela que lista um grupo.
//
//	classes, err := sheet.ClassesOfMany(ctx, q, ids)
func ClassesOfMany(ctx context.Context, q *sqlcgen.Queries, characterIDs []int64) (map[int64][]ClassDTO, error) {
	levelChoices, err := q.ListLevelChoicesByCharacters(ctx, characterIDs)
	if err != nil {
		return nil, fmt.Errorf("ler as escolhas de nível de %d fichas: %w", len(characterIDs), err)
	}
	choicesByCharacter := map[int64][]sqlcgen.CharacterLevelChoice{}
	for _, row := range levelChoices {
		choicesByCharacter[row.Characterid] = append(choicesByCharacter[row.Characterid], row)
	}
	classes := make(map[int64][]ClassDTO, len(choicesByCharacter))
	for id, choices := range choicesByCharacter {
		classes[id] = classesOf(choices)
	}
	return classes, nil
}

// classesOf são as classes da ficha e o nível de cada uma, contados nas escolhas de nível de classe. A ordem é a
// da entrada na classe: o menor nível em que ela aparece, e o menor id no empate (a escolha sem nível, de antes
// das escolhas por nível, vai por último).
func classesOf(levelChoices []sqlcgen.CharacterLevelChoice) []ClassDTO {
	type entry struct {
		class           ClassDTO
		minLevel, minID int64
	}
	var entries []entry
	for _, choice := range levelChoices {
		if choice.Kind != "class" {
			continue
		}
		level := int64(1_000_000)
		if choice.Level.Valid {
			level = choice.Level.Int64
		}
		at := slices.IndexFunc(entries, func(e entry) bool { return e.class.ClassName == choice.Ref })
		if at < 0 {
			entries = append(entries, entry{class: ClassDTO{ClassName: choice.Ref}, minLevel: level, minID: choice.ID})
			at = len(entries) - 1
		}
		entries[at].class.Level++
		entries[at].minLevel = min(entries[at].minLevel, level)
		entries[at].minID = min(entries[at].minID, choice.ID)
	}
	slices.SortFunc(entries, func(a, b entry) int {
		return cmp.Or(cmp.Compare(a.minLevel, b.minLevel), cmp.Compare(a.minID, b.minID))
	})
	var classes []ClassDTO
	for _, e := range entries {
		classes = append(classes, e.class)
	}
	return classes
}

// LoadRebuilt monta o agregado da ficha `characterID` a partir da ficha refeita da linha do tempo, que é o que o
// gesto decide: a montagem é a mesma do `Load`, e só as linhas vêm de outro produtor.
//
//	dto, err := sheet.LoadRebuilt(ctx, q, catalogs, characterID)
func LoadRebuilt(ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64) (CharacterDTO, error) {
	_, dto, err := Rebuilt(ctx, q, cat, characterID)
	return dto, err
}

// Rebuilt é a ficha refeita da linha do tempo e o agregado montado dela, para quem decide pelo agregado e grava
// pela mesma ficha refeita. O comando a pede antes de abrir a transação, e fora de uma as duas leituras vão pelo
// pool de leitura.
//
//	state, dto, err := sheet.Rebuilt(ctx, gestureTx.Queries(ctx), catalogs, characterID)
func Rebuilt(
	ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, characterID int64,
) (*CharacterState, CharacterDTO, error) {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return nil, CharacterDTO{}, err
	}
	rows, err := state.sheetRows()
	if err != nil {
		return nil, CharacterDTO{}, err
	}
	dto, err := assembled(ctx, q, cat, rows)
	return state, dto, err
}

// sheetRows são as linhas da ficha refeita, na ordem em que as consultas do `tableRowsOf` as devolvem: a ficha
// refeita guarda as linhas pela chave em TEXTO, e cada lista se reordena aqui.
//
// A lista vazia sai VAZIA, e não nula, como a do sqlc (`emit_empty_slices`): a montagem passa algumas adiante
// sem tocar, e o JSON da ficha distingue `[]` de `null`.
func (s *CharacterState) sheetRows() (sheetRows, error) {
	rows := sheetRows{
		Races: []string{}, GrantedPowers: []string{}, Enchants: []sqlcgen.EnchantsOfCharacterRow{},
		Oversized: []int64{}, MadeByOwner: []int64{}, Doses: []sqlcgen.DosesOfCharacterRow{}, Mount: []string{},
	}
	steps := rowSteps{verb: "refazer", characterID: s.ID}
	read := steps.read
	read("a linha da ficha", func() (e error) { rows.Character, e = s.character(); return })
	read("as escolhas de nível", func() (e error) { rows.LevelChoices, e = s.LevelChoices(); return })
	read("as raças", func() error {
		races, e := rowsOf[sqlcgen.CharacterRace](s, "character_races")
		slices.SortFunc(races, func(a, b sqlcgen.CharacterRace) int { return cmp.Compare(a.ID, b.ID) })
		for _, race := range races {
			rows.Races = append(rows.Races, race.Race)
		}
		return e
	})
	read("os poderes concedidos", func() error {
		powers, e := s.GrantedPowers()
		for _, power := range powers {
			rows.GrantedPowers = append(rows.GrantedPowers, power.Powerid)
		}
		return e
	})
	read("as perícias", func() (e error) {
		rows.Expertises, e = sortedRowsOf(s, "character_expertises", func(a, b sqlcgen.ListExpertisesByCharacterRow) int {
			return strings.Compare(a.Name, b.Name)
		})
		return
	})
	read("os itens", func() (e error) {
		rows.Items, e = sortedRowsOf(s, "character_items", func(a, b sqlcgen.ListItemsByCharacterRow) int {
			return cmp.Compare(a.ID, b.ID)
		})
		return
	})
	read("os encantos", func() error {
		enchants, e := rowsOf[sqlcgen.CharacterItemEnchant](s, "character_item_enchants")
		if e != nil {
			return e
		}
		choices, e := rowsOf[sqlcgen.CharacterItemEnchantChoice](s, "character_item_enchant_choices")
		for _, enchant := range enchants {
			row := sqlcgen.EnchantsOfCharacterRow{Itemid: enchant.Itemid, Enchantid: enchant.Enchantid}
			for _, choice := range choices {
				if choice.Itemid == enchant.Itemid && choice.Enchantid == enchant.Enchantid {
					row.Choice = sql.NullString{String: choice.Choice, Valid: true}
				}
			}
			rows.Enchants = append(rows.Enchants, row)
		}
		slices.SortFunc(rows.Enchants, func(a, b sqlcgen.EnchantsOfCharacterRow) int {
			return cmp.Or(cmp.Compare(a.Itemid, b.Itemid), strings.Compare(a.Enchantid, b.Enchantid))
		})
		return e
	})
	read("as armas maiores", func() error {
		oversized, e := rowsOf[sqlcgen.CharacterOversizedWeapon](s, "character_oversized_weapons")
		for _, row := range oversized {
			rows.Oversized = append(rows.Oversized, row.Itemid)
		}
		return e
	})
	read("as escolhas dos itens", func() (e error) {
		rows.ItemChoices, e = sortedRowsOf[sqlcgen.CharacterItemChoice](s, "character_item_choices", nil)
		return
	})
	read("as escolhas das melhorias", func() (e error) {
		rows.ImprovementChoices, e = sortedRowsOf[sqlcgen.CharacterItemImprovementChoice](
			s, "character_item_improvement_choices", nil)
		return
	})
	read("os itens feitos pelo dono", func() error {
		made, e := rowsOf[sqlcgen.CharacterItemMadeByOwner](s, "character_item_made_by_owner")
		for _, row := range made {
			rows.MadeByOwner = append(rows.MadeByOwner, row.Itemid)
		}
		return e
	})
	read("as doses", func() error {
		doses, e := rowsOf[sqlcgen.CharacterItemDose](s, "character_item_doses")
		slices.SortFunc(doses, func(a, b sqlcgen.CharacterItemDose) int { return cmp.Compare(a.ID, b.ID) })
		for _, dose := range doses {
			rows.Doses = append(rows.Doses, sqlcgen.DosesOfCharacterRow{Itemid: dose.Itemid, Catalogid: dose.Catalogid})
		}
		return e
	})
	read("as magias", func() (e error) {
		rows.Spells, e = sortedRowsOf(s, "character_spells", func(a, b sqlcgen.ListSpellsByCharacterRow) int {
			return cmp.Or(strings.Compare(a.Learnedat, b.Learnedat), cmp.Compare(a.ID, b.ID))
		})
		return
	})
	read("os efeitos", func() (e error) {
		rows.Effects, e = s.ActiveEffects()
		return
	})
	read("as conjurações dos efeitos", func() (e error) {
		// Sem reordenar, e as cargas também não: a montagem as lê por efeito, num mapa.
		rows.CastAugments, e = rowsOf[sqlcgen.EffectCastAugment](s, "effect_cast_augments")
		return
	})
	read("as cargas dos efeitos", func() (e error) {
		rows.Charges, e = rowsOf[sqlcgen.EffectCharge](s, "effect_charges")
		return
	})
	read("os situacionais", func() (e error) { rows.Conditionals, e = s.ConditionalsOn(); return })
	read("as condições", func() (e error) { rows.Conditions, e = s.ActiveConditions(); return })
	// Os usos e as posturas saem na ordem da chave, que é a do `ORDER BY` da consulta deles.
	read("os usos de poder", func() (e error) {
		rows.PowerUses, e = rowsOf[sqlcgen.ListCharacterPowerUsesRow](s, "character_power_uses")
		return
	})
	read("as posturas", func() (e error) {
		rows.Stances, e = rowsOf[sqlcgen.ListCharacterStancesRow](s, "character_stances")
		return
	})
	read("a montaria", func() error {
		riding, e := s.Riding()
		for _, row := range riding {
			rows.Mount = append(rows.Mount, row.Partner)
		}
		return e
	})
	read("a forma selvagem", func() (e error) {
		rows.WildShape, e = sortedRowsOf[sqlcgen.GetCharacterWildShapeRow](s, "character_wild_shape", nil)
		return
	})
	if len(rows.WildShape) > 0 {
		read("a forma primal", func() (e error) {
			rows.Primal, e = sortedRowsOf[sqlcgen.GetCharacterWildShapePrimalRow](s, "character_wild_shape_primal", nil)
			return
		})
	}
	read("o dano", func() (e error) { rows.Damage, e = s.damage(); return })
	return rows, steps.err
}

// sortedRowsOf são as linhas de `table` na ordem de `order` (nenhuma reordenação quando ela é nula).
func sortedRowsOf[Row any](s *CharacterState, table string, order func(a, b Row) int) ([]Row, error) {
	rows, err := rowsOf[Row](s, table)
	if err != nil {
		return nil, err
	}
	if order != nil {
		slices.SortFunc(rows, order)
	}
	return rows, nil
}
