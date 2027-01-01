package character

import (
	"cmp"
	"encoding/json"
	"fmt"
	"iter"
	"maps"
	"slices"

	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db"
)

// A FICHA NAS TABELAS: o único lugar que sabe em que tabela e em que coluna mora cada campo da `sheet.CharacterState`.
//
// O fato só muda a ficha em memória. Para gravar, a ficha de ANTES e a de DEPOIS viram linhas aqui, e as que diferem são
// as que se escrevem (`sheetChanges`): o fato não diz de novo o que as tabelas ganham, e não há como as duas
// aplicações dele divergirem.
//
// Cada coluna é dita UMA vez, ligada ao campo que a guarda, e a mesma ligação serve às duas direções: a ficha que vira
// linha e a linha que vira ficha (`sheetFromRows`). Uma lista por direção deixaria a coluna nova entrar numa e faltar na
// outra. A que faltar nas duas o `TestEverySheetColumnHasAField` acusa.

// fields são as colunas de uma linha, pelo nome do esquema, cada uma com o ENDEREÇO do campo que a guarda.
type fields map[string]any

// sheetTable é uma tabela da ficha.
type sheetTable struct {
	name string
	key  []string
	// rows são as linhas que a ficha tem nesta tabela.
	rows func(*sheet.CharacterState) iter.Seq[fields]
	// open abre na ficha o lugar da linha gravada `row`, e devolve os campos a preencher.
	open func(state *sheet.CharacterState, row storedRow) (fields, error)
}

