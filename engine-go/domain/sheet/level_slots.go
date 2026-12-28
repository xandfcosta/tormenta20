package sheet

import (
	"slices"

	"t20engine/domain/book"
)

// levelSlots são as vagas de poder dos níveis do personagem enquanto o `situate` põe cada escolha numa delas.
type levelSlots struct {
	rows, levels, automatic []LevelChoiceDTO
	// open são os níveis que dão vaga, do mais baixo ao mais alto.
	open []LevelChoiceDTO
	// last é o último nível do personagem, onde fica quem não coube em vaga nenhuma.
	last int64
}

// levelSlotsOf abre as vagas de `levels`: cada classe dá uma por nível, a partir do 2º dela (p33). As `rows` são as
// escolhas a situar, e `place` escreve o nível nelas.
func levelSlotsOf(rows, levels, automatic []LevelChoiceDTO) *levelSlots {
	slots := &levelSlots{rows: rows, levels: levels, automatic: automatic, last: max(int64(len(levels)), 1)}
	count := map[string]int{}
	for _, level := range levels {
		count[level.Ref]++
		if count[level.Ref] >= levelWithPowerFirst {
			slots.open = append(slots.open, level)
		}
	}
	return slots
}

// place põe a escolha `i` na vaga mais baixa a partir de `floor` em que ela cabe. O poder de classe cabe nos níveis da
// classe dele, e o geral em qualquer um; com os da classe ocupados, um geral que esteja num deles cede o lugar. A ficha
// antiga, com mais poderes do que a classe dá, usa a vaga livre que houver.
func (s *levelSlots) place(i int, floor int64) {
	row := &s.rows[i]
	class := book.ClassPowers()[row.Ref].ClassName
	level := s.freeFor(*row, class, floor)
	if level == 0 && class != "" {
		level = s.makeRoom(class, floor)
	}
	if level == 0 {
		level = s.freeFor(*row, "", floor)
	}
	if level == 0 {
		level = s.last
	}
	row.Level = level
}

// freeFor é a vaga livre mais baixa a partir de `floor` nos níveis de `class`, ou de qualquer classe com ela vazia;
// zero quando não há. O Aumento de Atributo prefere um patamar em que o atributo dele ainda não foi escolhido (p38).
func (s *levelSlots) freeFor(row LevelChoiceDTO, class string, floor int64) int64 {
	first := int64(0)
	for _, slot := range s.open {
		if slot.Level < floor || class != "" && slot.Ref != class || s.occupantOf(slot.Level) >= 0 {
			continue
		}
		if !isAttributeIncrease(row) || !s.tierHasIncrease(slot.Level, row.Pick) {
			return slot.Level
		}
		if first == 0 {
			first = slot.Level
		}
	}
	return first
}

// occupantOf é o índice da escolha que ocupa a vaga do nível, ou -1.
func (s *levelSlots) occupantOf(level int64) int {
	return slices.IndexFunc(s.rows, func(row LevelChoiceDTO) bool { return row.Level == level && consumesSlot(row) })
}

func (s *levelSlots) tierHasIncrease(level int64, attribute string) bool {
	tier, _ := characterTier(level)
	return slices.ContainsFunc(s.rows, func(row LevelChoiceDTO) bool {
		other, _ := characterTier(row.Level)
		return row.Level > 0 && isAttributeIncrease(row) && row.Pick == attribute && other == tier
	})
}

// makeRoom esvazia um nível de `class` levando o que o ocupa, e não é dela, para uma vaga livre em que ele cabe. Zero
// quando ninguém pode sair.
func (s *levelSlots) makeRoom(class string, floor int64) int64 {
	for _, slot := range s.open {
		if slot.Ref != class || slot.Level < floor {
			continue
		}
		at := s.occupantOf(slot.Level)
		if at < 0 {
			continue
		}
		occupant := s.rows[at]
		own := book.ClassPowers()[occupant.Ref].ClassName
		if own == class {
			continue
		}
		lowest, _ := floorOf(occupant, s.rows, s.levels, s.automatic)
		target := s.freeFor(occupant, own, lowest)
		if target == 0 || s.askedBefore(occupant.Ref, target) {
			continue
		}
		s.rows[at].Level = target
		// O que segue o poder, como a opção escolhida nele, é situado de novo atrás dele.
		for k := range s.rows {
			if s.rows[k].Ref == occupant.Ref && !consumesSlot(s.rows[k]) {
				s.rows[k].Level = 0
			}
		}
		return slot.Level
	}
	return 0
}

// askedBefore diz se um poder já situado até `level` pede o poder `ref`: levá-lo para lá inverteria os dois.
func (s *levelSlots) askedBefore(ref string, level int64) bool {
	return slices.ContainsFunc(s.rows, func(row LevelChoiceDTO) bool {
		return row.Level > 0 && row.Level <= level && slices.ContainsFunc(prerequisitesOf(row.Ref), func(asked book.PowerPrerequisite) bool {
			return asked.ID == ref || slices.Contains(asked.IDs, ref)
		})
	})
}

// consumesSlot diz se a linha ocupa uma vaga. No poder repetível, quem ocupa é cada escolha, e
// a linha do poder segue a primeira delas: é a conta do `UsedPowerSlots`.
func consumesSlot(row LevelChoiceDTO) bool {
	if row.Kind == LevelKindPower {
		return !isRepeatablePower(row.Ref)
	}
	return row.Kind == LevelKindPick && isRepeatablePower(row.Ref)
}

func isRepeatablePower(id string) bool {
	power, chooses := book.PowerWithChoice(id)
	return chooses && power.Choice.Repeatable
}

func isAttributeIncrease(row LevelChoiceDTO) bool {
	if row.Kind != LevelKindPick {
		return false
	}
	power, chooses := book.PowerWithChoice(row.Ref)
	return chooses && power.Name == attributeIncreasePower
}
