package sheet

import (
	"slices"
)

// AS ESCOLHAS DA FICHA, ESCRITAS PELA DECISÃO. Os gestos da aba Poderes mudam a ficha que a decisão remonta, a
// ficha inteira passa pela conferência do livro (`changeChoices`), e o que mudou vira fato aqui
// (`WriteChoices`). A bancada e a semente escrevem pela mesma porta, sem a conferência: elas montam fichas que um
// gesto sozinho não monta.

// ChoiceWrite são as escolhas da ficha que um gesto escreve, e NULO quer dizer "não mexa nesta". Os poderes e as
// escolhas deles são as linhas por nível; o resto são as colunas da ficha e os poderes concedidos.
type ChoiceWrite struct {
	ClassPowers          *string
	OriginChoices        *string
	ClassChoices         *string
	RaceAbilityChoices   *string
	RaceAttributeChoices *string
	PowerChoices         *string
	SecondaryRaceChoices *string
	God                  *string
	// GrantedPowers são os poderes concedidos, pelo id do catálogo e na ordem da escolha, que o motor e o acervo da
	// tela seguem; nulo é escolha que não muda, e vazio é escolha que fica vazia.
	GrantedPowers *[]string
}

// WriteChoices escreve as escolhas de `write` que diferem das da ficha, e situa as escolhas de nível no fim, como
// todo gesto que muda escolha. Não confere o livro: quem confere é o gesto (`changeChoices`).
//
// O pedido VAZIO não é fato, nem situação: dizer que a ficha mudou quando ela não mudou faria a Mesa repedi-la.
//
//	err := decision.WriteChoices(sheet.ChoiceWrite{God: &god})
func (d *Decision) WriteChoices(write ChoiceWrite) error {
	if write == (ChoiceWrite{}) {
		return nil
	}
	if err := d.setSheetChoices(SheetChoicesSet{
		OriginChoices: write.OriginChoices, ClassChoices: write.ClassChoices,
		RaceAbilityChoices: write.RaceAbilityChoices, RaceAttributeChoices: write.RaceAttributeChoices,
		SecondaryRaceChoices: write.SecondaryRaceChoices, God: write.God,
	}); err != nil {
		return err
	}
	if write.GrantedPowers != nil {
		if err := d.setGrantedPowers(*write.GrantedPowers); err != nil {
			return err
		}
	}
	if err := d.setPowerChoices(write.ClassPowers, write.PowerChoices); err != nil {
		return err
	}
	return d.PlaceLevelChoices()
}

// changeChoices é o funil dos gestos de escolha: `change` muda a ficha remontada, a ficha inteira passa pela
// conferência do livro, e o que mudou é escrito. A recusa de `change` sai antes de conferir ou escrever qualquer
// coisa.
//
// A conferência vale sobre o RESULTADO, e não sobre a diferença (`WithChoicesValid`), e por isso olha a ficha que
// `change` deixou — a perícia que a escolha treina já treinada, por exemplo —, mas só as escolhas viram fato.
func (d *Decision) changeChoices(change func(*CharacterDTO) error) (CharacterDTO, error) {
	before, err := d.Sheet()
	if err != nil {
		return CharacterDTO{}, err
	}
	after := before
	if err := change(&after); err != nil {
		return after, err
	}
	if err := WithChoicesValid(after); err != nil {
		return after, err
	}
	return after, d.WriteChoices(choicesChanged(before, after))
}

// choicesChanged são as escolhas de `after` que diferem das de `before`.
func choicesChanged(before, after CharacterDTO) ChoiceWrite {
	var write ChoiceWrite
	changed := func(was, is string) *string {
		if was == is {
			return nil
		}
		return &is
	}
	write.ClassPowers = changed(before.ClassPowers, after.ClassPowers)
	write.OriginChoices = changed(before.OriginChoices, after.OriginChoices)
	write.ClassChoices = changed(before.ClassChoices, after.ClassChoices)
	write.RaceAbilityChoices = changed(before.RaceAbilityChoices, after.RaceAbilityChoices)
	write.PowerChoices = changed(before.PowerChoices, after.PowerChoices)
	write.RaceAttributeChoices = changed(before.RaceAttributeChoices, after.RaceAttributeChoices)
	write.SecondaryRaceChoices = changed(before.SecondaryRaceChoices, after.SecondaryRaceChoices)
	if !samePointedText(before.God, after.God) {
		write.God = after.God
	}
	if !slices.Equal(before.GodPowers, after.GodPowers) {
		powers := after.GodPowers
		write.GrantedPowers = &powers
	}
	return write
}

// samePointedText compara o TEXTO de dois campos opcionais, que ponteiro nenhum diz.
func samePointedText(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// setSheetChoices escreve as escolhas em coluna de `choices` que diferem das da ficha.
func (d *Decision) setSheetChoices(choices SheetChoicesSet) error {
	row, err := d.sheet.character()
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
	return d.add(changed)
}

// changedChoice é a escolha pedida, quando ela difere da gravada; a ausente ou igual não muda nada.
func changedChoice(asked *string, stored string) *string {
	if asked == nil || *asked == stored {
		return nil
	}
	return asked
}

// setGrantedPowers escreve os poderes concedidos `powers`, na ordem dada e sem repetidos. O conjunto igual ao da
// ficha, na mesma ordem, não é fato, e não carimba a ficha.
func (d *Decision) setGrantedPowers(powers []string) error {
	var chosen []string
	for _, power := range powers {
		if !slices.Contains(chosen, power) {
			chosen = append(chosen, power)
		}
	}
	granted, err := d.sheet.GrantedPowers()
	if err != nil {
		return err
	}
	held := make([]string, len(granted))
	for i, power := range granted {
		held[i] = power.Powerid
	}
	if slices.Equal(held, chosen) {
		return nil
	}
	fact := GrantedPowersSet{Powers: []GrantedPower{}}
	for _, power := range chosen {
		fact.Powers = append(fact.Powers, GrantedPower{ID: d.newID(), PowerID: power})
	}
	return d.add(fact)
}

// setPowerChoices escreve os poderes e as escolhas deles que diferem das linhas por nível (`DiffChoiceBlobs`). A
// linha nova nasce sem nível, e a situação a põe no dela; nada mudado não é fato.
func (d *Decision) setPowerChoices(classPowers, powerChoices *string) error {
	rows, err := d.sheet.LevelChoices()
	if err != nil {
		return err
	}
	diff := DiffChoiceBlobs(LevelChoicesFrom(rows), classPowers, powerChoices)
	if len(diff.RemoveIDs) == 0 && len(diff.Add) == 0 {
		return nil
	}
	return d.add(PowerChoicesSet{RemovedIDs: diff.RemoveIDs, Added: d.newLevelChoiceRows(diff.Add)})
}

// newLevelChoiceRows dá às escolhas novas os ids da decisão, na ordem delas.
func (d *Decision) newLevelChoiceRows(choices []LevelChoiceDTO) []LevelChoiceRow {
	if len(choices) == 0 {
		return nil
	}
	rows := make([]LevelChoiceRow, len(choices))
	for i, choice := range choices {
		rows[i] = LevelChoiceRow{ID: d.newID(), Level: choice.Level, Kind: choice.Kind, Ref: choice.Ref,
			Pick: choice.Pick, Estimated: choice.Estimated}
	}
	return rows
}