// sheetTables são as tabelas da ficha, o pai antes dos filhos: é a ordem de pôr, e a de apagar é a contrária.
var sheetTables = []sheetTable{
	oneOf(theSheet, "characters", []string{"id"},
		func(*sheet.CharacterState) bool { return true }, func(*sheet.CharacterState) {},
		func(s *sheet.CharacterState) fields {
			return fields{
				"id": &s.ID, "ownerId": &s.OwnerID, "name": &s.Name, "origin": &s.Origin, "god": &s.God, "tibar": &s.Tibar,
				"level": &s.Level, "strength": &s.Attributes.Strength, "dexterity": &s.Attributes.Dexterity,
				"constitution": &s.Attributes.Constitution, "intelligence": &s.Attributes.Intelligence,
				"wisdom": &s.Attributes.Wisdom, "charisma": &s.Attributes.Charisma, "size": &s.Size,
				"displacement": &s.Displacement, "proficiencies": &s.Proficiencies,
				"raceAbilityChoices": &s.RaceAbilityChoices, "raceAttributeChoices": &s.RaceAttributeChoices,
				"secondaryRaceChoices": &s.SecondaryRaceChoices, "originChoices": &s.OriginChoices,
				"classChoices": &s.ClassChoices, "createdAt": &s.CreatedAt, "updatedAt": &s.UpdatedAt,
				"sourceCharacterId": &s.SourceCharacterID, "campaignId": &s.CampaignID,
			}
		}),
	listOf(theSheet, "character_races", []string{"id"},
		func(s *sheet.CharacterState) *[]sheet.CharacterRace { return &s.Races },
		func(s *sheet.CharacterState, r *sheet.CharacterRace) fields {
			return fields{"id": &r.ID, "characterId": &s.ID, "race": &r.Race}
		}),
	listOf(theSheet, "character_granted_powers", []string{"id"},
		func(s *sheet.CharacterState) *[]sheet.GrantedPower { return &s.GrantedPowers },
		func(s *sheet.CharacterState, p *sheet.GrantedPower) fields {
			return fields{"id": &p.ID, "characterId": &s.ID, "powerId": &p.PowerID}
		}),
	listOf(theSheet, "character_level_choices", []string{"id"},
		func(s *sheet.CharacterState) *[]sheet.LevelChoiceDTO { return &s.LevelChoices },
		func(s *sheet.CharacterState, c *sheet.LevelChoiceDTO) fields {
			return fields{
				"id": &c.ID, "characterId": &s.ID, "level": zeroIsNull{&c.Level}, "kind": &c.Kind, "ref": &c.Ref,
				"pick": &c.Pick, "estimated": &c.Estimated,
			}
		}),
	listOf(theSheet, "character_expertises", []string{"id"},
		func(s *sheet.CharacterState) *[]sheet.TrainedExpertise { return &s.Expertises },
		func(s *sheet.CharacterState, e *sheet.TrainedExpertise) fields {
			return fields{
				"id": &e.ID, "characterId": &s.ID, "name": &e.Name, "attribute": &e.Attribute, "trained": &e.Trained,
				"custom": &e.Custom,
			}
		}),
	listOf(theSheet, "character_spells", []string{"id"},
		func(s *sheet.CharacterState) *[]sheet.SpellDTO { return &s.Spells },
		func(s *sheet.CharacterState, sp *sheet.SpellDTO) fields {
			return fields{
				"id": &sp.ID, "characterId": &s.ID, "catalogSpellId": &sp.CatalogSpellID, "prepared": &sp.Prepared,
				"learnedAt": &sp.LearnedAt,
			}
		}),
	listOf(theSheet, "character_items", []string{"id"},
		func(s *sheet.CharacterState) *[]sheet.CarriedItem { return &s.Items },
		func(s *sheet.CharacterState, i *sheet.CarriedItem) fields {
			return fields{
				"id": &i.ID, "characterId": &s.ID, "catalogId": &i.CatalogID, "name": &i.Name, "quantity": &i.Quantity,
				"slots": &i.Slots, "equipped": &i.Equipped, "improvements": &i.Improvements, "material": &i.Material,
				"createdAt": &i.CreatedAt,
			}
		}),
	oneOf(eachItem, "character_item_choices", []string{"itemId"},
		func(i *sheet.CarriedItem) bool { return i.Choice != nil }, func(i *sheet.CarriedItem) { i.Choice = new(string) },
		func(i *sheet.CarriedItem) fields { return fields{"itemId": &i.ID, "choice": i.Choice} }),
	oneOf(eachItem, "character_oversized_weapons", []string{"itemId"},
		func(i *sheet.CarriedItem) bool { return i.Oversized }, func(i *sheet.CarriedItem) { i.Oversized = true },
		func(i *sheet.CarriedItem) fields { return fields{"itemId": &i.ID} }),
	oneOf(eachItem, "character_item_made_by_owner", []string{"itemId"},
		func(i *sheet.CarriedItem) bool { return i.MadeByOwner }, func(i *sheet.CarriedItem) { i.MadeByOwner = true },
		func(i *sheet.CarriedItem) fields { return fields{"itemId": &i.ID} }),
	listOf(eachItem, "character_item_improvement_choices", []string{"itemId", "improvementId"},
		func(i *sheet.CarriedItem) *[]sheet.ImprovementChoice { return &i.ImprovementChoices },
		func(i *sheet.CarriedItem, c *sheet.ImprovementChoice) fields {
			return fields{"itemId": &i.ID, "improvementId": &c.ImprovementID, "choice": &c.Choice}
		}),
	listOf(eachItem, "character_item_doses", []string{"id"},
		func(i *sheet.CarriedItem) *[]sheet.WeaponDose { return &i.Doses },
		func(i *sheet.CarriedItem, d *sheet.WeaponDose) fields {
			return fields{"id": &d.ID, "itemId": &i.ID, "catalogId": &d.CatalogID}
		}),
	listOf(eachItem, "character_item_enchants", []string{"itemId", "enchantId"},
		func(i *sheet.CarriedItem) *[]sheet.ItemEnchant { return &i.Enchants },
		func(i *sheet.CarriedItem, e *sheet.ItemEnchant) fields {
			return fields{"itemId": &i.ID, "enchantId": &e.EnchantID}
		}),
	oneOf(eachEnchant, "character_item_enchant_choices", []string{"itemId", "enchantId"},
		func(e *enchantOnItem) bool { return e.Choice != nil }, func(e *enchantOnItem) { e.Choice = new(string) },
		func(e *enchantOnItem) fields {
			return fields{"itemId": &e.item.ID, "enchantId": &e.EnchantID, "choice": e.Choice}
		}),
	listOf(theSheet, "active_effects", []string{"id"},
		func(s *sheet.CharacterState) *[]sheet.ActiveEffect { return &s.Effects },
		func(s *sheet.CharacterState, e *sheet.ActiveEffect) fields {
			return fields{
				"id": &e.ID, "characterId": &s.ID, "source": &e.Source, "catalogId": &e.CatalogID, "scope": &e.Scope,
				"modifiers": &e.Modifiers, "createdAt": &e.CreatedAt,
			}
		}),
	oneOf(eachEffect, "effect_cast_augments", []string{"effectId"},
		func(e *sheet.ActiveEffect) bool { return e.Augments != nil },
		func(e *sheet.ActiveEffect) { e.Augments = new(string) },
		func(e *sheet.ActiveEffect) fields { return fields{"effectId": &e.ID, "augments": e.Augments} }),
	oneOf(eachEffect, "effect_cast_catalysts", []string{"effectId"},
		func(e *sheet.ActiveEffect) bool { return e.Catalyst != nil },
		func(e *sheet.ActiveEffect) { e.Catalyst = new(string) },
		func(e *sheet.ActiveEffect) fields { return fields{"effectId": &e.ID, "catalogId": e.Catalyst} }),
	oneOf(eachEffect, "effect_charges", []string{"effectId"},
		func(e *sheet.ActiveEffect) bool { return e.Charges != nil }, func(e *sheet.ActiveEffect) { e.Charges = new(int64) },
		func(e *sheet.ActiveEffect) fields { return fields{"effectId": &e.ID, "remaining": e.Charges} }),
	listOf(eachEffect, "effect_partners", []string{"effectId", "position"},
		func(e *sheet.ActiveEffect) *[]engine.EffectPartner { return &e.Partners },
		func(e *sheet.ActiveEffect, p *engine.EffectPartner) fields {
			return fields{
				"effectId": &e.ID, "position": &p.Position, "type": &p.Type, "tier": &p.Tier, "sizeSteps": &p.SizeSteps,
				"maxPmPenalty": &p.MaxPmPenalty, "secondType": &p.SecondType, "variety": &p.Variety, "withAlly": &p.WithAlly,
				"raises": &p.Raises,
			}
		}),
	// A montaria aponta para o efeito que a mantém, e vem depois dele.
	oneOf(theSheet, "character_riding", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.Riding != nil },
		func(s *sheet.CharacterState) { s.Riding = &sheet.Mounted{} },
		func(s *sheet.CharacterState) fields {
			return fields{
				"characterId": &s.ID, "partner": &s.Riding.Partner, "presenceEffectId": &s.Riding.PresenceEffectID,
			}
		}),
	// O parceiro passado aponta para o efeito que o trouxe, e vem depois dele.
	listOf(theSheet, "character_partner_loans", []string{"id"},
		func(s *sheet.CharacterState) *[]engine.PartnerLoan { return &s.Loans },
		func(s *sheet.CharacterState, l *engine.PartnerLoan) fields {
			return fields{
				"id": &l.ID, "characterId": &s.ID, "partner": &l.Partner, "effectId": zeroIsNull{&l.EffectID},
				"allyId": &l.AllyID, "allyName": &l.AllyName, "lenderName": &l.LenderName,
				"scope": &l.Scope, "lent": &l.Lent,
			}
		}),
	listOf(theSheet, "character_conditionals", []string{"characterId", "conditionalId"},
		func(s *sheet.CharacterState) *[]string { return &s.Conditionals },
		func(s *sheet.CharacterState, key *string) fields {
			return fields{"characterId": &s.ID, "conditionalId": key}
		}),
	listOf(theSheet, "character_active_conditions", []string{"characterId", "conditionId"},
		func(s *sheet.CharacterState) *[]string { return &s.Conditions },
		func(s *sheet.CharacterState, id *string) fields {
			return fields{"characterId": &s.ID, "conditionId": id}
		}),
	listOf(theSheet, "character_power_uses", []string{"characterId", "powerId", "scope"},
		func(s *sheet.CharacterState) *[]sheet.PowerUseDTO { return &s.PowerUses },
		func(s *sheet.CharacterState, u *sheet.PowerUseDTO) fields {
			return fields{"characterId": &s.ID, "powerId": &u.PowerID, "scope": &u.Scope, "used": &u.Used}
		}),
	listOf(theSheet, "character_stances", []string{"characterId", "powerId"},
		func(s *sheet.CharacterState) *[]sheet.StanceDTO { return &s.Stances },
		func(s *sheet.CharacterState, st *sheet.StanceDTO) fields {
			return fields{"characterId": &s.ID, "powerId": &st.PowerID, "steps": &st.Steps, "pmPaid": &st.PmPaid}
		}),
	oneOf(theSheet, "character_pictures", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.Picture != nil },
		func(s *sheet.CharacterState) { s.Picture = new(string) },
		func(s *sheet.CharacterState) fields { return fields{"characterId": &s.ID, "pictureId": s.Picture} }),
	oneOf(theSheet, "character_piece_pictures", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.PiecePicture != nil },
		func(s *sheet.CharacterState) { s.PiecePicture = &sheet.PiecePicture{} },
		func(s *sheet.CharacterState) fields {
			return fields{"characterId": &s.ID, "pictureId": &s.PiecePicture.PictureID, "height": &s.PiecePicture.Height}
		}),
	oneOf(theSheet, "character_training", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.Training != nil },
		func(s *sheet.CharacterState) { s.Training = &engine.Training{} },
		func(s *sheet.CharacterState) fields {
			return fields{
				"characterId": &s.ID, "className": &s.Training.ClassName, "hitPoints": &s.Training.HitPoints,
				"manaPoints": &s.Training.ManaPoints, "expertises": &s.Training.Expertises, "ability": &s.Training.Ability,
			}
		}),
	oneOf(theSheet, "character_training_to_choose", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.Training != nil && s.Training.ToChoose > 0 },
		func(*sheet.CharacterState) {},
		func(s *sheet.CharacterState) fields {
			return fields{"characterId": &s.ID, "benefits": &s.Training.ToChoose}
		}),
	oneOf(theSheet, "character_wild_shape", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.WildShape != nil },
		func(s *sheet.CharacterState) { s.WildShape = &sheet.WildShapeTaken{} },
		func(s *sheet.CharacterState) fields {
			return fields{
				"characterId": &s.ID, "form": &s.WildShape.Form, "tier": &s.WildShape.Tier,
				"damageType": &s.WildShape.DamageType, "movement": &s.WildShape.Movement, "pmPaid": &s.WildShape.PmPaid,
			}
		}),
	oneOf(eachWildShape, "character_wild_shape_primal", []string{"characterId"},
		func(w *shapeOnSheet) bool { return w.Second != "" }, func(*shapeOnSheet) {},
		func(w *shapeOnSheet) fields {
			return fields{
				"characterId": &w.state.ID, "secondForm": &w.Second, "weaponFrom": &w.WeaponFrom, "sizeFrom": &w.SizeFrom,
			}
		}),
	// A ficha intacta não tem linha: só quem apanhou tem registro.
	oneOf(theSheet, "character_damage", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.Damage.HpDamage != 0 || s.Damage.MpSpent != 0 },
		func(*sheet.CharacterState) {},
		func(s *sheet.CharacterState) fields {
			return fields{"characterId": &s.ID, "hpDamage": &s.Damage.HpDamage, "mpSpent": &s.Damage.MpSpent}
		}),
	oneOf(theSheet, "character_nonlethal_damage", []string{"characterId"},
		func(s *sheet.CharacterState) bool { return s.Damage.NonLethal != 0 }, func(*sheet.CharacterState) {},
		func(s *sheet.CharacterState) fields {
			return fields{"characterId": &s.ID, "amount": &s.Damage.NonLethal}
		}),
}

