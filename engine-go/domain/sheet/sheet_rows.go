package sheet

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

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
	var err error
	read := func(what string, step func() error) {
		if err == nil {
			if stepErr := step(); stepErr != nil {
				err = fmt.Errorf("ler %s da ficha %d: %w", what, c.ID, stepErr)
			}
		}
	}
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
	return rows, err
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
