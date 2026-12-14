package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"t20engine/infra/db"
	"t20engine/infra/db/sqlcgen"
)

// OS FATOS DA FICHA. A ficha não é um JSON numa coluna: são as linhas das tabelas dela (`db.IsSheetTable`), e o
// fato é o RESULTADO de um gesto nelas — as linhas que ele gravou, como ficaram. Quem as junta são os gatilhos da
// migração 00046, na espera `sheet_rows`; a transação do gesto as transforma nos fatos dos heróis antes do commit
// (`RecordStagedSheetRows`).

// SheetRow é uma linha da ficha que um gesto gravou: a linha inteira na inserção e na mudança, e só a chave na
// remoção.
type SheetRow struct {
	Table string          `json:"table"`
	Op    string          `json:"op"`
	Key   json.RawMessage `json:"key"`
	Row   json.RawMessage `json:"row,omitempty"`
}

// SheetGenesis é a ficha do herói como estava quando a linha do tempo dele começou: todas as linhas, como
// inserções.
type SheetGenesis struct {
	Rows []SheetRow `json:"rows"`
}

func (SheetGenesis) FactKind() string { return "sheet-genesis" }

// SheetResult é o que um gesto gravou na ficha de um herói, com o nome do gesto (o padrão da rota).
type SheetResult struct {
	Gesture string     `json:"gesture"`
	Rows    []SheetRow `json:"rows"`
}

func (SheetResult) FactKind() string { return "sheet-result" }

// SheetState é a ficha refeita: as linhas de cada tabela, pela chave.
type SheetState map[string]map[string]json.RawMessage

func (s SheetState) apply(rows []SheetRow) error {
	for _, row := range rows {
		table := s[row.Table]
		if table == nil {
			table = map[string]json.RawMessage{}
			s[row.Table] = table
		}
		switch row.Op {
		case "insert", "update":
			table[string(row.Key)] = row.Row
		case "delete":
			delete(table, string(row.Key))
		default:
			return fmt.Errorf("a linha %s de %s tem a operação %q, e o diário só conhece insert, update e delete",
				row.Key, row.Table, row.Op)
		}
	}
	return nil
}

// ReplaySheet refaz a ficha de um herói a partir da linha do tempo dele, que começa sempre na gênese.
func ReplaySheet(timeline []Recorded) (SheetState, error) {
	if len(timeline) == 0 || timeline[0].Kind != (SheetGenesis{}).FactKind() {
		return nil, fmt.Errorf("a linha do tempo do herói tem de começar na gênese (%s)", SheetGenesis{}.FactKind())
	}
	state := SheetState{}
	for _, recorded := range timeline {
		var rows []SheetRow
		switch recorded.Kind {
		case SheetGenesis{}.FactKind():
			var genesis SheetGenesis
			if err := json.Unmarshal(recorded.Payload, &genesis); err != nil {
				return nil, fmt.Errorf("ler a gênese da ficha: %w", err)
			}
			rows = genesis.Rows
		case SheetResult{}.FactKind():
			var result SheetResult
			if err := json.Unmarshal(recorded.Payload, &result); err != nil {
				return nil, fmt.Errorf("ler o fato %d da ficha: %w", recorded.Position, err)
			}
			rows = result.Rows
		default:
			return nil, fmt.Errorf("o diário tem um fato de ficha de kind %q, que esta versão não conhece", recorded.Kind)
		}
		if err := state.apply(rows); err != nil {
			return nil, fmt.Errorf("refazer o fato %d da ficha: %w", recorded.Position, err)
		}
	}
	return state, nil
}

// StateOfRows é a ficha feita das linhas lidas do banco (`db.HeroRows`), para comparar com a refeita.
func StateOfRows(rows []db.HeroRow) SheetState {
	state := SheetState{}
	for _, row := range rows {
		if state[row.Table] == nil {
			state[row.Table] = map[string]json.RawMessage{}
		}
		state[row.Table][string(row.Key)] = row.Row
	}
	return state
}