// storedRow é uma linha gravada, com o valor de cada coluna em JSON.
type storedRow map[string]json.RawMessage

func (r storedRow) text() string {
	text, _ := json.Marshal(r)
	return string(text)
}

// zeroIsNull é o número cujo zero a coluna guarda como NULL: o nível da escolha que ainda não foi situada.
type zeroIsNull struct{ number *int64 }

// columnValue é o que a coluna guarda do campo. A lista de tipos é fechada, e o campo de outro tipo recusa.
func columnValue(field any) (any, error) {
	switch f := field.(type) {
	case *int64:
		return *f, nil
	case *float64:
		return *f, nil
	case *string:
		return *f, nil
	case *bool:
		if *f {
			return int64(1), nil
		}
		return int64(0), nil
	case **string:
		if *f == nil {
			return nil, nil
		}
		return **f, nil
	case **int64:
		if *f == nil {
			return nil, nil
		}
		return **f, nil
	case **float64:
		if *f == nil {
			return nil, nil
		}
		return **f, nil
	case zeroIsNull:
		if *f.number == 0 {
			return nil, nil
		}
		return *f.number, nil
	}
	return nil, fmt.Errorf("a ficha não sabe gravar um campo %T numa coluna", field)
}

// readColumn põe no campo o que a coluna guarda.
func readColumn(field any, stored json.RawMessage) error {
	switch f := field.(type) {
	case *bool:
		var number int64
		err := json.Unmarshal(stored, &number)
		*f = number != 0
		return err
	case zeroIsNull:
		return json.Unmarshal(stored, f.number)
	}
	return json.Unmarshal(stored, field)
}

