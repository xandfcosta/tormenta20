package sheet

import (
	"fmt"
	"slices"

	"t20engine/domain/book"
	"t20engine/domain/engine"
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

func (f AttributesSet) applyTo(s *CharacterState) error {
	s.Attributes = f
	return nil
}

// TibarSet é o dinheiro da ficha como ficou.
type TibarSet struct {
	Tibar float64 `json:"tibar"`
}

func (TibarSet) FactKind() string { return "tibar-set" }

func (f TibarSet) applyTo(s *CharacterState) error {
	s.Tibar = f.Tibar
	return nil
}

// PictureSet é a imagem do personagem como ficou, pelo id dela; nula, ele volta ao monograma.
type PictureSet struct {
	Picture *string `json:"picture"`
}

func (PictureSet) FactKind() string { return "picture-set" }

func (f PictureSet) applyTo(s *CharacterState) error {
	s.Picture = f.Picture
	return nil
}

// PiecePicture é a imagem que só a peça do personagem mostra. Com altura ela é um boneco, em pé e sem borda.
type PiecePicture struct {
	PictureID string `json:"pictureId"`
	// Height é a posição na faixa de altura do tamanho, de 0 a 1, ou nula com a borda.
	Height *float64 `json:"height,omitempty"`
}

// PiecePictureSet é a imagem da peça como ficou; nula, a peça volta a mostrar a da ficha.
type PiecePictureSet struct {
	PiecePicture *PiecePicture `json:"piecePicture"`
}

func (PiecePictureSet) FactKind() string { return "piece-picture-set" }

func (f PiecePictureSet) applyTo(s *CharacterState) error {
	s.PiecePicture = f.PiecePicture
	return nil
}

// ProficienciesSet são as categorias de proficiência como ficaram, sem repetidas.
type ProficienciesSet struct {
	Proficiencies []string `json:"proficiencies"`
}

func (ProficienciesSet) FactKind() string { return "proficiencies-set" }

func (f ProficienciesSet) applyTo(s *CharacterState) error {
	s.Proficiencies = MarshalStrings(&f.Proficiencies)
	return nil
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

func (f SheetChoicesSet) applyTo(s *CharacterState) error {
	for _, choice := range []struct {
		asked *string
		field *string
	}{
		{f.OriginChoices, &s.OriginChoices}, {f.ClassChoices, &s.ClassChoices},
		{f.RaceAbilityChoices, &s.RaceAbilityChoices}, {f.RaceAttributeChoices, &s.RaceAttributeChoices},
		{f.SecondaryRaceChoices, &s.SecondaryRaceChoices},
	} {
		if choice.asked != nil {
			*choice.field = *choice.asked
		}
	}
	if f.God != nil {
		s.God = f.God
	}
	return nil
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
	if attrs == d.sheet.Attributes {
		return nil
	}
	return d.add(attrs)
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
	if MarshalStrings(&noRepeat) == d.sheet.Proficiencies {
		return nil
	}
	return d.add(ProficienciesSet{Proficiencies: noRepeat})
}