// heroStage são as linhas que a transação gravou na ficha de um herói, em ordem, com o antes.
type heroStage struct {
	hero   int64
	staged []sqlcgen.SheetRow
}

// RecordStagedSheetRows transforma a espera da ficha nos fatos dos heróis, e a esvazia. Roda dentro da
// transação do gesto, antes do commit: `conn` é a transação, e `q` o caderno ligado a ela.
//
// A espera é sempre da transação corrente, porque o SQLite grava uma por vez. O herói apagado no próprio gesto
// não ganha fato: a história dele saiu na cascata.
func RecordStagedSheetRows(ctx context.Context, conn db.Querier, q *sqlcgen.Queries) error {
	staged, err := q.StagedSheetRows(ctx)
	if err != nil {
		return fmt.Errorf("ler a espera da ficha: %w", err)
	}
	if len(staged) == 0 {
		return nil
	}
	if err := q.ClearStagedSheetRows(ctx); err != nil {
		return fmt.Errorf("esvaziar a espera da ficha: %w", err)
	}
	heroes, err := groupByHero(staged)
	if err != nil {
		return err
	}
	var shapes []db.SheetShape
	for _, h := range heroes {
		present, err := q.CharacterExists(ctx, h.hero)
		if err != nil {
			return fmt.Errorf("conferir o herói %d: %w", h.hero, err)
		}
		if !present {
			continue
		}
		rows := resultRows(h.staged)
		if len(rows) == 0 {
			continue
		}
		during, err := q.ActiveSessionOfCharacter(ctx, h.hero)
		if err != nil {
			return fmt.Errorf("achar a sessão ativa do herói %d: %w", h.hero, err)
		}
		timeline := CharacterTimeline(h.hero, during)
		head, err := q.TimelineHead(ctx, timeline.name)
		if err != nil {
			return fmt.Errorf("ler o fim da linha do tempo %s: %w", timeline.name, err)
		}
		var genesis SheetGenesis
		if head == 0 {
			if shapes == nil {
				if shapes, err = db.SheetShapes(ctx, conn); err != nil {
					return err
				}
			}
			if genesis, err = genesisBefore(ctx, conn, shapes, h); err != nil {
				return err
			}
		}
		if err := Append(ctx, q, timeline, func() Fact { return genesis },
			SheetResult{Gesture: gestureOf(ctx), Rows: rows}); err != nil {
			return err
		}
	}
	return nil
}

// groupByHero separa a espera por herói, na ordem em que cada um apareceu. A linha que pende de um item ou de
// um efeito apagado na cascata chega sem herói (o gatilho não acha mais o pai), e o herói dela é o do pai, que
// passou pela mesma espera.
func groupByHero(staged []sqlcgen.SheetRow) ([]heroStage, error) {
	parents := map[string]int64{}
	for _, row := range staged {
		if row.Tbl != "character_items" && row.Tbl != "active_effects" || !row.Characterid.Valid {
			continue
		}
		var key struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal([]byte(row.Keyjson), &key); err == nil {
			parents[fmt.Sprintf("%s/%d", row.Tbl, key.ID)] = row.Characterid.Int64
		}
	}
	var heroes []heroStage
	at := map[int64]int{}
	for _, row := range staged {
		hero := row.Characterid.Int64
		if !row.Characterid.Valid {
			resolved, found := parentHero(row, parents)
			if !found {
				return nil, fmt.Errorf("a linha %s de %s (%s) chegou à espera sem herói, e o item ou o efeito dela "+
					"não passou pela mesma transação", row.Keyjson, row.Tbl, row.Op)
			}
			hero = resolved
		}
		i, seen := at[hero]
		if !seen {
			i = len(heroes)
			at[hero] = i
			heroes = append(heroes, heroStage{hero: hero})
		}
		heroes[i].staged = append(heroes[i].staged, row)
	}
	return heroes, nil
}