// sheetRow é uma linha da ficha: a chave e as colunas, com os valores como a tabela os guarda.
type sheetRow struct {
	key, columns map[string]any
}

// rowsOf são as linhas da ficha em `table`, pela chave em JSON (as colunas em ordem alfabética).
func (table sheetTable) rowsOf(state *sheet.CharacterState) (map[string]sheetRow, error) {
	out := map[string]sheetRow{}
	for row := range table.rows(state) {
		columns := make(map[string]any, len(row))
		for column, field := range row {
			value, err := columnValue(field)
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", table.name, column, err)
			}
			columns[column] = value
		}
		key := make(map[string]any, len(table.key))
		for _, column := range table.key {
			key[column] = columns[column]
		}
		text, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		out[string(text)] = sheetRow{key: key, columns: columns}
	}
	return out, nil
}

// sheetChanges são as mudanças de linha que levam as tabelas da ficha `before` à ficha `after`: a linha que saiu, a que
// entrou, e só as colunas que mudaram na que ficou. Os filhos se apagam antes do pai, e se põem depois dele.
func sheetChanges(before, after *sheet.CharacterState) ([]db.RowChange, error) {
	var gone, came []db.RowChange
	for _, table := range sheetTables {
		had, err := table.rowsOf(before)
		if err != nil {
			return nil, err
		}
		has, err := table.rowsOf(after)
		if err != nil {
			return nil, err
		}
		for _, key := range slices.Sorted(maps.Keys(had)) {
			if _, stays := has[key]; !stays {
				gone = append(gone, db.DeleteRow(table.name, had[key].key))
			}
		}
		for _, key := range slices.Sorted(maps.Keys(has)) {
			row := has[key]
			old, existed := had[key]
			if !existed {
				came = append(came, db.PutRow(table.name, row.columns, table.key...))
				continue
			}
			moved := map[string]any{}
			for column, value := range row.columns {
				if old.columns[column] != value {
					moved[column] = value
				}
			}
			if len(moved) > 0 {
				came = append(came, db.PatchRow(table.name, row.key, moved))
			}
		}
	}
	slices.Reverse(gone)
	return append(gone, came...), nil
}

