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

// characterTables é a ficha refeita como tabelas de linhas, em ordem de chave: a forma que o ouro guarda.
func characterTables(s sheet.CharacterState) map[string][]json.RawMessage {
	return tablesOf(s.RowState)
}

func tablesOf(s db.RowState) map[string][]json.RawMessage {
	out := map[string][]json.RawMessage{}
	for table, rows := range s.Rows {
		keys := make([]string, 0, len(rows))
		for key := range rows {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			out[table] = append(out[table], json.RawMessage(rows[key]))
		}
	}
	return out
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
	if len(steps) == 0 || steps[0].Kind != (sheet.CharacterGenesis{}).FactKind() {
		t.Fatalf("%s começa na gênese, e tem %d passos", characterGoldenTimeline, len(steps))
	}
	state := sheet.CharacterState{}
	for i, step := range steps {
		fact, err := sheet.DecodeCharacterFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := sheet.ApplyCharacterFact(&state, fact, step.RecordedAt); err != nil {
			t.Fatalf("passo %d (%s): o fato gravado deixou de se aplicar: %v", i+1, step.Kind, err)
		}
		got, _ := json.Marshal(characterTables(state))
		if step.After == nil {
			t.Errorf("o passo %d (%s) não tem `after`. A ficha que o código de hoje dá é esta — confira-a "+
				"antes de colá-la no arquivo:\n%s", i+1, step.Kind, got)
			continue
		}
		if compactCharacterJSON(t, got) != compactCharacterJSON(t, step.After) {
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
	for _, kind := range sheet.CharacterFactKinds() {
		if !present[kind] {
			t.Errorf("o kind %s não tem passo em %s: acrescente ao FIM um passo {\"kind\", \"recordedAt\", \"payload\"} sem "+
				"`after`, e o TestTheGoldenTimelineStillReplaysToTheSameSheets diz a ficha a conferir",
				kind, characterGoldenTimeline)
		}
	}
}

// O MESMO OURO, GRAVADO NAS TABELAS: cada fato passa pela projeção num banco de verdade, e as linhas que ficam são as
// que o ouro guarda. A ficha refeita em memória e as tabelas têm de dizer o mesmo depois de CADA fato, e não só no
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
	state := sheet.CharacterState{}
	for i, step := range readCharacterGoldenTimeline(t) {
		fact, err := sheet.DecodeCharacterFact(step.Kind, step.Payload)
		if err != nil {
			t.Fatalf("passo %d: %v", i+1, err)
		}
		if err := sheet.ApplyCharacterFact(&state, fact, step.RecordedAt); err != nil {
			t.Fatalf("passo %d (%s): %v", i+1, step.Kind, err)
		}
		var stored []db.Row
		if err := gestureTx.Do(t.Context(), "gravar o passo", func(ctx context.Context) error {
			conn, _ := journal.OpenTx(ctx)
			if slices.Contains(sheet.WholeSheetFactKinds, step.Kind) {
				if err := storeWholeSheet(ctx, conn, state.ID, step.Payload); err != nil {
					return err
				}
			} else if err := projectCharacterFact(ctx, conn, state.ID, fact.(journal.Fact), step.RecordedAt); err != nil {
				return err
			}
			stored, err = db.SheetRows.Rows(ctx, conn, state.ID)
			return err
		}); err != nil {
			t.Fatalf("passo %d (%s): %v", i+1, step.Kind, err)
		}
		inTables := db.RowState{}
		if err := inTables.Start(stored); err != nil {
			t.Fatal(err)
		}
		got, _ := json.Marshal(tablesOf(inTables))
		if compactCharacterJSON(t, got) != compactCharacterJSON(t, step.After) {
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