func parentHero(row sqlcgen.SheetRow, parents map[string]int64) (int64, bool) {
	raw := row.Oldjson.String
	if row.Rowjson.Valid {
		raw = row.Rowjson.String
	}
	var link struct {
		ItemID   *int64 `json:"itemId"`
		EffectID *int64 `json:"effectId"`
	}
	if err := json.Unmarshal([]byte(raw), &link); err != nil {
		return 0, false
	}
	switch {
	case link.ItemID != nil:
		hero, found := parents[fmt.Sprintf("character_items/%d", *link.ItemID)]
		return hero, found
	case link.EffectID != nil:
		hero, found := parents[fmt.Sprintf("active_effects/%d", *link.EffectID)]
		return hero, found
	}
	return 0, false
}

// resultRows são as linhas do fato: a mudança que regravou a linha igual não entra, e a que trocou a chave
// vira a remoção da velha e a linha na nova.
func resultRows(staged []sqlcgen.SheetRow) []SheetRow {
	rows := make([]SheetRow, 0, len(staged))
	for _, row := range staged {
		if row.Op == "update" && row.Rowjson.String == row.Oldjson.String {
			continue
		}
		key := json.RawMessage(row.Keyjson)
		switch row.Op {
		case "delete":
			rows = append(rows, SheetRow{Table: row.Tbl, Op: "delete", Key: key})
		case "update":
			if row.Oldkeyjson.String != row.Keyjson {
				rows = append(rows, SheetRow{Table: row.Tbl, Op: "delete", Key: json.RawMessage(row.Oldkeyjson.String)})
			}
			rows = append(rows, SheetRow{Table: row.Tbl, Op: "update", Key: key, Row: json.RawMessage(row.Rowjson.String)})
		default:
			rows = append(rows, SheetRow{Table: row.Tbl, Op: row.Op, Key: key, Row: json.RawMessage(row.Rowjson.String)})
		}
	}
	return rows
}

// genesisBefore é a ficha do herói ANTES do gesto em curso: a lida agora, com o que o gesto gravou desfeito de
// trás para frente.
func genesisBefore(ctx context.Context, conn db.Querier, shapes []db.SheetShape, h heroStage) (SheetGenesis, error) {
	current, err := db.HeroRows(ctx, conn, shapes, h.hero)
	if err != nil {
		return SheetGenesis{}, err
	}
	state := StateOfRows(current)
	for _, row := range slices.Backward(h.staged) {
		table := state[row.Tbl]
		if table == nil {
			table = map[string]json.RawMessage{}
			state[row.Tbl] = table
		}
		switch row.Op {
		case "insert":
			delete(table, row.Keyjson)
		case "update":
			delete(table, row.Keyjson)
			table[row.Oldkeyjson.String] = json.RawMessage(row.Oldjson.String)
		case "delete":
			table[row.Keyjson] = json.RawMessage(row.Oldjson.String)
		}
	}
	return SheetGenesis{Rows: rowsOfState(state)}, nil
}

// rowsOfState são as linhas da ficha como inserções, em ordem de tabela e de chave, para a gênese sair igual
// de uma gravação para outra.
func rowsOfState(state SheetState) []SheetRow {
	var rows []SheetRow
	for _, table := range slices.Sorted(maps.Keys(state)) {
		for _, key := range slices.Sorted(maps.Keys(state[table])) {
			rows = append(rows, SheetRow{Table: table, Op: "insert", Key: json.RawMessage(key), Row: state[table][key]})
		}
	}
	return rows
}

// Commit fecha a transação do gesto depois de transformar a espera da ficha em fatos: é o `tx.Commit` de toda
// transação do app, para nenhuma linha da ficha sair da espera sem a história dela.
//
//	if err := journal.Commit(ctx, tx, q); err != nil { … }
func Commit(ctx context.Context, tx *sql.Tx, q *sqlcgen.Queries) error {
	if err := RecordStagedSheetRows(ctx, tx, q); err != nil {
		return err
	}
	return tx.Commit()
}
