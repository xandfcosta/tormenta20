package sheet

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"t20engine/domain/engine"
	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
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

func (f ClassEntered) rowChanges(id int64) []db.RowChange {
	return append(levelRowsChanged(id, nil, []LevelChoiceRow{f.Row}), characterLevel(id, f.Level))
}

// ClassLeft é a classe que sai da ficha no 1º nível dela.
type ClassLeft struct {
	Class string `json:"class"`
	RowID int64  `json:"rowId"`
	Level int64  `json:"level"`
}

func (ClassLeft) FactKind() string { return "class-left" }

func (f ClassLeft) rowChanges(id int64) []db.RowChange {
	return append(levelRowsChanged(id, []int64{f.RowID}, nil), characterLevel(id, f.Level))
}

// ClassLevelSet é o nível de uma classe mudado de uma vez: os níveis que entram, os que saem, e o da ficha.
type ClassLevelSet struct {
	Class      string           `json:"class"`
	Added      []LevelChoiceRow `json:"added,omitempty"`
	RemovedIDs []int64          `json:"removedIds,omitempty"`
	Level      int64            `json:"level"`
}

func (ClassLevelSet) FactKind() string { return "class-level-set" }

func (f ClassLevelSet) rowChanges(id int64) []db.RowChange {
	return append(levelRowsChanged(id, f.RemovedIDs, f.Added), characterLevel(id, f.Level))
}

// LevelLowered é o último nível tirado, com o que foi escolhido nele.
type LevelLowered struct {
	RemovedIDs []int64 `json:"removedIds"`
	Level      int64   `json:"level"`
}

func (LevelLowered) FactKind() string { return "level-lowered" }

func (f LevelLowered) rowChanges(id int64) []db.RowChange {
	return append(levelRowsChanged(id, f.RemovedIDs, nil), characterLevel(id, f.Level))
}

// LevelChoiceSwapped é uma escolha trocada por outra, no nível dela.
type LevelChoiceSwapped struct {
	RemovedIDs []int64          `json:"removedIds"`
	Added      []LevelChoiceRow `json:"added"`
}

func (LevelChoiceSwapped) FactKind() string { return "level-choice-swapped" }

func (f LevelChoiceSwapped) rowChanges(id int64) []db.RowChange {
	return levelRowsChanged(id, f.RemovedIDs, f.Added)
}

// PowerChoicesSet são as escolhas de poder da ficha que saem e entram, sem nível: a situação as põe no dela.
type PowerChoicesSet struct {
	RemovedIDs []int64          `json:"removedIds,omitempty"`
	Added      []LevelChoiceRow `json:"added,omitempty"`
}

func (PowerChoicesSet) FactKind() string { return "power-choices-set" }

func (f PowerChoicesSet) rowChanges(id int64) []db.RowChange {
	return levelRowsChanged(id, f.RemovedIDs, f.Added)
}

// LevelChoicesPlaced é o que a situação mudou: as automáticas criadas e apagadas, e as escolhas postas em outro
// nível.
type LevelChoicesPlaced struct {
	Created    []LevelChoiceRow    `json:"created,omitempty"`
	Placed     []LevelChoicePlaced `json:"placed,omitempty"`
	RemovedIDs []int64             `json:"removedIds,omitempty"`
}

func (LevelChoicesPlaced) FactKind() string { return "level-choices-placed" }

func (f LevelChoicesPlaced) rowChanges(id int64) []db.RowChange {
	changes := levelRowsChanged(id, f.RemovedIDs, f.Created)
	for _, placed := range f.Placed {
		changes = append(changes, db.PatchRow("character_level_choices", map[string]any{"id": placed.ID},
			map[string]any{"level": levelColumn(placed.Level)}))
	}
	return changes
}

func levelRowsChanged(characterID int64, removed []int64, added []LevelChoiceRow) []db.RowChange {
	var changes []db.RowChange
	for _, rowID := range removed {
		changes = append(changes, db.DeleteRow("character_level_choices", map[string]any{"id": rowID}))
	}
	for _, row := range added {
		changes = append(changes, db.PutRow("character_level_choices", map[string]any{
			"id": row.ID, "characterId": characterID, "level": levelColumn(row.Level), "kind": row.Kind,
			"ref": row.Ref, "pick": row.Pick, "estimated": boolColumn(row.Estimated),
		}, "id"))
	}
	return changes
}

// levelColumn é o nível como a coluna o guarda: zero, a escolha ainda sem nível, é NULL.
func levelColumn(level int64) any {
	if level == 0 {
		return nil
	}
	return level
}

func characterLevel(characterID, level int64) db.RowChange {
	return db.PatchRow("characters", map[string]any{"id": characterID}, map[string]any{"level": level})
}

// EnterClass põe a classe `class` na ficha, no 1º nível, e a ficha no nível `level`.
//
//	err := sheet.EnterClass(ctx, q, characterID, "Guerreiro", 4)
func EnterClass(ctx context.Context, q *sqlcgen.Queries, characterID int64, class string, level int64) error {
	rows, err := newLevelRows(ctx, characterID, []LevelChoiceDTO{{Kind: LevelKindClass, Ref: class}})
	if err != nil {
		return err
	}
	return recordOnTheCommandSheet(ctx, q, characterID, ClassEntered{Class: class, Row: rows[0], Level: level})
}

// LeaveClass tira a classe `class`, que está no 1º nível, e põe a ficha no nível `level`.
func LeaveClass(ctx context.Context, q *sqlcgen.Queries, characterID int64, class string, level int64) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	last, err := lastClassRows(state, class, 1)
	if err != nil {
		return err
	}
	return recordCharacterFacts(ctx, q, state, ClassLeft{Class: class, RowID: last[0], Level: level})
}

