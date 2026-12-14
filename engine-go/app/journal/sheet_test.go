package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"t20engine/infra/db"
	"t20engine/infra/db/dbvalue"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/db/testdb"
)

func TestMain(m *testing.M) { os.Exit(testdb.Run(m)) }

// sheetBench é um banco virgem com um herói gravado FORA do diário, como o que já existia antes dele: a linha
// do tempo do herói começa na primeira transação que mexe na ficha.
type sheetBench struct {
	database *sql.DB
	q        *sqlcgen.Queries
	hero     int64
}

func newSheetBench(t *testing.T) sheetBench {
	t.Helper()
	database, err := db.Open(testdb.Fresh(t))
	if err != nil {
		t.Fatalf("abrir o banco: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	q := sqlcgen.New(database)
	now := dbvalue.NowISO()
	owner, err := q.CreateUser(t.Context(), sqlcgen.CreateUserParams{
		Email: "diario@t20.local", Passwordhash: "x", Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("criar a conta: %v", err)
	}
	hero, err := q.CreateCharacter(t.Context(), sqlcgen.CreateCharacterParams{
		OwnerId: owner.ID, Name: "Combatente", Origin: "soldado", Level: 3, Size: "Médio", Displacement: 9,
		Proficiencies: "[]", RaceAttributeChoices: "{}", SecondaryRaceChoices: "[]",
		OriginChoices: "[]", ClassChoices: "{}", CreatedAt: now, UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("criar a ficha: %v", err)
	}
	if _, err := database.Exec(`DELETE FROM sheet_rows`); err != nil {
		t.Fatalf("esvaziar a espera da semente: %v", err)
	}
	return sheetBench{database: database, q: q, hero: hero}
}

// gesture grava `body` num gesto do app, que fecha pelo `InGesture`.
func (b sheetBench) gesture(t *testing.T, name string, body func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error) {
	t.Helper()
	ctx := WithGesture(t.Context(), func() string { return name })
	if err := InGesture(ctx, b.database, b.q, name, func(ctx context.Context, q *sqlcgen.Queries) error {
		return body(ConnOf(ctx, b.database), q)
	}); err != nil {
		t.Fatalf("o gesto %s falhou: %v", name, err)
	}
}

// replayMatchesTheDatabase refaz a ficha pela linha do tempo e a compara com a do banco.
func (b sheetBench) replayMatchesTheDatabase(t *testing.T) []Recorded {
	t.Helper()
	recorded, err := TimelineOf(t.Context(), b.q, CharacterTimeline(b.hero, 0))
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := ReplaySheet(recorded)
	if err != nil {
		t.Fatalf("refazer a ficha: %v", err)
	}
	shapes, err := db.SheetShapes(t.Context(), b.database)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := db.HeroRows(t.Context(), b.database, shapes, b.hero)
	if err != nil {
		t.Fatal(err)
	}
	stored := StateOfRows(rows)
	if !reflect.DeepEqual(withoutEmptyTables(replayed), stored) {
		t.Errorf("a ficha refeita pela linha do tempo não é a do banco:\nrefeita: %s\nbanco:   %s",
			mustJSON(t, replayed), mustJSON(t, stored))
	}
	return recorded
}

func withoutEmptyTables(s SheetState) SheetState {
	out := SheetState{}
	for table, rows := range s {
		if len(rows) > 0 {
			out[table] = rows
		}
	}
	return out
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// A LINHA DO TEMPO DO HERÓI, REFEITA, É A FICHA DO BANCO. A gênese é a ficha de antes do primeiro gesto que o
// diário viu; cada gesto depois grava só as linhas que mudou, e a cascata de um item (os encantos dele saem
// junto, sem o gatilho conseguir achar o herói) chega ao herói pelo item que passou pela mesma espera. A
// mudança que troca a chave tira a linha velha: nenhuma rota faz isso hoje, e o fato não pode depender disso.
func TestTheHeroTimelineReplaysToTheStoredSheet(t *testing.T) {
	b := newSheetBench(t)
	var sword int64
	b.gesture(t, "POST /espada", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
		item, err := q.CreateItem(t.Context(), sqlcgen.CreateItemParams{
			Characterid: b.hero, Catalogid: sql.NullString{String: "espada-longa", Valid: true}, Name: "Espada longa", Quantity: 1, Slots: 1,
			Improvements: "[]", Createdat: dbvalue.NowISO(),
		})
		sword = item.ID
		if err != nil {
			return err
		}
		_, err = conn.ExecContext(t.Context(), `INSERT INTO character_item_enchants (itemId, enchantId) VALUES (?, 'flamejante')`, sword)
		return err
	})
	b.gesture(t, "POST /vida", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
		_, err := conn.ExecContext(t.Context(), `UPDATE characters SET name = 'Combatente Ferido' WHERE id = ?`, b.hero)
		return err
	})
	b.gesture(t, "POST /regrava-igual", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
		_, err := conn.ExecContext(t.Context(), `UPDATE characters SET name = name WHERE id = ?`, b.hero)
		return err
	})
	b.gesture(t, "POST /postura", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
		_, err := conn.ExecContext(t.Context(), `INSERT INTO character_stances (characterId, flag) VALUES (?, 'defensiva')`, b.hero)
		return err
	})
	b.gesture(t, "POST /troca-a-chave", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
		_, err := conn.ExecContext(t.Context(), `UPDATE character_stances SET flag = 'ofensiva' WHERE characterId = ?`, b.hero)
		return err
	})
	b.gesture(t, "POST /larga", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
		_, err := conn.ExecContext(t.Context(), `DELETE FROM character_items WHERE id = ?`, sword)
		return err
	})

	recorded := b.replayMatchesTheDatabase(t)
	var gestures []string
	for _, r := range recorded[1:] {
		var result SheetResult
		if err := json.Unmarshal(r.Payload, &result); err != nil {
			t.Fatal(err)
		}
		gestures = append(gestures, result.Gesture)
	}
	want := []string{"POST /espada", "POST /vida", "POST /postura", "POST /troca-a-chave", "POST /larga"}
	if !reflect.DeepEqual(gestures, want) {
		t.Errorf("os gestos gravados foram %q, e o esperado era %q: o que regravou a linha igual não é fato", gestures, want)
	}
	var genesis SheetGenesis
	if err := json.Unmarshal(recorded[0].Payload, &genesis); err != nil {
		t.Fatal(err)
	}
	if len(genesis.Rows) != 1 || genesis.Rows[0].Table != "characters" {
		t.Errorf("a gênese tem de ser a ficha de antes da espada, só o herói; veio %s", mustJSON(t, genesis.Rows))
	}
}

