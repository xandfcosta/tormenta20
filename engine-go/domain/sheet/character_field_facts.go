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

// SetAttribute decide o valor livre do atributo `key`.
//
// A escolha é livre (p17), e a única recusa é a Inteligência que ficaria abaixo das perícias escolhidas no
// Especialista (p73). A Constituição mexe no PV máximo: o máximo é derivado e o atual é `máximo − dano`,
// então o teto se move sozinho, e quem chega a 0 ou menos cai (p236) pela mesma regra da queda de nível
// (`Decision.FollowMaximumChange`).
//
// Os outros cinco atributos saem da ficha refeita, e não da linha que a tela leu: a tela lê antes, e outra aba
// pode ter mudado um deles no meio.
//
//	err := d.SetAttribute(&dto, "constitution", 3)
func (d *Decision) SetAttribute(dto *CharacterDTO, key string, value int) error {
	attrs := AttributesOfSheet(*dto)
	if err := attrs.Set(key, int64(value)); err != nil {
		return err
	}
	projected := *dto
	attrs.Spread(&projected)
	if err := KeepsChosenExpertises(*dto, attrs.Spread); err != nil {
		return err
	}
	if err := d.recordAttributesSet(attrs); err != nil {
		return err
	}
	return d.FollowMaximumChange(*dto, projected)
}

// recordAttributesSet decide os atributos `attrs` da ficha, quando diferem dos da ficha refeita.
func (d *Decision) recordAttributesSet(attrs AttributesSet) error {
	row, err := d.sheet.character()
	if err != nil || attrs == AttributesOf(row) {
		return err
	}
	return d.add(attrs)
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
