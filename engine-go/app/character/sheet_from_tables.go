package character

import (
	"context"
	"database/sql"
	"fmt"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
)

// A FICHA LIDA DAS TABELAS, que é o que a tela desenha. A que o comando decide vem da linha do tempo
// (`DecideOnSheet`), e as duas são a mesma `sheet.CharacterState`.
//
// As consultas são ESPECÍFICAS, e não as colunas do `sheetTables` lidas pelo esquema: este é o caminho mais quente do
// app, que corre a cada desenho da Mesa, e a leitura genérica custa mais que a consulta que o sqlc já traz pronta.

// tableSheets são as fichas de um grupo enquanto se leem, com o lugar de cada item.
type tableSheets struct {
	byID map[int64]*sheet.CharacterState
	// itemAt acha o item pelo id, para o que pende dele. O índice, e não o ponteiro: a lista cresce enquanto se lê.
	itemAt map[int64]itemPlace
}

type itemPlace struct {
	state *sheet.CharacterState
	at    int
}

func (t tableSheets) item(id int64) *sheet.CarriedItem {
	place, found := t.itemAt[id]
	if !found {
		// O item saiu entre uma leitura e outra. O que pendia dele não é de ninguém, e a escrita cai fora da ficha.
		return &sheet.CarriedItem{}
	}
	return &place.state.Items[place.at]
}

// sheet é a ficha `id`, com a mesma saída para a que saiu entre uma leitura e outra.
func (t tableSheets) sheet(id int64) *sheet.CharacterState {
	if state, found := t.byID[id]; found {
		return state
	}
	return &sheet.CharacterState{}
}

// readEach lê as linhas de uma consulta e põe cada uma na ficha.
func readEach[Row any](what string, rows []Row, err error, put func(Row)) error {
	if err != nil {
		return fmt.Errorf("ler %s: %w", what, err)
	}
	for _, row := range rows {
		put(row)
	}
	return nil
}