// O fato da ficha diz em que sessão o gesto aconteceu: a ativa da campanha do herói, e nenhuma fora dela.
func TestTheSheetFactCarriesTheActiveSessionOfTheHero(t *testing.T) {
	b := newSheetBench(t)
	rename := func(name string) {
		b.gesture(t, "POST /nome", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
			_, err := conn.ExecContext(t.Context(), `UPDATE characters SET name = ? WHERE id = ?`, name, b.hero)
			return err
		})
	}
	rename("Fora da sessão")
	now := dbvalue.NowISO()
	var campaign, session int64
	if err := b.database.QueryRow(`INSERT INTO campaigns (name, ownerId, createdAt, updatedAt)
		SELECT 'C', ownerId, ?, ? FROM characters WHERE id = ? RETURNING id`, now, now, b.hero).Scan(&campaign); err != nil {
		t.Fatalf("criar a campanha: %v", err)
	}
	if _, err := b.database.Exec(`INSERT INTO campaign_members (campaignId, characterId, addedAt) VALUES (?, ?, ?)`,
		campaign, b.hero, now); err != nil {
		t.Fatalf("sentar o herói: %v", err)
	}
	if err := b.database.QueryRow(`INSERT INTO sessions (campaignId, sessionNumber, status, startedAt, createdAt, updatedAt)
		VALUES (?, 1, 'active', ?, ?, ?) RETURNING id`, campaign, now, now, now).Scan(&session); err != nil {
		t.Fatalf("abrir a sessão: %v", err)
	}
	rename("Na sessão")

	rows, err := b.database.Query(`SELECT COALESCE(duringSessionId, 0) FROM facts
		WHERE characterId = ? AND kind = 'sheet-result' ORDER BY id`, b.hero)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var during []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		during = append(during, id)
	}
	if want := []int64{0, session}; !reflect.DeepEqual(during, want) {
		t.Errorf("as sessões dos fatos foram %v, e o esperado era %v", during, want)
	}
}

// O herói apagado no próprio gesto não ganha fato: a linha do tempo dele saiu na cascata, e a espera fica vazia.
func TestAHeroDeletedInTheGestureLeavesNoFact(t *testing.T) {
	b := newSheetBench(t)
	b.gesture(t, "DELETE /heroi", func(conn sqlcgen.DBTX, q *sqlcgen.Queries) error {
		_, err := conn.ExecContext(t.Context(), `DELETE FROM characters WHERE id = ?`, b.hero)
		return err
	})
	var facts, staged int
	if err := b.database.QueryRow(`SELECT (SELECT COUNT(*) FROM facts), (SELECT COUNT(*) FROM sheet_rows)`).
		Scan(&facts, &staged); err != nil {
		t.Fatal(err)
	}
	if facts != 0 || staged != 0 {
		t.Errorf("o herói apagado deixou %d fatos e %d linhas na espera", facts, staged)
	}
}