// sheetToRows é a ficha inteira como linhas, em ordem de tabela e de chave: a mesma ficha dá sempre as mesmas linhas. É
// a forma em que o retrato a grava.
func sheetToRows(state *sheet.CharacterState) ([]db.Row, error) {
	var out []db.Row
	for _, table := range slices.SortedFunc(slices.Values(sheetTables), func(a, b sheetTable) int {
		return cmp.Compare(a.name, b.name)
	}) {
		rows, err := table.rowsOf(state)
		if err != nil {
			return nil, err
		}
		for _, key := range slices.Sorted(maps.Keys(rows)) {
			columns, err := json.Marshal(rows[key].columns)
			if err != nil {
				return nil, err
			}
			out = append(out, db.Row{Table: table.name, Key: json.RawMessage(key), Row: columns})
		}
	}
	return out, nil
}

// sheetFromRows é a ficha que as linhas gravadas dizem. A tabela e a coluna que a ficha não conhece recusam: ignoradas,
// o que elas guardavam sumiria da ficha sem ninguém saber.
func sheetFromRows(rows []db.Row) (*sheet.CharacterState, error) {
	byTable := map[string][]storedRow{}
	for _, row := range rows {
		var columns storedRow
		if err := json.Unmarshal(row.Row, &columns); err != nil {
			return nil, fmt.Errorf("ler a linha %s de %s: %w", row.Row, row.Table, err)
		}
		byTable[row.Table] = append(byTable[row.Table], columns)
	}
	if n := len(byTable["characters"]); n != 1 {
		return nil, fmt.Errorf("a ficha inteira traz %d linhas de characters, e tem de trazer uma", n)
	}
	state := &sheet.CharacterState{}
	for _, table := range sheetTables {
		for _, row := range byTable[table.name] {
			columns, err := table.open(state, row)
			if err != nil {
				return nil, fmt.Errorf("pôr na ficha uma linha de %s: %w", table.name, err)
			}
			for column, stored := range row {
				field, known := columns[column]
				if !known {
					return nil, fmt.Errorf("a coluna %s.%s não tem campo na ficha: ligue-a em `sheetTables`", table.name, column)
				}
				if err := readColumn(field, stored); err != nil {
					return nil, fmt.Errorf("ler %s.%s (%s): %w", table.name, column, stored, err)
				}
			}
		}
		delete(byTable, table.name)
	}
	for table := range byTable {
		return nil, fmt.Errorf("a tabela %s não é da ficha: ligue-a em `sheetTables`", table)
	}
	state.Arrange()
	return state, nil
}
