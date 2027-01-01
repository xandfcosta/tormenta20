package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"t20engine/infra/db"
	"t20engine/infra/journal"
)

// TODA GRAVAÇÃO NA PROJEÇÃO ENTRA NO MESMO COMMIT QUE O FATO QUE A EXPLICA.
//
// O diário só refaz uma linha do tempo se TODA mudança dela tiver virado fato
// (ver "projeção" no GLOSSARY.md). Este guarda pendura no detector de gravação
// (`writeWatch.observe`) e julga o COMMIT, e não o pedido: um fato gravado num
// commit e a projeção em outro dão uma linha do tempo que mente entre os dois.
//
// O QUE ELE COBRE é o `journaledProjections`. E não basta um fato qualquer no
// commit: o `factCoverage` diz o que a aplicação de cada tipo grava, e só isso
// ele absolve. Não há linha de base: o pedido que grava a projeção sem fato
// reprova pelo nome da rota.

// journaledProjection é a coluna que é projeção do diário numa tabela (vazia: a linha inteira), e se a linha
// NASCER ou MORRER também pede fato.
type journaledProjection struct {
	column          string
	birthsAndDeaths bool
}

// journaledProjections são as projeções do diário, por tabela.
//
// A sessão NASCE sem fato, porque a gênese dela é preguiçosa, e a que é apagada leva os fatos na cascata: só a
// regravação conta. A aba do tabuleiro, não: abrir é a gênese da linha do tempo dela, e fechar é o fato que a
// encerra.
var journaledProjections = map[string]journaledProjection{
	"sessions":    {column: "runtimeState"},
	"open_boards": {column: "state", birthsAndDeaths: true},
}

// rowsProjection é a FICHA e a CAMPANHA, que não são um JSON numa coluna: são as linhas de várias tabelas, e
// qualquer coluna delas, nascendo ou morrendo, muda o personagem ou a campanha. A que nasce também deve fato, como
// a aba.
var rowsProjection = journaledProjection{birthsAndDeaths: true}

// projectionOf é a projeção do diário numa tabela. A ficha e a campanha são as famílias de linhas
// (`db.SheetRows`, `db.CampaignRows`), as mesmas que dizem as tabelas da gênese de cada uma.
func projectionOf(table string) (journaledProjection, bool) {
	if projection, journaled := journaledProjections[table]; journaled {
		return projection, true
	}
	if db.SheetRows.Owns(table) || db.CampaignRows.Owns(table) {
		return rowsProjection, true
	}
	return journaledProjection{}, false
}

// projectionChanged diz se a linha gravada mudou uma projeção do diário. `before` nulo é a linha que nasceu ou
// morreu.
func projectionChanged(table string, columns []string, before, after []any) bool {
	projection, journaled := projectionOf(table)
	if !journaled {
		return false
	}
	if before == nil {
		return projection.birthsAndDeaths
	}
	// A LINHA INTEIRA é a projeção: a regravação igual já não chega aqui (o gancho a descarta).
	if projection.column == "" {
		return true
	}
	for i, name := range columns {
		if name == projection.column {
			return !reflect.DeepEqual(before[i], after[i])
		}
	}
	return false
}

