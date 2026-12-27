package sheet

import "t20engine/domain/book"

// ClassSlots são as vagas de poder de uma classe da ficha e quantas estão ocupadas. Granted é a parte de Used que um
// poder concedido além da devoção ocupa (p124).
type ClassSlots struct {
	ClassName string
	Slots     int
	Used      int
	Granted   int
}

func (c ClassSlots) free() int { return max(c.Slots-c.Used, 0) }

// ClassPowerSlots reparte entre as classes as vagas que a ficha ocupa: o poder de classe fica na dela, e o geral e o
// concedido a mais, que cabem na vaga de qualquer uma (p33, p124), preenchem as que sobram, na ordem das classes. O
// poder que não cabe na própria classe também vai para as que sobram, porque a recusa olha a soma (`chosenFitPowers`).
//
//	// Guerreiro 4 e Bardo 3, com três poderes de guerreiro
//	ClassPowerSlots(dto) // [{Guerreiro 3 3} {Bardo 2 0}]
func ClassPowerSlots(dto CharacterDTO) []ClassSlots {
	classes := make([]ClassSlots, 0, len(dto.Classes))
	at := map[string]int{}
	for i, class := range dto.Classes {
		classes = append(classes, ClassSlots{ClassName: class.ClassName, Slots: SlotsOfClass(dto, class)})
		at[class.ClassName] = i
	}
	if len(classes) == 0 {
		return classes
	}
	picks := PowerPicks(dto.PowerChoices)
	anywhere := 0
	for _, id := range UnmarshalStrings(dto.ClassPowers) {
		taken := slotsTakenBy(dto, id, picks[id])
		if i, ofAClass := at[book.ClassPowers()[id].ClassName]; ofAClass {
			own := min(taken, classes[i].free())
			classes[i].Used += own
			taken -= own
		}
		anywhere += taken
	}
	fillFreeSlots(classes, anywhere, func(class *ClassSlots, n int) { class.Used += n })
	fillFreeSlots(classes, ExtraGrantedPowers(dto), func(class *ClassSlots, n int) { class.Used += n; class.Granted += n })
	return classes
}

// fillFreeSlots ocupa `count` vagas livres, na ordem das classes. O que não cabe em nenhuma fica na primeira: a ficha
// antiga pode ter mais do que cabe, e a conta tem de mostrá-lo.
func fillFreeSlots(classes []ClassSlots, count int, occupy func(class *ClassSlots, n int)) {
	for i := range classes {
		fits := min(count, classes[i].free())
		occupy(&classes[i], fits)
		count -= fits
	}
	occupy(&classes[0], count)
}
