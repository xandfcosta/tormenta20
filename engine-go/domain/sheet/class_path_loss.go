package sheet

// lostPath é o caminho que a classe `class` perde ao descer para o nível `target`: o do 5º nível do Paladino e do
// Cavaleiro. Guardado, ele fazia a ficha recusar toda escolha seguinte.
func lostPath(dto CharacterDTO, class string, target int64) (ChoiceOption, bool) {
	chosen := ClassChoiceSelections(dto)[class].Path
	if chosen == "" || len(LevelPaths(class, target)) > 0 {
		return ChoiceOption{}, false
	}
	for _, option := range classPaths[class].Options {
		if option.Value == chosen {
			return option, true
		}
	}
	return ChoiceOption{Value: chosen, Label: chosen}, true
}

// closePath apaga o caminho escolhido da classe `class`.
func (d *Decision) closePath(blob, class string) error {
	closed := withClassPath(blob, class, "")
	return d.setSheetChoices(SheetChoicesSet{ClassChoices: &closed})
}