// factCoverage é o que a aplicação de cada tipo de fato grava: a tabela, e as colunas quando ela grava só parte
// da linha (nenhuma coluna: a linha inteira). A gravação na projeção só passa se um fato do MESMO commit a cobre:
// o gesto que grava o fato da condição e o PV sem fato não pode passar inteiro, senão a dívida some da linha de
// base sem ser paga.
var factCoverage = map[string]map[string][]string{
	"session-genesis": {"sessions": nil},
	// A abertura e o retrato não mudam a projeção: a sessão gravada já é eles.
	"session-opened":   {},
	"session-portrait": {},
	"entry-joined":     {"sessions": nil},
	"entry-left":       {"sessions": nil},
	"entry-patched":    {"sessions": nil},
	// O teste estendido: a regra decide o fato, e ele muda a sessão.
	"extended-test-opened": {"sessions": nil},
	"extended-test-marked": {"sessions": nil},
	"extended-mark-undone": {"sessions": nil},
	"extended-test-closed": {"sessions": nil},
	// O perigo complexo aberto: idem.
	"complex-hazard-opened": {"sessions": nil},
	"hazard-clock-adjusted": {"sessions": nil},
	"complex-hazard-closed": {"sessions": nil},
	// A marca na fila: idem.
	"entry-marked":   {"sessions": nil},
	"entry-unmarked": {"sessions": nil},
	// A cena e as marcas dela: idem.
	"scene-opened":        {"sessions": nil},
	"scene-closed":        {"sessions": nil},
	"unarmed-miss-marked": {"sessions": nil},
	"until-hit-cleared":   {"sessions": nil},
	"mana-stolen-marked":  {"sessions": nil},
	"banner-folded":       {"sessions": nil},
	// A vez e os passos dela: idem.
	"turn-passed":           {"sessions": nil},
	"turn-taken-back":       {"sessions": nil},
	"combat-restarted":      {"sessions": nil},
	"first-turn-begun":      {"sessions": nil},
	"one-action-turn-set":   {"sessions": nil},
	"upkeep-paid":           {"sessions": nil},
	"bleeding-check-opened": {"sessions": nil},
	// Os vitais da linha: idem (a ficha muda por outro fato, o dela).
	"bleeding-check-rolled":  {"sessions": nil},
	"bleeding-damage-rolled": {"sessions": nil},
	"entry-vitals-set":       {"sessions": nil},
	// O golpe depois da proposta: idem (a dose na ficha é da linha dela).
	"attack-proposed":           {"sessions": nil},
	"extra-strike-taken":        {"sessions": nil},
	"follow-up-taken":           {"sessions": nil},
	"attack-paid":               {"sessions": nil},
	"attack-rerolled":           {"sessions": nil},
	"attack-cancelled":          {"sessions": nil},
	"extra-strike-given-back":   {"sessions": nil},
	"once-per-round-given-back": {"sessions": nil},
	"skill-test-rolled":         {"sessions": nil},
	"blast-fired":               {"sessions": nil},
	"spell-cast-rolled":         {"sessions": nil},
	"hazard-rolled":             {"sessions": nil},
	"attack-ruled":              {"sessions": nil},
	"maneuver-ruled":            {"sessions": nil},
	"damage-line-chosen":        {"sessions": nil},
	"attack-damage-rolled":      {"sessions": nil},
	"attack-damage-rerolled":    {"sessions": nil},
	"attack-dose-spent":         {"sessions": nil},
	"attack-cleared":            {"sessions": nil},
	"extra-strike-opened":       {"sessions": nil},
	"follow-up-opened":          {"sessions": nil},
	// A ação no turno: idem.
	"turn-actions-spent":   {"sessions": nil},
	"once-per-round-used":  {"sessions": nil},
	"target-aimed":         {"sessions": nil},
	"extra-movement-given": {"sessions": nil},
	"board-genesis":        {"open_boards": nil},
	"board-portrait":       {},
	"board-result":         {"open_boards": nil},
	"board-closed":         {"open_boards": nil},
	// A ficha: a gênese e o retrato não gravam nada, e todo fato carimba a versão da ficha (`characters.updatedAt`).
	// O nascimento e a cópia cobrem a ficha inteira (`wholeStateKinds`).
	"character-genesis":        {},
	"character-portrait":       {},
	"character-born":           {},
	"character-copied":         {},
	"condition-marked":         {"character_active_conditions": nil, "characters": {"updatedAt"}},
	"condition-cleared":        {"character_active_conditions": nil, "characters": {"updatedAt"}},
	"wild-shape-reverted":      {"character_wild_shape": nil, "character_wild_shape_primal": nil, "characters": {"updatedAt"}},
	"damage-set":               {"character_damage": nil, "character_nonlethal_damage": nil, "characters": {"updatedAt"}},
	"temp-pools-drained":       {"active_effects": nil, "characters": {"updatedAt"}},
	"temp-pool-restored":       {"active_effects": nil, "characters": {"updatedAt"}},
	"effect-applied":           {"active_effects": nil, "effect_cast_augments": nil, "effect_cast_catalysts": nil, "effect_charges": nil, "effect_partners": nil, "characters": {"updatedAt"}},
	"effect-charges-set":       {"effect_charges": nil, "characters": {"updatedAt"}},
	"partner-lent":             {"character_partner_loans": nil, "characters": {"updatedAt"}},
	"partners-returned":        {"character_partner_loans": nil, "characters": {"updatedAt"}},
	"partner-help-set":         {"effect_partners": nil, "characters": {"updatedAt"}},
	"partner-dismissed":        {"effect_partners": nil, "characters": {"updatedAt"}},
	"effects-ended":            {"active_effects": nil, "effect_cast_augments": nil, "effect_cast_catalysts": nil, "effect_charges": nil, "effect_partners": nil, "characters": {"updatedAt"}},
	"effects-expired":          {"active_effects": nil, "effect_cast_augments": nil, "effect_cast_catalysts": nil, "effect_charges": nil, "effect_partners": nil, "characters": {"updatedAt"}},
	"mounted":                  {"character_riding": nil, "characters": {"updatedAt"}},
	"dismounted":               {"character_riding": nil, "characters": {"updatedAt"}},
	"conditional-turned-on":    {"character_conditionals": nil, "characters": {"updatedAt"}},
	"conditional-turned-off":   {"character_conditionals": nil, "characters": {"updatedAt"}},
	"conditionals-expired":     {"character_conditionals": nil, "characters": {"updatedAt"}},
	"power-used":               {"character_power_uses": nil, "characters": {"updatedAt"}},
	"power-uses-reset":         {"character_power_uses": nil, "characters": {"updatedAt"}},
	"stance-entered":           {"character_stances": nil, "character_conditionals": nil, "characters": {"updatedAt"}},
	"stance-left":              {"character_stances": nil, "character_conditionals": nil, "characters": {"updatedAt"}},
	"stances-dropped":          {"character_stances": nil, "character_conditionals": nil, "characters": {"updatedAt"}},
	"item-added":               {"character_items": nil, "characters": {"updatedAt"}},
	"item-quantity-set":        {"character_items": {"quantity"}, "characters": {"updatedAt"}},
	"item-edited":              {"character_items": {"name", "quantity", "slots"}, "characters": {"updatedAt"}},
	"item-equipped":            {"character_items": {"equipped"}, "characters": {"updatedAt"}},
	"item-improved":            {"character_items": {"improvements", "material"}, "character_item_improvement_choices": nil, "character_item_doses": nil, "characters": {"updatedAt"}},
	"item-enchanted":           {"character_item_enchants": nil, "character_item_enchant_choices": nil, "characters": {"updatedAt"}},
	"item-resized":             {"character_items": {"slots"}, "character_oversized_weapons": nil, "characters": {"updatedAt"}},
	"item-choice-set":          {"character_item_choices": nil, "characters": {"updatedAt"}},
	"improvement-choice-set":   {"character_item_improvement_choices": nil, "characters": {"updatedAt"}},
	"item-made-by-owner":       {"character_item_made_by_owner": nil, "characters": {"updatedAt"}},
	"dose-loaded":              {"character_item_doses": nil, "characters": {"updatedAt"}},
	"dose-spent":               {"character_item_doses": nil, "characters": {"updatedAt"}},
	"dose-returned":            {"character_item_doses": nil, "characters": {"updatedAt"}},
	"attributes-set":           {"characters": {"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma", "updatedAt"}},
	"campaign-left":            {"characters": {"campaignId", "sourceCharacterId", "updatedAt"}},
	"picture-set":              {"character_pictures": nil, "characters": {"updatedAt"}},
	"piece-picture-set":        {"character_piece_pictures": nil, "characters": {"updatedAt"}},
	"tibar-set":                {"characters": {"tibar", "updatedAt"}},
	"proficiencies-set":        {"characters": {"proficiencies", "updatedAt"}},
	"sheet-choices-set":        {"characters": {"originChoices", "classChoices", "raceAbilityChoices", "raceAttributeChoices", "secondaryRaceChoices", "god", "updatedAt"}},
	"class-entered":            {"character_level_choices": nil, "characters": {"level", "updatedAt"}},
	"class-left":               {"character_level_choices": nil, "characters": {"level", "updatedAt"}},
	"class-level-set":          {"character_level_choices": nil, "character_training": nil, "character_training_to_choose": nil, "characters": {"level", "updatedAt"}},
	"training-received":        {"character_training": nil, "character_training_to_choose": nil, "character_level_choices": nil, "characters": {"updatedAt"}},
	"training-undone":          {"character_training": nil, "character_training_to_choose": nil, "character_level_choices": nil, "characters": {"updatedAt"}},
	"training-carried":         {"character_training": nil, "character_training_to_choose": nil, "characters": {"updatedAt"}},
	"training-lost":            {"character_training": nil, "character_training_to_choose": nil, "character_level_choices": nil, "characters": {"updatedAt"}},
	"level-lowered":            {"character_level_choices": nil, "characters": {"level", "updatedAt"}},
	"level-choice-swapped":     {"character_level_choices": nil, "characters": {"updatedAt"}},
	"power-choices-set":        {"character_level_choices": nil, "characters": {"updatedAt"}},
	"level-choices-placed":     {"character_level_choices": nil, "characters": {"updatedAt"}},
	"wild-shape-taken":         {"character_wild_shape": nil, "character_wild_shape_primal": nil, "characters": {"updatedAt"}},
	"wild-shape-left":          {"character_wild_shape": nil, "character_wild_shape_primal": nil, "characters": {"updatedAt"}},
	"granted-powers-set":       {"character_granted_powers": nil, "characters": {"updatedAt"}},
	"spell-learned":            {"character_spells": nil, "characters": {"updatedAt"}},
	"spell-forgotten":          {"character_spells": nil, "characters": {"updatedAt"}},
	"spell-memorized":          {"character_spells": {"prepared"}, "characters": {"updatedAt"}},
	"expertise-training-set":   {"character_expertises": {"trained"}, "characters": {"updatedAt"}},
	"expertise-attribute-set":  {"character_expertises": {"attribute"}, "characters": {"updatedAt"}},
	"custom-expertise-added":   {"character_expertises": nil, "characters": {"updatedAt"}},
	"custom-expertise-removed": {"character_expertises": nil, "characters": {"updatedAt"}},
	"item-removed":             {"character_items": nil, "character_item_enchants": nil, "character_item_enchant_choices": nil, "character_item_choices": nil, "character_item_improvement_choices": nil, "character_item_doses": nil, "character_oversized_weapons": nil, "character_item_made_by_owner": nil, "characters": {"updatedAt"}},
	// A campanha: a gênese e o retrato não gravam nada, e a abertura cobre a campanha inteira
	// (`wholeStateKinds`).
	"campaign-genesis":            {},
	"campaign-portrait":           {},
	"campaign-opened":             {},
	"campaign-renamed":            {"campaigns": {"name", "description", "updatedAt"}},
	"invite-rotated":              {"campaigns": {"inviteToken", "updatedAt"}},
	"campaign-handed-over":        {"campaigns": {"ownerId", "updatedAt"}},
	"npc-added":                   {"campaign_creatures": nil},
	"npc-rewritten":               {"campaign_creatures": {"name", "block", "updatedAt"}},
	"npc-erased":                  {"campaign_creatures": nil},
	"optional-rules-set":          {"campaign_ignored_rules": nil},
	"table-rule-added":            {"campaign_rules": nil},
	"table-rule-rewritten":        {"campaign_rules": {"characterId", "name", "conditions", "effect", "updatedAt"}},
	"table-rule-flipped":          {"campaign_rules": {"enabled", "updatedAt"}},
	"table-rule-removed":          {"campaign_rules": nil},
	"table-improvement-added":     {"campaign_improvements": nil},
	"table-improvement-rewritten": {"campaign_improvements": {"characterId", "name", "family", "effect", "updatedAt"}},
	"table-improvement-removed":   {"campaign_improvements": nil},
	"character-seated":            {"campaign_members": nil},
	"place-created":               {"campaign_places": nil},
	"place-scene-saved":           {"campaign_places": {"state", "updatedAt"}},
	"place-removed":               {"campaign_places": nil},
}

