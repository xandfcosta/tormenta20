package character

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"testing"

	"t20engine/domain/sheet"
	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/db/testdb"
	"t20engine/infra/journal"
)

// O FATO DE ONTEM AINDA REFAZ A MESMA FICHA.
//
// É o irmão dos ouros da sessão e do tabuleiro, e vale pela mesma regra: cada passo traz o fato como o diário o
// guarda e a ficha que ele deixava no dia em que entrou, e o código de hoje tem de dar a mesma. Os passos só se
// ACRESCENTAM; a exceção é o RENOME de uma coluna da ficha, que vem com a migração das tabelas e dos fatos
// gravados (a gênese guarda as linhas pelo nome da coluna), com backup do banco de produção antes.
//
// Cada passo vale duas vezes: a ficha refeita em memória e as TABELAS gravadas num banco de verdade
// (`TestTheGoldenTimelineProjectsToTheSameTables`). É o que segura as duas aplicações do fato juntas.

const characterGoldenTimeline = "testdata/character_timeline_golden.json"

// characterGoldenStep é o fato como o diário o guarda — o kind, o carimbo do envelope e o payload — e a ficha que
// ele deixava.
type characterGoldenStep struct {
	Kind       string          `json:"kind"`
	RecordedAt string          `json:"recordedAt"`
	Payload    json.RawMessage `json:"payload"`
	After      json.RawMessage `json:"after"`
}

func readCharacterGoldenTimeline(t *testing.T) []characterGoldenStep {
	t.Helper()
	raw, err := os.ReadFile(characterGoldenTimeline)
	if err != nil {
		t.Fatalf("ler %s: %v", characterGoldenTimeline, err)
	}
	var steps []characterGoldenStep
	if err := json.Unmarshal(raw, &steps); err != nil {
		t.Fatalf("ler %s: %v", characterGoldenTimeline, err)
	}
	return steps
}

// characterTables é a ficha como tabelas de linhas, em ordem de chave: a forma que o ouro guarda.
func characterTables(t *testing.T, state *sheet.CharacterState) string {
	t.Helper()
	rows, err := sheetToRows(state)
	if err != nil {
		t.Fatalf("pôr a ficha em linhas: %v", err)
	}
	return tablesOf(rows)
}

func tablesOf(rows []db.Row) string {
	out := map[string][]json.RawMessage{}
	for _, row := range rows {
		out[row.Table] = append(out[row.Table], row.Row)
	}
	text, _ := json.Marshal(out)
	return string(text)
}

func compactCharacterJSON(t *testing.T, raw []byte) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, raw); err != nil {
		t.Fatalf("compactar %s: %v", raw, err)
	}
	return out.String()
}

func TestTheGoldenTimelineStillReplaysToTheSameSheets(t *testing.T) {
	steps := readCharacterGoldenTimeline(t)
	if len(steps) == 0 || steps[0].Kind != (CharacterGenesis{}).FactKind() {
		t.Fatalf("%s começa na gênese, e tem %d passos", characterGoldenTimeline, len(steps))
	}
	rebuilt := NewRebuiltSheet()
	for i, step := range steps {
		fact, err := DecodeSheetFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := ApplySheetFact(rebuilt, fact, step.RecordedAt); err != nil {
			t.Fatalf("passo %d (%s): o fato gravado deixou de se aplicar: %v", i+1, step.Kind, err)
		}
		got := characterTables(t, rebuilt.CharacterState)
		if step.After == nil {
			t.Errorf("o passo %d (%s) não tem `after`. A ficha que o código de hoje dá é esta — confira-a "+
				"antes de colá-la no arquivo:\n%s", i+1, step.Kind, got)
			continue
		}
		if got != compactCharacterJSON(t, step.After) {
			t.Errorf("o fato %s do passo %d agora refaz OUTRA ficha, e isso reescreveria o passado de todo "+
				"personagem gravado. Se a aplicação mudou, volte o comportamento e dê ao novo um kind novo. Se uma "+
				"coluna da ficha foi renomeada, a migração reescreve as tabelas e os facts (backup de produção "+
				"antes), e este passo muda junto (ver o cabeçalho).\ngravado: %s\nhoje:    %s",
				step.Kind, i+1, compactCharacterJSON(t, step.After), got)
		}
	}
}

func TestEveryCharacterFactKindIsInTheGoldenTimeline(t *testing.T) {
	present := map[string]bool{}
	for _, step := range readCharacterGoldenTimeline(t) {
		present[step.Kind] = true
	}
	for _, kind := range slices.Concat(WholeSheetFactKinds, sheet.CharacterFactKinds()) {
		if !present[kind] {
			t.Errorf("o kind %s não tem passo em %s: acrescente ao FIM um passo {\"kind\", \"recordedAt\", \"payload\"} sem "+
				"`after`, e o TestTheGoldenTimelineStillReplaysToTheSameSheets diz a ficha a conferir",
				kind, characterGoldenTimeline)
		}
	}
}

