package sheet

import (
	"context"
	"slices"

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

// SetAttributes grava os atributos `attrs` da ficha `row`.
func SetAttributes(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Character, attrs AttributesSet) error {
	if attrs == AttributesOf(row) {
		return nil
	}
	return recordCharacterFacts(ctx, q, row.ID, attrs)
}

// SetTibar grava o dinheiro `tibar` da ficha `row`.
func SetTibar(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Character, tibar float64) error {
	if tibar == row.Tibar {
		return nil
	}
	return recordCharacterFacts(ctx, q, row.ID, TibarSet{Tibar: tibar})
}

// SetProficiencies grava as categorias de proficiência `categories` da ficha `row`, sem repetidas e na ordem dada.
func SetProficiencies(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Character, categories []string) error {
	noRepeat := []string{}
	for _, category := range categories {
		if !slices.Contains(noRepeat, category) {
			noRepeat = append(noRepeat, category)
		}
	}
	if MarshalStrings(&noRepeat) == row.Proficiencies {
		return nil
	}
	return recordCharacterFacts(ctx, q, row.ID, ProficienciesSet{Proficiencies: noRepeat})
}

// SetSheetChoices grava as escolhas em coluna de `choices` que diferem das da ficha `row`.
func SetSheetChoices(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Character, choices SheetChoicesSet) error {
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
	return recordCharacterFacts(ctx, q, row.ID, changed)
}

// changedChoice é a escolha pedida, quando ela difere da gravada; a ausente ou igual não muda nada.
func changedChoice(asked *string, stored string) *string {
	if asked == nil || *asked == stored {
		return nil
	}
	return asked
}