// projectionWrite é uma linha gravada numa projeção: as colunas que mudaram, ou nenhuma quando a linha nasceu
// ou morreu.
type projectionWrite struct {
	table   string
	changed []string
}

// unjournaledCommit acumula, numa conexão, o que o commit em curso gravou na projeção e os tipos de fato que
// ele gravou.
//
// O PERSONAGEM APAGADO leva a linha do tempo dele na cascata, como a sessão apagada: o commit cuja ficha só
// MORRE, e morre junto da linha de `characters`, não deve fato. Basta uma linha da ficha que nasce ou muda para ele
// dever de novo. A CAMPANHA APAGADA, pela mesma razão, com a linha de `campaigns`.
type unjournaledCommit struct {
	writes        []projectionWrite
	kinds         map[string]bool
	characterDied bool
	sheetLives    bool
	campaignDied  bool
	campaignLives bool
}

func (c *unjournaledCommit) see(table string, columns []string, before, after []any, died bool) {
	if table == "facts" {
		if c.kinds == nil {
			c.kinds = map[string]bool{}
		}
		for i, name := range columns {
			if kind, ok := after[i].(string); ok && name == "kind" {
				c.kinds[kind] = true
			}
		}
	}
	if db.SheetRows.Owns(table) {
		c.characterDied = c.characterDied || (died && table == "characters")
		c.sheetLives = c.sheetLives || !died
	}
	if db.CampaignRows.Owns(table) {
		c.campaignDied = c.campaignDied || (died && table == "campaigns")
		c.campaignLives = c.campaignLives || !died
	}
	if !projectionChanged(table, columns, before, after) {
		return
	}
	write := projectionWrite{table: table}
	for i := range columns {
		if before != nil && !reflect.DeepEqual(before[i], after[i]) {
			write.changed = append(write.changed, columns[i])
		}
	}
	// O CARIMBO PURO é aviso de versão, e não dado: a ficha aberta se repede quando ele muda, e nenhuma coluna
	// dela mudou. A ficha refeita da linha do tempo fica com o carimbo do último fato.
	if table == "characters" && slices.Equal(write.changed, []string{"updatedAt"}) {
		return
	}
	c.writes = append(c.writes, write)
}

