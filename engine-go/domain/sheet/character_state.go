package sheet

import (
	"bytes"
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
)

// O DECISOR DECIDE SOBRE A FICHA REFEITA DA LINHA DO TEMPO, e não sobre as tabelas: as tabelas são a projeção, e
// existem para a leitura desenhar a ficha. A ficha refeita parte do último fato que traz a ficha inteira — a gênese,
// o nascimento, a cópia ou o RETRATO — e aplica os que vieram depois, pelo mesmo `rowChangesOf` que grava as tabelas.
//
// Por que não ler as tabelas, que dão o mesmo resultado e custam um tempo constante: a decisão que lê a projeção
// decide sobre uma cópia, e uma gravação por fora dela (ou um defeito no projetor) passaria a mandar no fato
// seguinte. Lendo a linha do tempo, o que vale é o que o diário diz.

// portraitEvery é de quantos em quantos fatos a ficha ganha um retrato: o decisor refaz a ficha lendo no máximo
// isso de fatos depois do último. Medido na ficha mais pesada da semente, cada fato custa ~30 µs a refazer.
const portraitEvery = 50

// CharacterPortrait é a ficha inteira, gravada no MEIO da linha do tempo para refazer a ficha não ter de ler desde o
// começo. Não muda nada nas tabelas: ela é a ficha que os fatos anteriores já deixaram.
type CharacterPortrait struct {
	Rows []db.CharacterRow `json:"rows"`
}

func (CharacterPortrait) FactKind() string { return "character-portrait" }

// wholeSheetFactKinds são os fatos que trazem a ficha inteira: refazer a ficha começa no último deles.
var wholeSheetFactKinds = []string{
	CharacterGenesis{}.FactKind(), CharacterBorn{}.FactKind(), CharacterCopied{}.FactKind(),
	CharacterPortrait{}.FactKind(), CharacterMigrated{}.FactKind(),
}

// rebuiltSheetKey é a chave da ficha refeita que o gesto guarda (`journal.KeepInGesture`).
type rebuiltSheetKey int64

// loadCharacterState é a ficha do personagem refeita da linha do tempo, uma vez por gesto: o gesto é uma
// transação, e todo decisor dele age sobre a ficha que o primeiro refez, que o `recordCharacterFacts` mantém em dia
// a cada fato gravado. Quem garante que ela é a atual é a transação, que põe um gesto atrás do outro.
//
// Refazer parte do último fato que traz a ficha inteira e aplica os que vieram depois, pela transação do gesto.
func loadCharacterState(ctx context.Context, q *sqlcgen.Queries, characterID int64) (*CharacterState, error) {
	if state, kept := journal.KeptInGesture[*CharacterState](ctx, rebuiltSheetKey(characterID)); kept {
		return state, nil
	}
	recorded, err := journal.TimelineFromLastStart(ctx, q, journal.CharacterTimeline(characterID), wholeSheetFactKinds...)
	if err != nil {
		return nil, err
	}
	if len(recorded) == 0 {
		return nil, fmt.Errorf("a ficha %d não tem linha do tempo para o decisor refazer; ela começa no "+
			"nascimento, na cópia ou na gênese do boot", characterID)
	}
	state := &CharacterState{}
	for _, fact := range recorded {
		decoded, err := DecodeCharacterFact(fact.Kind, fact.Payload)
		if err != nil {
			return nil, fmt.Errorf("refazer a ficha %d: %w", characterID, err)
		}
		if err := ApplyCharacterFact(state, decoded, fact.RecordedAt); err != nil {
			return nil, fmt.Errorf("refazer a ficha %d no fato %d (%s): %w", characterID, fact.Position,
				fact.Kind, err)
		}
		state.Position = fact.Position
	}
	journal.KeepInGesture(ctx, rebuiltSheetKey(characterID), state)
	return state, nil
}

// record grava os fatos que o decisor tirou desta ficha, e a ficha os recebe também.
func (s *CharacterState) record(ctx context.Context, q *sqlcgen.Queries, facts ...characterFact) error {
	return recordCharacterFacts(ctx, q, s.ID, facts...)
}

// follow aplica à ficha os fatos que o gesto acabou de gravar, para o resto do gesto decidir sobre ela.
func (s *CharacterState) follow(recordedAt string, facts ...journal.Fact) error {
	for _, fact := range facts {
		if err := ApplyCharacterFact(s, fact, recordedAt); err != nil {
			return fmt.Errorf("seguir o fato %s na ficha %d: %w", fact.FactKind(), s.ID, err)
		}
		s.Position++
	}
	return nil
}