// firstError é o primeiro erro da lista de leituras, que correm em ordem e param nele.
func firstError(steps ...func() error) error {
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// sheetsWithPools lê das tabelas, em lote, o que decide o PV e o PM das fichas `rows`: os níveis, a raça, os poderes
// concedidos (a Bênção do Mana soma PM), os itens com o que pende deles e os efeitos (um bônus de Constituição de
// qualquer origem mexe no PV), e o dano. Uma consulta por relação, seja uma ficha ou um grupo.
func sheetsWithPools(
	ctx context.Context, q *sqlcgen.Queries, rows []sqlcgen.Character,
) (map[int64]*sheet.CharacterState, error) {
	read := tableSheets{byID: make(map[int64]*sheet.CharacterState, len(rows)), itemAt: map[int64]itemPlace{}}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
		read.byID[row.ID] = &sheet.CharacterState{CharacterRecord: recordOf(row)}
	}
	err := firstError(
		func() error {
			found, err := q.ListLevelChoicesByCharacters(ctx, ids)
			return readEach("as escolhas de nível", found, err, func(row sqlcgen.CharacterLevelChoice) {
				s := read.sheet(row.Characterid)
				s.LevelChoices = append(s.LevelChoices, levelChoiceOf(row))
			})
		},
		func() error {
			found, err := q.ListTrainingsByCharacters(ctx, ids)
			return readEach("o treinamento", found, err, func(row sqlcgen.ListTrainingsByCharactersRow) {
				read.sheet(row.Characterid).Training = &engine.Training{
					ClassName: row.Classname, HitPoints: row.Hitpoints, ManaPoints: row.Manapoints, Expertises: row.Expertises,
					Ability: row.Ability, ToChoose: row.Tochoose,
				}
			})
		},
		func() error {
			found, err := q.ListPicturesByCharacters(ctx, ids)
			return readEach("a imagem", found, err, func(row sqlcgen.CharacterPicture) {
				read.sheet(row.Characterid).Picture = &row.Pictureid
			})
		},
		func() error {
			found, err := q.ListPiecePicturesByCharacters(ctx, ids)
			return readEach("a imagem da peça", found, err, func(row sqlcgen.CharacterPiecePicture) {
				shown := &sheet.PiecePicture{PictureID: row.Pictureid}
				if row.Height.Valid {
					shown.Height = &row.Height.Float64
				}
				read.sheet(row.Characterid).PiecePicture = shown
			})
		},
		func() error {
			found, err := q.ListRacesByCharacters(ctx, ids)
			return readEach("as raças", found, err, func(row sqlcgen.CharacterRace) {
				s := read.sheet(row.Characterid)
				s.Races = append(s.Races, sheet.CharacterRace{ID: row.ID, Race: row.Race})
			})
		},
		func() error {
			found, err := q.ListGrantedPowersByCharacters(ctx, ids)
			return readEach("os poderes concedidos", found, err, func(row sqlcgen.CharacterGrantedPower) {
				s := read.sheet(row.Characterid)
				s.GrantedPowers = append(s.GrantedPowers, sheet.GrantedPower{ID: row.ID, PowerID: row.Powerid})
			})
		},
		func() error {
			found, err := q.ListItemsByCharacters(ctx, ids)
			return readEach("os itens", found, err, func(row sqlcgen.ListItemsByCharactersRow) {
				s := read.sheet(row.Characterid)
				read.itemAt[row.ID] = itemPlace{s, len(s.Items)}
				s.Items = append(s.Items, sheet.CarriedItem{
					ID: row.ID, CatalogID: dbvalue.NullToPtr(row.Catalogid), Name: row.Name, Quantity: row.Quantity,
					Slots: row.Slots, Equipped: dbvalue.NullToPtr(row.Equipped), Improvements: row.Improvements,
					Material: dbvalue.NullToPtr(row.Material), CreatedAt: row.Createdat,
				})
			})
		},
		func() error {
			found, err := q.EnchantsOfCharacters(ctx, ids)
			return readEach("os encantos", found, err, func(row sqlcgen.EnchantsOfCharactersRow) {
				item := read.item(row.Itemid)
				item.Enchants = append(item.Enchants,
					sheet.ItemEnchant{EnchantID: row.Enchantid, Choice: dbvalue.NullToPtr(row.Choice)})
			})
		},
		func() error {
			found, err := q.OversizedWeaponsOfCharacters(ctx, ids)
			return readEach("as armas maiores", found, err, func(row sqlcgen.OversizedWeaponsOfCharactersRow) {
				read.item(row.Itemid).Oversized = true
			})
		},
		func() error {
			found, err := q.ItemChoicesOfCharacters(ctx, ids)
			return readEach("as escolhas dos itens", found, err, func(row sqlcgen.ItemChoicesOfCharactersRow) {
				read.item(row.Itemid).Choice = &row.Choice
			})
		},
		func() error {
			found, err := q.ImprovementChoicesOfCharacters(ctx, ids)
			return readEach("as escolhas das melhorias", found, err, func(row sqlcgen.ImprovementChoicesOfCharactersRow) {
				item := read.item(row.Itemid)
				item.ImprovementChoices = append(item.ImprovementChoices,
					sheet.ImprovementChoice{ImprovementID: row.Improvementid, Choice: row.Choice})
			})
		},
		func() error {
			found, err := q.ItemsMadeByOwnerOfCharacters(ctx, ids)
			return readEach("os itens feitos pelo dono", found, err, func(row sqlcgen.ItemsMadeByOwnerOfCharactersRow) {
				read.item(row.Itemid).MadeByOwner = true
			})
		},
		func() error {
			found, err := q.ListActiveEffectsByCharacters(ctx, ids)
			return readEach("os efeitos", found, err, func(row sqlcgen.ActiveEffect) {
				s := read.sheet(row.Characterid)
				s.Effects = append(s.Effects, sheet.ActiveEffect{EffectRow: sheet.EffectRow{
					ID: row.ID, Source: row.Source, CatalogID: row.Catalogid, Scope: row.Scope, Modifiers: row.Modifiers,
					CreatedAt: row.Createdat,
				}})
			})
		},
		func() error {
			found, err := q.DamageOfCharacters(ctx, ids)
			return readEach("o dano", found, err, func(row sqlcgen.DamageOfCharactersRow) {
				damage := &read.sheet(row.Characterid).Damage
				damage.HpDamage, damage.MpSpent, damage.NonLethal = row.Hpdamage, row.Mpspent, row.Nonlethal
			})
		},
	)
	if err != nil {
		return nil, fmt.Errorf("ler das tabelas as fichas %v: %w", ids, err)
	}
	for _, state := range read.byID {
		state.Arrange()
	}
	return read.byID, nil
}