// wholeStateKinds são os fatos que levam o estado inteiro lido de volta no comando que o escreveu: o nascimento e
// a cópia cobrem toda gravação em tabela da ficha do mesmo commit, e a abertura, toda gravação em tabela da
// campanha. A gênese NÃO está aqui: ela é gravada sozinha, no boot ou na semente, e cobrir tudo esconderia a
// gravação crua que viesse ao lado dela.
var wholeStateKinds = map[string]db.RowFamily{
	"character-born": db.SheetRows, "character-copied": db.SheetRows, "campaign-opened": db.CampaignRows,
}

// covered diz se um fato do commit cobre a gravação: a tabela, e cada coluna que mudou.
func (c *unjournaledCommit) covered(write projectionWrite) bool {
	for _, column := range append([]string{""}, write.changed...) {
		if !c.coveredColumn(write.table, column, write.changed == nil) {
			return false
		}
	}
	return true
}

// coveredColumn diz se algum fato do commit grava a coluna da tabela; a coluna vazia pergunta pela tabela, e
// `wholeRow` é a linha que nasceu ou morreu, que só o fato da linha inteira cobre.
func (c *unjournaledCommit) coveredColumn(table, column string, wholeRow bool) bool {
	for kind := range c.kinds {
		if family, whole := wholeStateKinds[kind]; whole && family.Owns(table) {
			return true
		}
		columns, writes := factCoverage[kind][table]
		if !writes {
			continue
		}
		if columns == nil || (column != "" && slices.Contains(columns, column)) || (column == "" && !wholeRow) {
			return true
		}
	}
	return false
}

