package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A FLAG DA POSTURA VIRA O ID DO PODER em tudo que a grava: o recibo, o situacional, o endereço de termo (no
// situacional e no silêncio do mestre), e o JSON dos efeitos, das regras da mesa, da sessão e dos fatos. O que
// não é a flag fica: o ID de um poder que CONTÉM o nome velho, e o mesmo nome dentro de uma palavra maior. E o
// NOME segue o valor: a coluna do recibo e as chaves dos fatos de postura viram `powerId`, também na linha do
// recibo dentro do fato de ficha inteira, na ordem em que estava; a chave `flag` do interruptor do modificador
// fica. A ficha tocada fica marcada para o boot gravar como ela ficou. O esquema é montado à mão, só com o que a
// migração toca.
func TestTheStanceFlagBecomesThePowerIDEverywhereItIsStored(t *testing.T) {
	ctx := context.Background()
	database, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range []string{
		`CREATE TABLE character_stances (characterId INTEGER, flag TEXT, steps INTEGER, pmPaid INTEGER)`,
		`CREATE TABLE character_conditionals (characterId INTEGER, conditionalId TEXT)`,
		`CREATE TABLE campaign_silences (campaignId INTEGER, characterId INTEGER, term TEXT)`,
		`CREATE TABLE active_effects (characterId INTEGER, catalogId TEXT, modifiers TEXT)`,
		`CREATE TABLE campaign_rules (id TEXT, conditions TEXT, effect TEXT)`,
		`CREATE TABLE campaign_grants (id TEXT, modifiers TEXT)`,
		`CREATE TABLE campaign_improvements (id TEXT, effect TEXT)`,
		`CREATE TABLE sessions (id INTEGER, runtimeState TEXT)`,
		`CREATE TABLE facts (id INTEGER, kind TEXT, characterId INTEGER, payload TEXT)`,
		`CREATE TABLE pending_character_migrations (characterId INTEGER PRIMARY KEY)`,
		`INSERT INTO character_stances VALUES (1, 'furia', 2, 4), (2, 'postura-muralha', 0, 2)`,
		`INSERT INTO character_conditionals VALUES (1, 'flag:furia'), (3, 'flag:terreno-natural'),
			(3, 'class.bardo.inspiracao-marcial::damage::::flagOn///inspiracao'),
			(4, 'x::attack::::flagOn///terreno-natural+furia')`,
		`INSERT INTO campaign_silences VALUES (7, 1, 'class.barbaro.furia::attack:rage::::flagOn///furia::melee'),
			(7, 2, 'x::defense::::flagOn///terreno-natural+postura-muralha::y')`,
		`INSERT INTO active_effects VALUES
			(5, 'class.barbaro.furia', '[{"condition":{"c":"flagOn","flag":"furia"},"amount":1}]'),
			(6, 'furia', '[{"amount":1}]')`,
		`INSERT INTO campaign_rules VALUES ('r', '[{"kind":"flag","value":"postura-torre"}]', '{"note":"furia-x"}')`,
		`INSERT INTO campaign_grants VALUES ('g', '[{"condition":{"flag":"inspiracao"}}]')`,
		`INSERT INTO campaign_improvements VALUES ('i', '{"flag":"postura-ariete"}')`,
		`INSERT INTO sessions VALUES (9, '{"pendingAttack":{"attackerStances":["furia","postura-foco-de-batalha"]}}')`,
		`INSERT INTO facts VALUES
			(1, 'stance-entered', 1, '{"flag":"furia","steps":2,"pmPaid":4}'),
			(2, 'stances-dropped', 1, '{"flags":["furia","inspiracao"]}'),
			(3, 'conditional-on', 1, '{"rows":[{"table":"character_conditionals","key":{"characterId":1,"conditionalId":"flag:furia"}}]}'),
			(4, 'power-used', 1, '{"powerId":"class.cavaleiro.postura-muralha-intransponivel"}'),
			(5, 'silence', NULL, '{"term":"x::damage::::flagOn///terreno-natural+inspiracao"}'),
			(6, 'character-portrait', 1, '{"rows":[{"table":"characters","key":{"id":1},"row":{"id":1}},{"table":"character_stances","key":{"characterId":1,"flag":"furia"},"row":{"characterId":1,"flag":"furia","steps":0,"pmPaid":2}},{"table":"character_conditionals","key":{"characterId":1,"conditionalId":"flag:furia"},"row":{"characterId":1,"conditionalId":"flag:furia"}}]}'),
			(7, 'effect-applied', 1, '{"modifiers":[{"condition":{"c":"flagOn","flag":"furia"}}]}')`,
	} {
		if _, err := database.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}

	raw, err := os.ReadFile("migrations/00047_stance_flag_is_power_id.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, _, _ := strings.Cut(string(raw), "-- +goose Down")
	if _, err := database.ExecContext(ctx, up); err != nil {
		t.Fatalf("rodar a migração: %v", err)
	}

	for _, c := range []struct{ query, want string }{
		{`SELECT group_concat(powerId, ' ') FROM (SELECT powerId FROM character_stances ORDER BY characterId)`,
			"class.barbaro.furia class.cavaleiro.postura-muralha-intransponivel"},
		{`SELECT conditionalId FROM character_conditionals WHERE characterId = 1`, "flag:class.barbaro.furia"},
		{`SELECT group_concat(conditionalId, ' ') FROM (SELECT conditionalId FROM character_conditionals WHERE characterId = 3 ORDER BY conditionalId)`,
			"class.bardo.inspiracao-marcial::damage::::flagOn///class.bardo.inspiracao flag:terreno-natural"},
		{`SELECT conditionalId FROM character_conditionals WHERE characterId = 4`,
			"x::attack::::flagOn///terreno-natural+class.barbaro.furia"},
		{`SELECT term FROM campaign_silences WHERE characterId = 1`,
			"class.barbaro.furia::attack:rage::::flagOn///class.barbaro.furia::melee"},
		{`SELECT term FROM campaign_silences WHERE characterId = 2`,
			"x::defense::::flagOn///terreno-natural+class.cavaleiro.postura-muralha-intransponivel::y"},
		{`SELECT modifiers FROM active_effects WHERE characterId = 5`,
			`[{"condition":{"c":"flagOn","flag":"class.barbaro.furia"},"amount":1}]`},
		{`SELECT catalogId FROM active_effects WHERE characterId = 6`, "furia"},
		{`SELECT conditions || ' ' || effect FROM campaign_rules`,
			`[{"kind":"flag","value":"class.cavaleiro.postura-torre-inabalavel"}] {"note":"furia-x"}`},
		{`SELECT modifiers FROM campaign_grants`, `[{"condition":{"flag":"class.bardo.inspiracao"}}]`},
		{`SELECT effect FROM campaign_improvements`, `{"flag":"class.cavaleiro.postura-ariete-implacavel"}`},
		{`SELECT runtimeState FROM sessions`,
			`{"pendingAttack":{"attackerStances":["class.barbaro.furia","class.cavaleiro.postura-foco-de-batalha"]}}`},
		{`SELECT payload FROM facts WHERE id = 1`, `{"steps":2,"pmPaid":4,"powerId":"class.barbaro.furia"}`},
		{`SELECT payload FROM facts WHERE id = 2`, `{"powerIds":["class.barbaro.furia","class.bardo.inspiracao"]}`},
		{`SELECT payload FROM facts WHERE id = 3`,
			`{"rows":[{"table":"character_conditionals","key":{"characterId":1,"conditionalId":"flag:class.barbaro.furia"}}]}`},
		{`SELECT payload FROM facts WHERE id = 4`, `{"powerId":"class.cavaleiro.postura-muralha-intransponivel"}`},
		{`SELECT payload FROM facts WHERE id = 5`, `{"term":"x::damage::::flagOn///terreno-natural+class.bardo.inspiracao"}`},
		{`SELECT payload FROM facts WHERE id = 6`, `{"rows":[{"table":"characters","key":{"id":1},"row":{"id":1}},` +
			`{"table":"character_stances","key":{"characterId":1,"powerId":"class.barbaro.furia"},` +
			`"row":{"characterId":1,"steps":0,"pmPaid":2,"powerId":"class.barbaro.furia"}},` +
			`{"table":"character_conditionals","key":{"characterId":1,"conditionalId":"flag:class.barbaro.furia"},` +
			`"row":{"characterId":1,"conditionalId":"flag:class.barbaro.furia"}}]}`},
		{`SELECT payload FROM facts WHERE id = 7`, `{"modifiers":[{"condition":{"c":"flagOn","flag":"class.barbaro.furia"}}]}`},
		{`SELECT group_concat(characterId, ' ') FROM (SELECT characterId FROM pending_character_migrations ORDER BY characterId)`,
			"1 2 3 4 5"},
	} {
		var got string
		if err := database.QueryRowContext(ctx, c.query).Scan(&got); err != nil {
			t.Fatalf("%s: %v", c.query, err)
		}
		if got != c.want {
			t.Errorf("%s\n  deu    %s\n  queria %s", c.query, got, c.want)
		}
	}
}
