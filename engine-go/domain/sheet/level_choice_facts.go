package sheet

import (
	"cmp"
	"fmt"
	"slices"
)

// OS FATOS DAS ESCOLHAS DE NÍVEL: um por gesto, com o nome do jogo — a classe que entra, sobe ou desce e sai, o
// nível descido, a escolha trocada, as escolhas de poder —, e o da SITUAÇÃO, que recalcula pelo catálogo o nível de
// cada escolha e as automáticas, depois de todo gesto e no boot. Cada um leva as linhas com o id que ganharam, e o
// de classe e de nível leva o nível da ficha como ficou. A regra — o que o livro deixa escolher e trocar — fica com
// quem planeja (`SwapLevelChoice`, `LastLevelOf`, `DiffChoiceBlobs`, `PlanLevelRows`).

// LevelChoiceRow é uma escolha de nível como a linha a guarda. Nível zero é a escolha ainda sem nível.
type LevelChoiceRow struct {
	ID        int64  `json:"id"`
	Level     int64  `json:"level,omitempty"`
	Kind      string `json:"kind"`
	Ref       string `json:"ref"`
	Pick      string `json:"pick,omitempty"`
	Estimated bool   `json:"estimated,omitempty"`
}

// LevelChoicePlaced é a escolha que a situação pôs em outro nível.
type LevelChoicePlaced struct {
	ID    int64 `json:"id"`
	Level int64 `json:"level,omitempty"`
}

// ClassEntered é a classe nova, com a linha do 1º nível dela e o nível da ficha.
type ClassEntered struct {
	Class string         `json:"class"`
	Row   LevelChoiceRow `json:"row"`
	Level int64          `json:"level"`
}

func (ClassEntered) FactKind() string { return "class-entered" }

func (f ClassEntered) applyTo(s *CharacterState) error {
	s.changeLevelChoices(nil, []LevelChoiceRow{f.Row})
	s.Level = f.Level
	return nil
}

// ClassLeft é a classe que sai da ficha no 1º nível dela.
type ClassLeft struct {
	Class string `json:"class"`
	RowID int64  `json:"rowId"`
	Level int64  `json:"level"`
}

func (ClassLeft) FactKind() string { return "class-left" }

func (f ClassLeft) applyTo(s *CharacterState) error {
	s.changeLevelChoices([]int64{f.RowID}, nil)
	s.Level = f.Level
	return nil
}

// ClassLevelSet é o nível de uma classe mudado de uma vez: os níveis que entram, os que saem, e o da ficha. O nível novo
// encerra o treinamento, porque dá tudo o que ele adiantava.
type ClassLevelSet struct {
	Class      string           `json:"class"`
	Added      []LevelChoiceRow `json:"added,omitempty"`
	RemovedIDs []int64          `json:"removedIds,omitempty"`
	Level      int64            `json:"level"`
}

func (ClassLevelSet) FactKind() string { return "class-level-set" }

func (f ClassLevelSet) applyTo(s *CharacterState) error {
	s.changeLevelChoices(f.RemovedIDs, f.Added)
	s.Level, s.Training = f.Level, nil
	return nil
}

// LevelLowered é o último nível tirado, com o que foi escolhido nele.
type LevelLowered struct {
	RemovedIDs []int64 `json:"removedIds"`
	Level      int64   `json:"level"`
}

func (LevelLowered) FactKind() string { return "level-lowered" }

func (f LevelLowered) applyTo(s *CharacterState) error {
	s.changeLevelChoices(f.RemovedIDs, nil)
	s.Level = f.Level
	return nil
}

// LevelChoiceSwapped é uma escolha trocada por outra, no nível dela.
type LevelChoiceSwapped struct {
	RemovedIDs []int64          `json:"removedIds"`
	Added      []LevelChoiceRow `json:"added"`
}

func (LevelChoiceSwapped) FactKind() string { return "level-choice-swapped" }

func (f LevelChoiceSwapped) applyTo(s *CharacterState) error {
	s.changeLevelChoices(f.RemovedIDs, f.Added)
	return nil
}

// PowerChoicesSet são as escolhas de poder da ficha que saem e entram, sem nível: a situação as põe no dela.
type PowerChoicesSet struct {
	RemovedIDs []int64          `json:"removedIds,omitempty"`
	Added      []LevelChoiceRow `json:"added,omitempty"`
}

func (PowerChoicesSet) FactKind() string { return "power-choices-set" }

func (f PowerChoicesSet) applyTo(s *CharacterState) error {
	s.changeLevelChoices(f.RemovedIDs, f.Added)
	return nil
}

// LevelChoicesPlaced é o que a situação mudou: as automáticas criadas e apagadas, e as escolhas postas em outro
// nível.
type LevelChoicesPlaced struct {
	Created    []LevelChoiceRow    `json:"created,omitempty"`
	Placed     []LevelChoicePlaced `json:"placed,omitempty"`
	RemovedIDs []int64             `json:"removedIds,omitempty"`
}

func (LevelChoicesPlaced) FactKind() string { return "level-choices-placed" }

func (f LevelChoicesPlaced) applyTo(s *CharacterState) error {
	s.changeLevelChoices(f.RemovedIDs, f.Created)
	for _, placed := range f.Placed {
		choices, found := changed(s.LevelChoices, func(c LevelChoiceDTO) bool { return c.ID == placed.ID },
			func(c *LevelChoiceDTO) { c.Level = placed.Level })
		if !found {
			return fmt.Errorf("a escolha de nível %d não está na ficha refeita %d", placed.ID, s.ID)
		}
		s.LevelChoices = choices
	}
	return nil
}