// unjournaled é o que o commit gravou na projeção sem um fato que o cubra, e o tipo de fato que o guarda não
// sabe o que grava.
func (c *unjournaledCommit) unjournaled() []string {
	heroGone := c.characterDied && !c.sheetLives
	campaignGone := c.campaignDied && !c.campaignLives
	var found []string
	for kind := range c.kinds {
		if _, known := factCoverage[kind]; !known {
			found = append(found, "fato "+kind+" sem o que ele grava em factCoverage")
		}
	}
	for _, write := range c.writes {
		if heroGone && db.SheetRows.Owns(write.table) || campaignGone && db.CampaignRows.Owns(write.table) {
			continue
		}
		if !c.covered(write) {
			found = append(found, write.table)
		}
	}
	return found
}

var (
	journalViolationsM sync.Mutex
	journalViolations  = map[string]bool{}
)

// unjournaledViolations são as violações de um pedido, uma por tabela.
func unjournaledViolations(route string, tables []string) []string {
	seen := map[string]bool{}
	var violations []string
	for _, table := range tables {
		if seen[table] {
			continue
		}
		seen[table] = true
		if strings.HasPrefix(table, "fato ") {
			violations = append(violations, fmt.Sprintf("%s grava o %s", route, table))
			continue
		}
		violations = append(violations, fmt.Sprintf("%s grava %s.%s sem um fato no mesmo commit",
			route, table, columnOrRow(table)))
	}
	return violations
}