// SetClassLevel leva a classe `class` do nível `from` ao `to` — os níveis que saem são os últimos —, e a ficha ao
// nível `level`.
func SetClassLevel(ctx context.Context, q *sqlcgen.Queries, characterID int64, class string, from, to, level int64) error {
	state, err := sheetRecorder.Load(ctx, q, characterID)
	if err != nil {
		return err
	}
	fact := ClassLevelSet{Class: class, Level: level}
	if to > from {
		added := make([]LevelChoiceDTO, to-from)
		for i := range added {
			added[i] = LevelChoiceDTO{Kind: LevelKindClass, Ref: class}
		}
		rows, err := newLevelRows(ctx, characterID, added)
		if err != nil {
			return err
		}
		fact.Added = rows
	}
	if to < from {
		removed, err := lastClassRows(state, class, from-to)
		if err != nil {
			return err
		}
		fact.RemovedIDs = removed
	}
	return recordCharacterFacts(ctx, q, state, fact)
}

// LowerLevel tira o último nível planejado pelo `LastLevelOf`.
func LowerLevel(ctx context.Context, q *sqlcgen.Queries, characterID int64, loss LastLevelLoss) error {
	return recordOnTheCommandSheet(ctx, q, characterID, LevelLowered{RemovedIDs: loss.RemoveIDs, Level: loss.Level - 1})
}

// ApplyLevelSwap grava a troca planejada pelo `SwapLevelChoice`.
func ApplyLevelSwap(ctx context.Context, q *sqlcgen.Queries, characterID int64, swap LevelSwap) error {
	added, err := newLevelRows(ctx, characterID, swap.Add)
	if err != nil {
		return err
	}
	return recordOnTheCommandSheet(ctx, q, characterID, LevelChoiceSwapped{RemovedIDs: swap.RemoveIDs, Added: added})
}

// SetPowerChoices grava as escolhas de poder que o `DiffChoiceBlobs` achou mudadas. Nada mudado não é fato.
func SetPowerChoices(ctx context.Context, q *sqlcgen.Queries, characterID int64, diff LevelChoiceDiff) error {
	if len(diff.RemoveIDs) == 0 && len(diff.Add) == 0 {
		return nil
	}
	added, err := newLevelRows(ctx, characterID, diff.Add)
	if err != nil {
		return err
	}
	return recordOnTheCommandSheet(ctx, q, characterID, PowerChoicesSet{RemovedIDs: diff.RemoveIDs, Added: added})
}

// PlaceLevelChoices acerta as escolhas com o `PlanLevelRows`: cria as automáticas que faltam, apaga as que
// sobram e põe cada escolha no nível dela. Roda na transação de todo gesto que muda classe, nível ou escolha, e no
// boot, que a re-situa em toda ficha: a conta precisa do catálogo, que não mora em SQL, e é ela que leva uma
// correção do catálogo às automáticas guardadas. A ficha que já está situada não ganha fato.
func PlaceLevelChoices(ctx context.Context, q *sqlcgen.Queries, cat *engine.Catalogs, row sqlcgen.Character) error {
	state, dto, err := rebuiltSheetOf(ctx, q, cat, row.ID)
	if err != nil {
		return err
	}
	current := map[int64]LevelChoiceDTO{}
	for _, choice := range dto.LevelChoices {
		current[choice.ID] = choice
	}
	var fact LevelChoicesPlaced
	var created []LevelChoiceDTO
	for _, wanted := range PlanLevelRows(dto) {
		if wanted.ID == 0 {
			created = append(created, wanted)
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
	if fact.Created, err = newLevelRows(ctx, row.ID, created); err != nil {
		return err
	}
	if len(fact.Created) == 0 && len(fact.Placed) == 0 && len(fact.RemovedIDs) == 0 {
		return nil
	}
	return recordCharacterFacts(ctx, q, state, fact)
}

// newLevelRows dá às escolhas novas os ids que elas ganham, em sequência.
func newLevelRows(ctx context.Context, characterID int64, choices []LevelChoiceDTO) ([]LevelChoiceRow, error) {
	if len(choices) == 0 {
		return nil, nil
	}
	next, err := nextSheetID(ctx, "character_level_choices", fmt.Sprintf("gravar escolhas de nível na ficha %d", characterID))
	if err != nil {
		return nil, err
	}
	rows := make([]LevelChoiceRow, len(choices))
	for i, choice := range choices {
		rows[i] = LevelChoiceRow{ID: next + int64(i), Level: choice.Level, Kind: choice.Kind, Ref: choice.Ref,
			Pick: choice.Pick, Estimated: choice.Estimated}
	}
	return rows, nil
}

// lastClassRows são as `n` últimas linhas da classe: a de nível mais alto primeiro, a sem nível antes de todas, e
// no empate a mais nova.
func lastClassRows(state *CharacterState, class string, n int64) ([]int64, error) {
	rows, err := state.LevelChoices()
	if err != nil {
		return nil, err
	}
	characterID := state.ID
	var levels []LevelChoiceDTO
	for _, choice := range LevelChoicesFrom(rows) {
		if choice.Kind == LevelKindClass && choice.Ref == class {
			levels = append(levels, choice)
		}
	}
	if int64(len(levels)) < n {
		return nil, fmt.Errorf("a ficha %d tem %d níveis de %s, e o gesto tira %d", characterID, len(levels), class, n)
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