// recordClassEntered põe a classe `class` na ficha, no 1º nível, e a ficha no nível `level`.
func (d *Decision) recordClassEntered(class string, level int64) error {
	row := LevelChoiceRow{ID: d.newID(), Kind: LevelKindClass, Ref: class}
	return d.add(ClassEntered{Class: class, Row: row, Level: level})
}

// recordClassLeft tira a classe `class`, que está no 1º nível, e põe a ficha no nível `level`.
func (d *Decision) recordClassLeft(class string, level int64) error {
	last, err := lastClassRows(d.sheet, class, 1)
	if err != nil {
		return err
	}
	return d.add(ClassLeft{Class: class, RowID: last[0], Level: level})
}

// recordClassLevelSet leva a classe `class` do nível `from` ao `to` — os níveis que saem são os últimos —, e a ficha ao
// nível `level`.
func (d *Decision) recordClassLevelSet(class string, from, to, level int64) error {
	fact := ClassLevelSet{Class: class, Level: level}
	for range max(to-from, 0) {
		fact.Added = append(fact.Added, LevelChoiceRow{ID: d.newID(), Kind: LevelKindClass, Ref: class})
	}
	// Com treino, o nível novo já nasce no lugar: é o da escolha treinada, que espera por ele.
	if d.sheet.Training != nil && len(fact.Added) > 0 {
		fact.Added[0].Level = d.sheet.Level + 1
	}
	if to < from {
		removed, err := lastClassRows(d.sheet, class, from-to)
		if err != nil {
			return err
		}
		fact.RemovedIDs = removed
	}
	return d.add(fact)
}

// recordLevelLowered tira o último nível planejado pelo `LastLevelOf`.
func (d *Decision) recordLevelLowered(loss LastLevelLoss) error {
	return d.add(LevelLowered{RemovedIDs: loss.RemoveIDs, Level: loss.Level - 1})
}

// PlaceLevelChoices acerta as escolhas com o `PlanLevelRows`: cria as automáticas que faltam, apaga as que
// sobram e põe cada escolha no nível dela. Roda em todo gesto que muda classe, nível ou escolha, e no boot, que a
// re-situa em toda ficha: a conta precisa do catálogo, que não mora em SQL, e é ela que leva uma correção do
// catálogo às automáticas guardadas. A ficha que já está situada não ganha fato.
func (d *Decision) PlaceLevelChoices() error {
	dto, err := d.Sheet()
	if err != nil {
		return err
	}
	current := map[int64]LevelChoiceDTO{}
	for _, choice := range dto.LevelChoices {
		current[choice.ID] = choice
	}
	var fact LevelChoicesPlaced
	for _, wanted := range PlanLevelRows(dto) {
		if wanted.ID == 0 {
			fact.Created = append(fact.Created, LevelChoiceRow{ID: d.newID(), Level: wanted.Level, Kind: wanted.Kind,
				Ref: wanted.Ref, Pick: wanted.Pick, Estimated: wanted.Estimated})
			continue
		}
		if current[wanted.ID].Level != wanted.Level {
			fact.Placed = append(fact.Placed, LevelChoicePlaced{ID: wanted.ID, Level: wanted.Level})
		}
		delete(current, wanted.ID)
	}
	for rowID := range current {
		fact.RemovedIDs = append(fact.RemovedIDs, rowID)
	}
	slices.Sort(fact.RemovedIDs)
	if len(fact.Created) == 0 && len(fact.Placed) == 0 && len(fact.RemovedIDs) == 0 {
		return nil
	}
	return d.add(fact)
}

// lastClassRows são as `n` últimas linhas da classe: a de nível mais alto primeiro, a sem nível antes de todas, e
// no empate a mais nova.
func lastClassRows(state *CharacterState, class string, n int64) ([]int64, error) {
	var levels []LevelChoiceDTO
	for _, choice := range state.LevelChoices {
		if choice.Kind == LevelKindClass && choice.Ref == class {
			levels = append(levels, choice)
		}
	}
	if int64(len(levels)) < n {
		return nil, fmt.Errorf("a ficha %d tem %d níveis de %s, e o gesto tira %d", state.ID, len(levels), class, n)
	}
	unplacedFirst := func(level int64) int64 {
		if level == 0 {
			return 1_000_000
		}
		return level
	}
	slices.SortFunc(levels, func(a, b LevelChoiceDTO) int {
		return cmp.Or(cmp.Compare(unplacedFirst(b.Level), unplacedFirst(a.Level)), cmp.Compare(b.ID, a.ID))
	})
	ids := make([]int64, n)
	for i := range ids {
		ids[i] = levels[i].ID
	}
	return ids, nil
}

// changeLevelChoices tira as escolhas `removed` e põe as `added`.
func (s *CharacterState) changeLevelChoices(removed []int64, added []LevelChoiceRow) {
	s.LevelChoices = without(s.LevelChoices, func(c LevelChoiceDTO) bool { return slices.Contains(removed, c.ID) })
	for _, row := range added {
		s.LevelChoices = with(s.LevelChoices, LevelChoiceDTO(row), levelChoiceOrder)
	}
}