func recordJournalViolation(v string) {
	journalViolationsM.Lock()
	journalViolations[v] = true
	journalViolationsM.Unlock()
}

// reportJournalWatch reprova a suíte com o que gravou a projeção sem fato, com a rota e a tabela de cada caso. Não
// há linha de base: todo gesto grava pelo fato, e a dívida que voltar é vermelho, não linha num arquivo. Por isso
// ele julga também a suíte filtrada (`-run`), que acusa o que exercitou.
func reportJournalWatch(code int) int {
	journalViolationsM.Lock()
	defer journalViolationsM.Unlock()
	if len(journalViolations) == 0 {
		return code
	}
	found := slices.Sorted(maps.Keys(journalViolations))
	fmt.Fprintf(os.Stderr, "\n--- FAIL: TestEveryProjectionWriteCommitsWithItsFact\n")
	fmt.Fprintf(os.Stderr, "    %d pedidos gravaram a projeção sem o fato no mesmo commit, e a linha do tempo deixaria "+
		"de refazer a sessão ou a ficha: grave pelo decisor do fato (ver o cabeçalho de journal_watch_test.go):\n",
		len(found))
	for _, v := range found {
		fmt.Fprintf(os.Stderr, "    %s\n", v)
	}
	return 1
}

// O GUARDA acusa o que veio medir: a projeção gravada sem fato, e a gravada com
// o fato em OUTRO commit. Sem esta prova, o verde da suíte podia ser o de um
// gancho que nunca disparou.
func TestEveryProjectionWriteCommitsWithItsFact(t *testing.T) {
	f := newSceneFixture(t)
	watch := watchOf(f.s)
	sessionID := f.sessionID
	project := `UPDATE sessions SET runtimeState = json_set(runtimeState, '$.round', json_extract(runtimeState, '$.round') + 1) WHERE id = ?`
	fact := `INSERT INTO facts (timeline, position, kind, payload, recordedAt, sessionId)
		VALUES ('session/' || ?1, (SELECT COALESCE(MAX(position), 0) + 1 FROM facts WHERE timeline = 'session/' || ?1), ?2, '{}', '2026-12-14', ?1)`

	watch.begin()
	if _, err := f.s.pools.Writes.Exec(project, sessionID); err != nil {
		t.Fatalf("gravar a sessão: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("a sessão gravada sem fato deu %q; o guarda devia acusá-la", got)
	}

	watch.begin()
	if _, err := f.s.pools.Writes.Exec(fact, sessionID, "turn-passed"); err != nil {
		t.Fatalf("gravar o fato: %v", err)
	}
	if _, err := f.s.pools.Writes.Exec(project, sessionID); err != nil {
		t.Fatalf("gravar a sessão: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("o fato e a sessão em commits SEPARADOS deram %q; o guarda devia acusar a sessão", got)
	}

	watch.begin()
	if _, err := f.s.pools.Writes.Exec(`INSERT INTO open_boards (sessionId, boardId, state, openSeq, updatedAt)
		VALUES (?, 'sonda', '{}', 99, '2026-12-14')`, sessionID); err != nil {
		t.Fatalf("abrir a aba: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("a aba aberta sem fato deu %q; o guarda devia acusá-la", got)
	}
	watch.begin()
	if _, err := f.s.pools.Writes.Exec(`DELETE FROM open_boards WHERE sessionId = ? AND boardId = 'sonda'`, sessionID); err != nil {
		t.Fatalf("fechar a aba: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) == 0 {
		t.Errorf("a aba fechada sem fato deu %q; o guarda devia acusá-la", got)
	}

	watch.begin()
	tx, err := f.s.pools.Writes.Begin()
	if err != nil {
		t.Fatalf("abrir a transação: %v", err)
	}
	if _, err := tx.Exec(fact, sessionID, "turn-passed"); err != nil {
		t.Fatalf("gravar o fato: %v", err)
	}
	if _, err := tx.Exec(project, sessionID); err != nil {
		t.Fatalf("gravar a sessão: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("fechar a transação: %v", err)
	}
	if _, got := watch.check("POST", "/sonda"); len(got) != 0 {
		t.Errorf("o fato e a sessão no MESMO commit foram acusados: %q", got)
	}

	// O FATO SÓ COBRE O QUE A APLICAÇÃO DELE GRAVA: o da sessão, no mesmo commit, não absolve a ficha.
	if got := oneCommit(t, f, watch, func(tx *sql.Tx) {
		mustExec(t, tx, fact, sessionID, "turn-passed")
		mustExec(t, tx, project, sessionID)
		mustExec(t, tx, `UPDATE characters SET name = name || '!' WHERE id = ?`, f.charID)
	}); len(got) != 1 || !strings.Contains(got[0], "characters") {
		t.Errorf("a ficha gravada junto de um fato da sessão deu %q; o guarda devia acusar só a ficha", got)
	}

	// O TIPO QUE O GUARDA NÃO CONHECE é acusado pelo nome: sem saber o que ele grava, ele não absolve nada.
	if got := oneCommit(t, f, watch, func(tx *sql.Tx) {
		mustExec(t, tx, fact, sessionID, "sonda")
		mustExec(t, tx, project, sessionID)
	}); !slices.ContainsFunc(got, func(v string) bool { return strings.Contains(v, "fato sonda") }) {
		t.Errorf("o fato de tipo desconhecido deu %q; o guarda devia acusá-lo pelo nome", got)
	}

	// O FATO QUE O PONTO DE RETORNO DESFEZ não absolve: o gesto de dentro falhou, e só a sessão do de fora ficou.
	// Com o de dentro bem-sucedido, o mesmo fato absolve, e é o controle de que a sonda grava o que deve.
	ctx := journal.WithSavepointObserver(t.Context(), watch.markSavepoint)
	errInner := errors.New("o gesto de dentro falhou")
	innerFact := func(fails bool) []string {
		watch.begin()
		err := f.s.gestureTx.Do(ctx, "sonda", func(ctx context.Context) error {
			if _, err := f.s.gestureTx.Conn(ctx).ExecContext(ctx, project, sessionID); err != nil {
				return err
			}
			inner := f.s.gestureTx.Do(ctx, "sonda de dentro", func(ctx context.Context) error {
				if _, err := f.s.gestureTx.Conn(ctx).ExecContext(ctx, fact, sessionID, "turn-passed"); err != nil {
					return err
				}
				if fails {
					return errInner
				}
				return nil
			})
			if errors.Is(inner, errInner) {
				return nil
			}
			return inner
		})
		if err != nil {
			t.Fatalf("o gesto da sonda: %v", err)
		}
		_, got := watch.check("POST", "/sonda")
		return got
	}
	if got := innerFact(false); len(got) != 0 {
		t.Errorf("o fato do gesto de dentro que DEU CERTO foi acusado: %q", got)
	}
	if got := innerFact(true); len(got) == 0 {
		t.Errorf("o fato que o ponto de retorno desfez absolveu a sessão do gesto de fora; o guarda devia acusá-la")
	}
}

// oneCommit grava `body` numa transação e devolve o que o guarda do diário acusou nela.
func oneCommit(t *testing.T, f sceneFixture, watch *writeWatch, body func(*sql.Tx)) []string {
	t.Helper()
	watch.begin()
	tx, err := f.s.pools.Writes.Begin()
	if err != nil {
		t.Fatalf("abrir a transação: %v", err)
	}
	body(tx)
	if err := tx.Commit(); err != nil {
		t.Fatalf("fechar a transação: %v", err)
	}
	_, got := watch.check("POST", "/sonda")
	return got
}

func mustExec(t *testing.T, tx *sql.Tx, query string, args ...any) {
	t.Helper()
	if _, err := tx.Exec(query, args...); err != nil {
		t.Fatalf("gravar %q: %v", query, err)
	}
}

// columnOrRow é o que a violação diz que foi gravado: a coluna da projeção, ou a linha da ficha.
func columnOrRow(table string) string {
	if projection, _ := projectionOf(table); projection.column != "" {
		return projection.column
	}
	return "linha"
}
