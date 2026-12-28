package sheet

import (
	"fmt"

	"t20engine/domain/book"
)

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
// poder que não cabe na própria classe também vai para as que sobram: a ficha antiga pode tê-lo, e a recusa
// (`powersFitTheirClasses`) só olha a próxima escolha.
//
//	// Guerreiro 4 e Bardo 3, com três poderes de guerreiro
//	ClassPowerSlots(dto) // [{Guerreiro 3 3} {Bardo 2 0}]
func ClassPowerSlots(dto CharacterDTO) []ClassSlots {
	classes := make([]ClassSlots, 0, len(dto.Classes))
	if len(dto.Classes) == 0 {
		return classes
	}
	taken := slotsTakenByClass(dto)
	for _, class := range dto.Classes {
		slots := SlotsOfClass(dto, class)
		used := min(taken[class.ClassName], slots)
		taken[class.ClassName] -= used
		classes = append(classes, ClassSlots{ClassName: class.ClassName, Slots: slots, Used: used})
	}
	anywhere := 0
	for _, left := range taken {
		anywhere += left
	}
	fillFreeSlots(classes, anywhere, func(class *ClassSlots, n int) { class.Used += n })
	fillFreeSlots(classes, ExtraGrantedPowers(dto), func(class *ClassSlots, n int) { class.Used += n; class.Granted += n })
	return classes
}

// slotsTakenByClass são as vagas que os poderes escolhidos de cada classe ocupam, com os gerais na chave vazia.
func slotsTakenByClass(dto CharacterDTO) map[string]int {
	picks := PowerPicks(dto.PowerChoices)
	taken := map[string]int{}
	for _, id := range UnmarshalStrings(dto.ClassPowers) {
		taken[book.ClassPowers()[id].ClassName] += slotsTakenBy(dto, id, picks[id])
	}
	return taken
}

// powersFitTheirClasses recusa o poder de classe que ocuparia a vaga de outra: o livro deixa trocar o poder de classe
// por um GERAL (p33), e não pelo de outra classe (decisão do dono).
func powersFitTheirClasses(dto CharacterDTO) error {
	taken := slotsTakenByClass(dto)
	for _, class := range dto.Classes {
		if slots := SlotsOfClass(dto, class); taken[class.ClassName] > slots {
			return fmt.Errorf("são %d poderes de %s para %s da classe: na vaga de outra só cabe um poder dela ou um geral",
				taken[class.ClassName], class.ClassName, writtenSlots(slots))
		}
	}
	return nil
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
