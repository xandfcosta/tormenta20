package sheet

import (
	"context"
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// OS FATOS DOS CAMPOS DA FICHA: os atributos, o dinheiro, as proficiências e as escolhas que moram em coluna. Cada
// decisor recebe a linha que o gesto já leu e grava só o que mudou; o valor igual ao gravado não é fato. A regra —
// o que o livro deixa mudar, e a conta do dinheiro — fica com quem chama.

// AttributesSet são os seis atributos como ficaram.
type AttributesSet struct {
	Strength     int64 `json:"strength"`
	Dexterity    int64 `json:"dexterity"`
	Constitution int64 `json:"constitution"`
	Intelligence int64 `json:"intelligence"`
	Wisdom       int64 `json:"wisdom"`
	Charisma     int64 `json:"charisma"`
}

func (AttributesSet) FactKind() string { return "attributes-set" }

func (f AttributesSet) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{characterPatch(id, map[string]any{
		"strength": f.Strength, "dexterity": f.Dexterity, "constitution": f.Constitution,
		"intelligence": f.Intelligence, "wisdom": f.Wisdom, "charisma": f.Charisma,
	})}
}

// TibarSet é o dinheiro da ficha como ficou.
type TibarSet struct {
	Tibar float64 `json:"tibar"`
}

func (TibarSet) FactKind() string { return "tibar-set" }

func (f TibarSet) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{characterPatch(id, map[string]any{"tibar": f.Tibar})}
}

// ProficienciesSet são as categorias de proficiência como ficaram, sem repetidas.
type ProficienciesSet struct {
	Proficiencies []string `json:"proficiencies"`
}

func (ProficienciesSet) FactKind() string { return "proficiencies-set" }

func (f ProficienciesSet) rowChanges(id int64) []db.RowChange {
	return []db.RowChange{characterPatch(id, map[string]any{"proficiencies": MarshalStrings(&f.Proficiencies)})}
}

// SheetChoicesSet são as escolhas em coluna que o gesto mudou — o texto que o forjador guarda de cada uma, e o deus
// da devoção. A ausente não mudou.
type SheetChoicesSet struct {
	OriginChoices        *string `json:"originChoices,omitempty"`
	ClassChoices         *string `json:"classChoices,omitempty"`
	RaceAbilityChoices   *string `json:"raceAbilityChoices,omitempty"`
	RaceAttributeChoices *string `json:"raceAttributeChoices,omitempty"`
	SecondaryRaceChoices *string `json:"secondaryRaceChoices,omitempty"`
	God                  *string `json:"god,omitempty"`
}

func (SheetChoicesSet) FactKind() string { return "sheet-choices-set" }

func (f SheetChoicesSet) rowChanges(id int64) []db.RowChange {
	columns := map[string]any{}
	for column, value := range map[string]*string{
		"originChoices": f.OriginChoices, "classChoices": f.ClassChoices, "raceAbilityChoices": f.RaceAbilityChoices,
		"raceAttributeChoices": f.RaceAttributeChoices, "secondaryRaceChoices": f.SecondaryRaceChoices, "god": f.God,
	} {
		if value != nil {
			columns[column] = *value
		}
	}
	return []db.RowChange{characterPatch(id, columns)}
}

func characterPatch(id int64, columns map[string]any) db.RowChange {
	return db.PatchRow("characters", map[string]any{"id": id}, columns)
}

// AttributesOf são os atributos gravados na linha, para quem muda um deles.
//
//	attrs := sheet.AttributesOf(row)
//	attrs.Strength = 3
func AttributesOf(row sqlcgen.Character) AttributesSet {
	return AttributesSet{Strength: row.Strength, Dexterity: row.Dexterity, Constitution: row.Constitution,
		Intelligence: row.Intelligence, Wisdom: row.Wisdom, Charisma: row.Charisma}
}

// AttributesOfSheet são os atributos do agregado, para quem muda um deles.
//
//	attrs := sheet.AttributesOfSheet(dto)
//	err := attrs.Set("constitution", 3)
func AttributesOfSheet(dto CharacterDTO) AttributesSet {
	return AttributesSet{Strength: dto.Strength, Dexterity: dto.Dexterity, Constitution: dto.Constitution,
		Intelligence: dto.Intelligence, Wisdom: dto.Wisdom, Charisma: dto.Charisma}
}

// Set muda o atributo `key`, pela chave do livro (`engine.AttributeKeys`), e recusa a chave que não é uma das seis.
func (a *AttributesSet) Set(key string, value int64) error {
	fields := map[string]*int64{
		"strength": &a.Strength, "dexterity": &a.Dexterity, "constitution": &a.Constitution,
		"intelligence": &a.Intelligence, "wisdom": &a.Wisdom, "charisma": &a.Charisma,
	}
	field, known := fields[key]
	if !known {
		return fmt.Errorf("atributo %q não existe: são os seis do livro (%v)", key, engine.AttributeKeys)
	}
	*field = value
	return nil
}