// O MESMO OURO, GRAVADO NAS TABELAS: cada fato passa pela projeção num banco de verdade, e as linhas que ficam são as
// que o ouro guarda, e a leitura da tela (`sheetFromTables`) as traz inteiras. A ficha refeita em memória e as tabelas têm de dizer o mesmo depois de CADA fato, e não só no
// fim: o erro que um fato seguinte desfaz também desenhou uma tela.
func TestTheGoldenTimelineProjectsToTheSameTables(t *testing.T) {
	pools, err := db.OpenPools(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir o banco: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	now := dbvalue.NowISO()
	if _, err := sqlcgen.New(pools.Writes).CreateUser(t.Context(), sqlcgen.CreateUserParams{
		Email: "ouro@t20.local", Passwordhash: "x", Createdat: now, Updatedat: now,
	}); err != nil {
		t.Fatalf("criar a conta dona das fichas: %v", err)
	}
	gestureTx := journal.NewGestureTx(pools)
	keepGoldenPictures(t, pools)
	rebuilt := NewRebuiltSheet()
	for i, step := range readCharacterGoldenTimeline(t) {
		fact, err := DecodeSheetFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		before := &RebuiltSheet{CharacterState: rebuilt.CharacterState}
		rebuilt = &RebuiltSheet{CharacterState: new(*before.CharacterState)}
		if err := ApplySheetFact(rebuilt, fact, step.RecordedAt); err != nil {
			t.Fatalf("passo %d (%s): %v", i+1, step.Kind, err)
		}
		id := rebuilt.ID
		var stored []db.Row
		var read *sheet.CharacterState
		if err := gestureTx.Do(t.Context(), "gravar o passo", func(ctx context.Context) error {
			conn, _ := journal.OpenTx(ctx)
			if slices.Contains(WholeSheetFactKinds, step.Kind) {
				if err := storeWholeSheet(ctx, conn, id, step.Payload); err != nil {
					return err
				}
			} else if err := projectSheetFact(ctx, conn, id, before, fact.(journal.Fact), step.RecordedAt); err != nil {
				return err
			}
			if stored, err = db.SheetRows.Rows(ctx, conn, id); err != nil {
				return err
			}
			q := gestureTx.Queries(ctx)
			row, err := q.GetCharacter(ctx, id)
			if err != nil {
				return err
			}
			read, err = sheetFromTables(ctx, q, row)
			return err
		}); err != nil {
			t.Fatalf("passo %d (%s): %v", i+1, step.Kind, err)
		}
		inTables, err := sheetFromRows(stored)
		if err != nil {
			t.Fatalf("passo %d (%s): %v", i+1, step.Kind, err)
		}
		if got := characterTables(t, read); got != characterTables(t, inTables) {
			t.Errorf("depois do passo %d (%s), a leitura da tela não traz o que está nas tabelas\ntabelas: %s\nleitura: %s",
				i+1, step.Kind, characterTables(t, inTables), got)
		}
		if got := characterTables(t, inTables); got != compactCharacterJSON(t, step.After) {
			t.Errorf("o passo %d (%s) deixa nas tabelas outra ficha\ngravado: %s\nhoje:    %s", i+1, step.Kind,
				compactCharacterJSON(t, step.After), got)
		}
	}
}

// storeWholeSheet troca nas tabelas a ficha inteira pela do fato que a traz: na vida real o nascimento, a cópia e a
// migração já as gravaram antes do fato.
func storeWholeSheet(ctx context.Context, conn sqlcgen.DBTX, characterID int64, payload json.RawMessage) error {
	// As linhas vêm em ordem de tabela, e a do filho pode vir antes da do pai.
	if _, err := conn.ExecContext(ctx, "PRAGMA defer_foreign_keys = ON"); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "DELETE FROM characters WHERE id = ?", characterID); err != nil {
		return err
	}
	var whole struct {
		Rows []db.Row `json:"rows"`
	}
	if err := json.Unmarshal(payload, &whole); err != nil {
		return err
	}
	for _, row := range whole.Rows {
		var key, columns map[string]any
		if err := errors.Join(json.Unmarshal(row.Key, &key), json.Unmarshal(row.Row, &columns)); err != nil {
			return err
		}
		keyColumns := slices.Collect(maps.Keys(key))
		if err := db.SheetRows.Write(ctx, conn, db.PutRow(row.Table, columns, keyColumns...)); err != nil {
			return err
		}
	}
	return nil
}

