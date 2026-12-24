package sheet

import (
	"cmp"
	"slices"
)

// ClassesFrom são as classes da ficha e o nível de cada uma, contados nas escolhas de nível de classe. A ordem é a
// da entrada na classe: o menor nível em que ela aparece, e o menor id no empate (a escolha sem nível, de antes
// das escolhas por nível, vai por último).
func ClassesFrom(levelChoices []LevelChoiceDTO) []ClassDTO {
	type entry struct {
		class           ClassDTO
		minLevel, minID int64
	}
	var entries []entry
	for _, choice := range levelChoices {
		if choice.Kind != LevelKindClass {
			continue
		}
		level := choice.Level
		if level == 0 {
			level = 1_000_000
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