// Spread põe os atributos no agregado `dto`, para medir o que a mudança faz antes de decidi-la.
func (a AttributesSet) Spread(dto *CharacterDTO) {
	dto.Strength, dto.Dexterity, dto.Constitution = a.Strength, a.Dexterity, a.Constitution
	dto.Intelligence, dto.Wisdom, dto.Charisma = a.Intelligence, a.Wisdom, a.Charisma
}

// SetAttributes decide os atributos `attrs` da ficha, quando diferem dos da ficha refeita.
func (d *Decision) SetAttributes(attrs AttributesSet) error {
	row, err := d.sheet.character()
	if err != nil || attrs == AttributesOf(row) {
		return err
	}
	return d.add(attrs)
}

// SetTibar grava o dinheiro `tibar` da ficha, quando difere do da ficha refeita.
func SetTibar(ctx context.Context, q *sqlcgen.Queries, characterID int64, tibar float64) error {
	state, row, err := characterRowOf(ctx, q, characterID)
	if err != nil || tibar == row.Tibar {
		return err
	}
	return recordCharacterFacts(ctx, q, state, TibarSet{Tibar: tibar})
}

// SetProficiencies grava as categorias de proficiência, dentro da transação de quem chama. Ver
// `Decision.SetProficiencies`.
func SetProficiencies(ctx context.Context, q *sqlcgen.Queries, characterID int64, categories []string) error {
	return decideAndRecord(ctx, q, characterID, func(d *Decision) error { return d.SetProficiencies(categories) })
}

// SetProficiencies decide as categorias de proficiência, sem repetidas, quando diferem das gravadas.
//
// Uma categoria fora do catálogo não é erro do JOGADOR: a tela só oferece o que o catálogo tem. É o guarda contra a
// tela e a validação divergirem, e por isso a mensagem NOMEIA as desconhecidas — quem vai lê-la é quem mexeu no
// código.
func (d *Decision) SetProficiencies(categories []string) error {
	var unknown []string
	noRepeat := []string{}
	for _, category := range categories {
		if !book.IsProficiencyCategory(category) {
			unknown = append(unknown, category)
		}
		if !slices.Contains(noRepeat, category) {
			noRepeat = append(noRepeat, category)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("proficiência fora do catálogo: %v", unknown)
	}
	row, err := d.sheet.character()
	if err != nil || MarshalStrings(&noRepeat) == row.Proficiencies {
		return err
	}
	return d.add(ProficienciesSet{Proficiencies: noRepeat})
}

// SetSheetChoices grava as escolhas em coluna de `choices` que diferem das da ficha refeita.
func SetSheetChoices(ctx context.Context, q *sqlcgen.Queries, characterID int64, choices SheetChoicesSet) error {
	state, row, err := characterRowOf(ctx, q, characterID)
	if err != nil {
		return err
	}
	changed := SheetChoicesSet{
		OriginChoices:        changedChoice(choices.OriginChoices, row.Originchoices),
		ClassChoices:         changedChoice(choices.ClassChoices, row.Classchoices),
		RaceAbilityChoices:   changedChoice(choices.RaceAbilityChoices, row.Raceabilitychoices),
		RaceAttributeChoices: changedChoice(choices.RaceAttributeChoices, row.Raceattributechoices),
		SecondaryRaceChoices: changedChoice(choices.SecondaryRaceChoices, row.Secondaryracechoices),
		God:                  changedChoice(choices.God, row.God.String),
	}
	// O deus nulo e o vazio são coisas diferentes na coluna: o vazio pedido sobre o nulo gravado é mudança.
	if choices.God != nil && !row.God.Valid {
		changed.God = choices.God
	}
	if changed == (SheetChoicesSet{}) {
		return nil
	}
	return recordCharacterFacts(ctx, q, state, changed)
}

// characterRowOf é a ficha refeita e a linha de `characters` dela, que os campos da ficha comparam.
func characterRowOf(ctx context.Context, q *sqlcgen.Queries, characterID int64) (*CharacterState, sqlcgen.Character, error) {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return nil, sqlcgen.Character{}, err
	}
	row, err := state.character()
	return state, row, err
}

// changedChoice é a escolha pedida, quando ela difere da gravada; a ausente ou igual não muda nada.
func changedChoice(asked *string, stored string) *string {
	if asked == nil || *asked == stored {
		return nil
	}
	return asked
}