// sheetFromTables lê das tabelas a ficha INTEIRA da linha `c`: o que decide os poços, e o resto, que só a ficha usa.
func sheetFromTables(
	ctx context.Context, q *sqlcgen.Queries, c sqlcgen.Character,
) (*sheet.CharacterState, error) {
	sheets, err := sheetsWithPools(ctx, q, []sqlcgen.Character{c})
	if err != nil {
		return nil, err
	}
	state := sheets[c.ID]
	err = firstError(
		func() error {
			found, err := q.ListExpertisesByCharacter(ctx, c.ID)
			return readEach("as perícias", found, err, func(row sqlcgen.ListExpertisesByCharacterRow) {
				state.Expertises = append(state.Expertises, sheet.TrainedExpertise{
					ID: row.ID, Name: row.Name, Attribute: row.Attribute, Trained: row.Trained != 0, Custom: row.Custom != 0,
				})
			})
		},
		func() error {
			found, err := q.DosesOfCharacter(ctx, c.ID)
			return readEach("as doses", found, err, func(row sqlcgen.CharacterItemDose) {
				for i := range state.Items {
					if item := &state.Items[i]; item.ID == row.Itemid {
						item.Doses = append(item.Doses, sheet.WeaponDose{ID: row.ID, CatalogID: row.Catalogid})
					}
				}
			})
		},
		func() error {
			found, err := q.ListSpellsByCharacter(ctx, c.ID)
			return readEach("as magias", found, err, func(row sqlcgen.ListSpellsByCharacterRow) {
				state.Spells = append(state.Spells, sheet.SpellDTO{
					ID: row.ID, CatalogSpellID: row.Catalogspellid, Prepared: row.Prepared != 0, LearnedAt: row.Learnedat,
				})
			})
		},
		func() error {
			found, err := q.ListEffectCastAugmentsByCharacter(ctx, c.ID)
			return readEach("as conjurações dos efeitos", found, err, func(row sqlcgen.EffectCastAugment) {
				for i := range state.Effects {
					if state.Effects[i].ID == row.Effectid {
						state.Effects[i].Augments = &row.Augments
					}
				}
			})
		},
		func() error {
			found, err := q.ListEffectCastCatalystsByCharacter(ctx, c.ID)
			return readEach("os catalisadores dos efeitos", found, err, func(row sqlcgen.EffectCastCatalyst) {
				for i := range state.Effects {
					if state.Effects[i].ID == row.Effectid {
						state.Effects[i].Catalyst = &row.Catalogid
					}
				}
			})
		},
		func() error {
			found, err := q.ListEffectChargesByCharacter(ctx, c.ID)
			return readEach("as cargas dos efeitos", found, err, func(row sqlcgen.EffectCharge) {
				for i := range state.Effects {
					if state.Effects[i].ID == row.Effectid {
						state.Effects[i].Charges = &row.Remaining
					}
				}
			})
		},
		func() error {
			found, err := q.ListEffectPartnersByCharacter(ctx, c.ID)
			return readEach("os parceiros das magias", found, err, func(row sqlcgen.EffectPartner) {
				for i := range state.Effects {
					if effect := &state.Effects[i]; effect.ID == row.Effectid {
						effect.Partners = append(effect.Partners, engine.EffectPartner{
							Position: row.Position, Type: row.Type, Tier: row.Tier, SizeSteps: row.Sizesteps,
							MaxPmPenalty: row.Maxpmpenalty, SecondType: row.Secondtype, Variety: row.Variety, WithAlly: row.Withally,
							Raises: row.Raises,
						})
					}
				}
			})
		},
		func() (err error) { state.Conditionals, err = q.ListCharacterConditionals(ctx, c.ID); return err },
		func() (err error) { state.Conditions, err = q.ListCharacterActiveConditions(ctx, c.ID); return err },
		func() error {
			found, err := q.ListCharacterPowerUses(ctx, c.ID)
			return readEach("os usos de poder", found, err, func(row sqlcgen.ListCharacterPowerUsesRow) {
				state.PowerUses = append(state.PowerUses, sheet.PowerUseDTO{PowerID: row.Powerid, Scope: row.Scope, Used: row.Used})
			})
		},
		func() error {
			found, err := q.ListCharacterStances(ctx, c.ID)
			return readEach("as posturas", found, err, func(row sqlcgen.ListCharacterStancesRow) {
				state.Stances = append(state.Stances, sheet.StanceDTO{PowerID: row.Powerid, Steps: row.Steps, PmPaid: row.Pmpaid})
			})
		},
		func() error {
			found, err := q.ListPartnerLoansByCharacter(ctx, c.ID)
			return readEach("os parceiros passados", found, err, func(row sqlcgen.CharacterPartnerLoan) {
				state.Loans = append(state.Loans, partnerLoanFrom(row))
			})
		},
		func() error {
			found, err := q.GetCharacterMount(ctx, c.ID)
			return readEach("a montaria", found, err, func(row sqlcgen.GetCharacterMountRow) {
				state.Riding = &sheet.Mounted{Partner: row.Partner, PresenceEffectID: nullableID(row.Presenceeffectid)}
			})
		},
		func() error {
			found, err := q.GetCharacterWildShape(ctx, c.ID)
			return readEach("a forma selvagem", found, err, func(row sqlcgen.GetCharacterWildShapeRow) {
				state.WildShape = &sheet.WildShapeTaken{
					Form: row.Form, Tier: row.Tier, DamageType: row.Damagetype, Movement: row.Movement, PmPaid: row.Pmpaid,
				}
			})
		},
		func() error {
			if state.WildShape == nil {
				return nil
			}
			found, err := q.GetCharacterWildShapePrimal(ctx, c.ID)
			return readEach("a forma primal", found, err, func(row sqlcgen.GetCharacterWildShapePrimalRow) {
				state.WildShape.Second, state.WildShape.WeaponFrom, state.WildShape.SizeFrom =
					row.Secondform, row.Weaponfrom, row.Sizefrom
			})
		},
	)
	if err != nil {
		return nil, fmt.Errorf("ler das tabelas a ficha %d: %w", c.ID, err)
	}
	state.Arrange()
	return state, nil
}