// TODA COLUNA DA FICHA TEM UM CAMPO: a que o `sheetTables` não liga nunca seria gravada, e o que ela guarda sumiria do
// retrato sem ninguém saber. O ouro passa por todas as tabelas, e a ficha dele diz que colunas elas ligam.
func TestEverySheetColumnHasAField(t *testing.T) {
	pools, err := db.OpenPools(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir o banco: %v", err)
	}
	t.Cleanup(func() { _ = pools.Close() })
	bound := map[string]bool{}
	rebuilt := NewRebuiltSheet()
	for i, step := range readCharacterGoldenTimeline(t) {
		fact, err := DecodeSheetFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := ApplySheetFact(rebuilt, fact, step.RecordedAt); err != nil {
			t.Fatalf("passo %d (%s): %v", i+1, step.Kind, err)
		}
		for _, table := range sheetTables {
			for row := range table.rows(rebuilt.CharacterState) {
				for column := range row {
					bound[table.name+"."+column] = true
				}
			}
		}
	}
	rows, err := pools.Reads.QueryContext(t.Context(),
		"SELECT m.name, c.name FROM sqlite_master m JOIN pragma_table_info(m.name) c WHERE m.type = 'table'")
	if err != nil {
		t.Fatalf("ler o esquema: %v", err)
	}
	defer rows.Close()
	measured := 0
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			t.Fatal(err)
		}
		if !db.SheetRows.Owns(table) {
			continue
		}
		measured++
		if !bound[table+"."+column] {
			t.Errorf("a coluna %s.%s não tem campo na ficha: ligue-a em `sheetTables` (sheet_tables.go), leia-a em "+
				"`sheetFromTables` e, se a tabela é nova, ponha uma linha dela no ouro", table, column)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if measured == 0 {
		t.Fatal("o esquema não tem tabela da ficha, e o guarda não mediu nada")
	}
}

// A LINHA QUE A FICHA NÃO CONHECE RECUSA, e a do filho pode vir antes da do pai: o retrato as guarda em ordem de tabela.
func TestTheStoredRowsRefuseWhatTheSheetDoesNotKnow(t *testing.T) {
	row := func(table, columns string) db.Row {
		return db.Row{Table: table, Key: json.RawMessage(`{}`), Row: json.RawMessage(columns)}
	}
	hero := row("characters", `{"id":7}`)
	sword := row("character_items", `{"id":5,"characterId":7}`)
	choice := row("character_level_choices", `{"characterId":7,"estimated":1,"id":2,"kind":"power","level":null,"ref":"Guerreiro"}`)
	state, err := sheetFromRows([]db.Row{row("character_item_choices", `{"itemId":5,"choice":"fogo"}`), sword, choice, hero})
	if err != nil {
		t.Fatalf("ler a ficha com o filho antes do pai: %v", err)
	}
	if len(state.Items) != 1 || state.Items[0].Choice == nil || *state.Items[0].Choice != "fogo" {
		t.Errorf("a escolha do item ficou fora dele: %+v", state.Items)
	}
	if want := (sheet.LevelChoiceDTO{ID: 2, Kind: "power", Ref: "Guerreiro", Estimated: true}); state.LevelChoices[0] != want {
		t.Errorf("a escolha de nível sem nível se leu %+v; want %+v", state.LevelChoices[0], want)
	}
	for what, rows := range map[string][]db.Row{
		"a coluna desconhecida": {hero, row("character_items", `{"id":5,"cor":"azul"}`)},
		"a tabela desconhecida": {hero, row("character_pets", `{"id":1}`)},
		"o filho sem pai":       {hero, row("character_item_choices", `{"itemId":9,"choice":"fogo"}`)},
		"a ficha sem a linha":   {sword},
	} {
		if _, err := sheetFromRows(rows); err == nil {
			t.Errorf("%s passou, e o que ela guarda sumiria da ficha", what)
		}
	}
}

// keepGoldenPictures guarda as imagens que os fatos do ouro citam: no app, o comando as guarda na transação do fato.
func keepGoldenPictures(t *testing.T, pools db.Pools) {
	t.Helper()
	for _, step := range readCharacterGoldenTimeline(t) {
		var id string
		fact, err := DecodeSheetFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("ler o passo %s: %v", step.Kind, err)
		}
		switch cited := fact.(type) {
		case sheet.PictureSet:
			id = *cited.Picture
		case sheet.PiecePictureSet:
			id = cited.PiecePicture.PictureID
		default:
			continue
		}
		if err := sqlcgen.New(pools.Writes).InsertPicture(t.Context(), sqlcgen.InsertPictureParams{
			ID: id, Mediatype: "image/jpeg", Content: []byte("ouro"),
		}); err != nil {
			t.Fatalf("guardar a imagem do ouro: %v", err)
		}
	}
}