// portrait é a ficha refeita como retrato: as linhas na forma canônica em que o estado as guarda, em ordem de
// tabela e de chave, para o mesmo estado dar sempre o mesmo retrato.
func (s *CharacterState) portrait() CharacterPortrait {
	var rows []db.CharacterRow
	for _, table := range slices.Sorted(maps.Keys(s.Rows)) {
		for _, key := range slices.Sorted(maps.Keys(s.Rows[table])) {
			rows = append(rows, db.CharacterRow{
				Table: table, Key: json.RawMessage(key), Row: json.RawMessage(s.Rows[table][key]),
			})
		}
	}
	return CharacterPortrait{Rows: rows}
}

// rowsOf lê as linhas de `table` na ficha refeita no tipo que o sqlc gera para ela, em ordem da chave em TEXTO: o
// acessor que depende da ordem do id a refaz.
func rowsOf[Row any](s *CharacterState, table string) ([]Row, error) {
	keys := slices.Sorted(maps.Keys(s.Rows[table]))
	rows := make([]Row, 0, len(keys))
	for _, key := range keys {
		var row Row
		if err := decodeRow(s.Rows[table][key], &row); err != nil {
			return nil, fmt.Errorf("ler a linha %s de %s na ficha refeita %d: %w", key, table, s.ID, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// decodeRow põe a linha canônica (`{"characterId": 7, "level": null}`) na struct do sqlc. A coluna casa com a
// etiqueta sem distinguir maiúscula (`characterId` com `characterid`), como no `encoding/json`. O que o
// `encoding/json` não faz sozinho é a coluna que pode ser nula (`sql.NullInt64`, `sql.NullString`): ela recebe o
// valor pelo `Scan` dela, como o banco o entregaria, e o nulo do JSON vira o nulo dela.
func decodeRow(raw string, out any) error {
	var columns map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &columns); err != nil {
		return err
	}
	byName := make(map[string]json.RawMessage, len(columns))
	for name, value := range columns {
		byName[strings.ToLower(name)] = value
	}
	target := reflect.ValueOf(out).Elem()
	for i := range target.NumField() {
		name, _, _ := strings.Cut(target.Type().Field(i).Tag.Get("json"), ",")
		value, present := byName[strings.ToLower(name)]
		if !present {
			continue
		}
		field := target.Field(i).Addr().Interface()
		scanner, nullable := field.(sql.Scanner)
		if !nullable {
			if err := json.Unmarshal(value, field); err != nil {
				return fmt.Errorf("a coluna %s (%s): %w", name, value, err)
			}
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(value))
		decoder.UseNumber()
		var plain any
		if err := decoder.Decode(&plain); err != nil {
			return fmt.Errorf("a coluna %s (%s): %w", name, value, err)
		}
		if number, isNumber := plain.(json.Number); isNumber {
			plain = number.String()
		}
		if err := scanner.Scan(plain); err != nil {
			return fmt.Errorf("a coluna %s (%s): %w", name, value, err)
		}
	}
	return nil
}

// WildShapes é a forma selvagem em que o druida está: nenhuma linha fora da forma.
func (s *CharacterState) WildShapes() ([]sqlcgen.CharacterWildShape, error) {
	return rowsOf[sqlcgen.CharacterWildShape](s, "character_wild_shape")
}

// Spells é o grimório: as magias que o personagem conhece.
func (s *CharacterState) Spells() ([]sqlcgen.CharacterSpell, error) {
	return rowsOf[sqlcgen.CharacterSpell](s, "character_spells")
}

// Expertises são as perícias da ficha, as do livro e as inventadas.
func (s *CharacterState) Expertises() ([]sqlcgen.CharacterExpertise, error) {
	return rowsOf[sqlcgen.CharacterExpertise](s, "character_expertises")
}

// GrantedPowers são os poderes concedidos da ficha, na ordem em que foram concedidos (a do id): a chave em texto
// poria o 10 antes do 9.
func (s *CharacterState) GrantedPowers() ([]sqlcgen.CharacterGrantedPower, error) {
	powers, err := rowsOf[sqlcgen.CharacterGrantedPower](s, "character_granted_powers")
	slices.SortFunc(powers, func(a, b sqlcgen.CharacterGrantedPower) int { return cmp.Compare(a.ID, b.ID) })
	return powers, err
}

// LevelChoices são as escolhas de nível da ficha, na ordem do id, como a ficha as lê.
func (s *CharacterState) LevelChoices() ([]sqlcgen.CharacterLevelChoice, error) {
	choices, err := rowsOf[sqlcgen.CharacterLevelChoice](s, "character_level_choices")
	slices.SortFunc(choices, func(a, b sqlcgen.CharacterLevelChoice) int { return cmp.Compare(a.ID, b.ID) })
	return choices, err
}

// ActiveConditions são as condições do livro postas na ficha, pelo id do catálogo, em ordem dele.
func (s *CharacterState) ActiveConditions() ([]string, error) {
	rows, err := rowsOf[sqlcgen.CharacterActiveCondition](s, "character_active_conditions")
	conditions := make([]string, len(rows))
	for i, row := range rows {
		conditions[i] = row.Conditionid
	}
	slices.Sort(conditions)
	return conditions, err
}

// ConditionalsOn são os situacionais ligados na ficha, em ordem da chave deles.
func (s *CharacterState) ConditionalsOn() ([]string, error) {
	rows, err := rowsOf[sqlcgen.CharacterConditional](s, "character_conditionals")
	on := make([]string, len(rows))
	for i, row := range rows {
		on[i] = row.Conditionalid
	}
	slices.Sort(on)
	return on, err
}

// PowerUses são as contas de uso dos poderes, por poder e duração.
func (s *CharacterState) PowerUses() ([]sqlcgen.CharacterPowerUse, error) {
	uses, err := rowsOf[sqlcgen.CharacterPowerUse](s, "character_power_uses")
	slices.SortFunc(uses, func(a, b sqlcgen.CharacterPowerUse) int {
		return cmp.Or(cmp.Compare(a.Powerid, b.Powerid), cmp.Compare(a.Scope, b.Scope))
	})
	return uses, err
}

// StandingStances são as posturas em pé, pela bandeira, em ordem dela.
func (s *CharacterState) StandingStances() ([]string, error) {
	rows, err := rowsOf[sqlcgen.CharacterStance](s, "character_stances")
	flags := make([]string, len(rows))
	for i, row := range rows {
		flags[i] = row.Flag
	}
	slices.Sort(flags)
	return flags, err
}

// ActiveEffects são os efeitos ativos da ficha, na ordem do id, na forma que as poças e os decisores dos efeitos
// leem.
func (s *CharacterState) ActiveEffects() ([]sqlcgen.ListActiveEffectsByCharacterRow, error) {
	effects, err := rowsOf[sqlcgen.ListActiveEffectsByCharacterRow](s, "active_effects")
	slices.SortFunc(effects, func(a, b sqlcgen.ListActiveEffectsByCharacterRow) int { return cmp.Compare(a.ID, b.ID) })
	return effects, err
}

// activeEffectsOf são os efeitos ativos da ficha refeita do personagem: as poças temporárias que o gasto e a
// perda drenam, e que o desfazer devolve.
func activeEffectsOf(
	ctx context.Context, q *sqlcgen.Queries, characterID int64,
) ([]sqlcgen.ListActiveEffectsByCharacterRow, error) {
	state, err := loadCharacterState(ctx, q, characterID)
	if err != nil {
		return nil, err
	}
	return state.ActiveEffects()
}

// Riding é a montaria em que o personagem está: nenhuma linha a pé.
func (s *CharacterState) Riding() ([]sqlcgen.CharacterRiding, error) {
	return rowsOf[sqlcgen.CharacterRiding](s, "character_riding")
}

// item é a linha do item `itemID` na ficha refeita; o que não está nela recusa.
func (s *CharacterState) item(itemID int64) (sqlcgen.CharacterItem, error) {
	items, err := rowsOf[sqlcgen.CharacterItem](s, "character_items")
	if err != nil {
		return sqlcgen.CharacterItem{}, err
	}
	for _, item := range items {
		if item.ID == itemID {
			return item, nil
		}
	}
	return sqlcgen.CharacterItem{}, fmt.Errorf("o item %d não está na ficha refeita %d", itemID, s.ID)
}

// damage é o dano gravado; a linha ausente é um par de zeros, que é o que "intacto" quer dizer.
func (s *CharacterState) damage() (sqlcgen.CharacterDamage, error) {
	rows, err := rowsOf[sqlcgen.CharacterDamage](s, "character_damage")
	if err != nil || len(rows) == 0 {
		return sqlcgen.CharacterDamage{}, err
	}
	return rows[0], nil
}

// nonLethal é a parcela não letal do dano; a linha ausente é zero, como no dano.
func (s *CharacterState) nonLethal() (int64, error) {
	rows, err := rowsOf[sqlcgen.CharacterNonlethalDamage](s, "character_nonlethal_damage")
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	return rows[0].Amount, nil
}

// character é a linha de `characters` da ficha refeita; a ficha refeita sem ela, ou com duas, recusa.
func (s *CharacterState) character() (sqlcgen.Character, error) {
	rows, err := rowsOf[sqlcgen.Character](s, "characters")
	if err != nil {
		return sqlcgen.Character{}, err
	}
	if len(rows) != 1 {
		return sqlcgen.Character{}, fmt.Errorf("a ficha refeita %d tem %d linhas em characters, e não uma", s.ID, len(rows))
	}
	return rows[0], nil
}