// recordOf são os campos da ficha que moram na linha dela.
func recordOf(c sqlcgen.Character) sheet.CharacterRecord {
	return sheet.CharacterRecord{
		ID: c.ID, OwnerID: c.Ownerid, Name: c.Name, Origin: c.Origin, God: dbvalue.NullToPtr(c.God), Tibar: c.Tibar,
		Level: c.Level, Attributes: sheet.AttributesSet{
			Strength: c.Strength, Dexterity: c.Dexterity, Constitution: c.Constitution, Intelligence: c.Intelligence,
			Wisdom: c.Wisdom, Charisma: c.Charisma,
		},
		Size: c.Size, Displacement: c.Displacement, Proficiencies: c.Proficiencies,
		RaceAbilityChoices: c.Raceabilitychoices, RaceAttributeChoices: c.Raceattributechoices,
		SecondaryRaceChoices: c.Secondaryracechoices, OriginChoices: c.Originchoices, ClassChoices: c.Classchoices,
		CreatedAt: c.Createdat, UpdatedAt: c.Updatedat, SourceCharacterID: nullableID(c.SourceCharacterId),
		CampaignID: nullableID(c.CampaignId),
	}
}

func levelChoiceOf(row sqlcgen.CharacterLevelChoice) sheet.LevelChoiceDTO {
	return sheet.LevelChoiceDTO{
		ID: row.ID, Level: row.Level.Int64, Kind: row.Kind, Ref: row.Ref, Pick: row.Pick, Estimated: row.Estimated != 0,
	}
}

// nullableID é o id da coluna que pode não apontar para nada.
func nullableID(id sql.NullInt64) *int64 {
	if !id.Valid {
		return nil
	}
	return &id.Int64
}
