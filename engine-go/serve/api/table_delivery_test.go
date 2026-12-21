package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"t20engine/app/campaign"
	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/dbvalue"
)

// A ENTREGA: o mestre põe um item do livro na mochila de um personagem da campanha, durante a sessão, com as
// melhorias da mesa que cabem nele e que aquele personagem pode usar. É a forma de o mestre dar um item que muda
// a ficha, já que o item caseiro do jogador não muda nada.

func deliveryURL(f sceneFixture, characterID int64, verb string) string {
	return f.tableUrl() + "/elenco/" + strconv.FormatInt(characterID, 10) + "/entrega/" + verb
}

func deliverySignals(item, name string, improvements ...string) string {
	list := "[]"
	if len(improvements) > 0 {
		list = `["` + strings.Join(improvements, `","`) + `"]`
	}
	return fmt.Sprintf(`{"delivery_search":"","delivery_item":%q,"delivery_name":%q,"delivery_improvements":%s}`, item, name, list)
}

// seedsImprovement grava a melhoria da mesa da bancada pelo comando do mestre: `who` zero é a mesa inteira.
// Ela dá +1 em Luta. Devolve o id que o comando deu a ela.
func seedsImprovement(t *testing.T, f sceneFixture, name, family string, who int64) string {
	t.Helper()
	var character *int64
	if who != 0 {
		character = &who
	}
	return seedTableImprovement(t, f.s, f.campaignID, character, name, family,
		`{"kind":"adds","target":{"k":"expertise","name":"Luta"},"amount":1}`)
}

// seedTableImprovement grava a melhoria pelo comando do mestre e devolve o id que ela ganhou.
func seedTableImprovement(
	t *testing.T, s *Server, campaignID int64, characterID *int64, name, family, effect string,
) string {
	t.Helper()
	ctx := context.Background()
	then, err := engine.ParseRuleEffect(effect)
	if err != nil {
		t.Fatalf("o efeito da melhoria %q do caso não se lê: %v", name, err)
	}
	before := tableImprovementIDs(t, s, campaignID)
	if _, err := s.campaignCommands().SaveTableImprovement(ctx, masterOf(t, s, campaignID), campaignID,
		campaign.TableImprovementDraft{Name: name, CharacterID: characterID, Family: family, Effect: then}); err != nil {
		t.Fatalf("gravar a melhoria %q: %v", name, err)
	}
	for _, id := range tableImprovementIDs(t, s, campaignID) {
		if !slices.Contains(before, id) {
			return id
		}
	}
	t.Fatalf("a melhoria %q não nasceu na campanha %d", name, campaignID)
	return ""
}

// rewritesTableImprovement reescreve a melhoria pelo editor do mestre: `change` mexe no rascunho que a melhoria
// gravada dá.
func rewritesTableImprovement(
	t *testing.T, s *Server, campaignID int64, id string, change func(*campaign.TableImprovementDraft),
) {
	t.Helper()
	ctx := context.Background()
	stored, err := s.campaignReads().TableImprovements(ctx, campaignID)
	if err != nil {
		t.Fatalf("ler as melhorias da campanha %d: %v", campaignID, err)
	}
	i := slices.IndexFunc(stored, func(improvement campaign.StoredTableImprovement) bool { return improvement.ID == id })
	if i < 0 {
		t.Fatalf("a melhoria %q não está na campanha %d", id, campaignID)
	}
	draft := campaign.TableImprovementDraft{ID: id, Name: stored[i].Name, CharacterID: stored[i].CharacterID,
		Family: stored[i].Family, Effect: stored[i].Effect}
	change(&draft)
	if _, err := s.campaignCommands().SaveTableImprovement(ctx, masterOf(t, s, campaignID), campaignID, draft); err != nil {
		t.Fatalf("reescrever a melhoria %q: %v", id, err)
	}
}

func tableImprovementIDs(t *testing.T, s *Server, campaignID int64) []string {
	t.Helper()
	stored, err := s.campaignReads().TableImprovements(context.Background(), campaignID)
	if err != nil {
		t.Fatalf("ler as melhorias da campanha %d: %v", campaignID, err)
	}
	ids := make([]string, len(stored))
	for i, improvement := range stored {
		ids[i] = improvement.ID
	}
	return ids
}

type deliveredRow struct {
	catalogID, name, improvements string
	equipped                      sql.NullString
}

func deliveredItems(t *testing.T, f sceneFixture, characterID int64) []deliveredRow {
	t.Helper()
	rows, err := f.s.pools.Writes.QueryContext(context.Background(),
		"SELECT COALESCE(catalogId, ''), name, improvements, equipped FROM character_items WHERE characterId = ? ORDER BY id", characterID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := []deliveredRow{}
	for rows.Next() {
		var row deliveredRow
		if err := rows.Scan(&row.catalogID, &row.name, &row.improvements, &row.equipped); err != nil {
			t.Fatal(err)
		}
		out = append(out, row)
	}
	return out
}

func TestTheGMDeliversABookItemWithATableImprovement(t *testing.T) {
	f := newSceneFixture(t)
	inCampaign(t, f, f.charID)
	blade := seedsImprovement(t, f, "Lâmina do Barão", "weapon", f.charID)

	body := f.posts(t, f.gm, deliveryURL(f, f.charID, "gravar"), deliverySignals("espada-longa", "Espada do Barão", blade))

	if !strings.Contains(body, "Espada do Barão foi para a mochila de") {
		t.Errorf("a entrega não disse que deu certo:\n%s", firstRows(body, 8))
	}
	items := deliveredItems(t, f, f.charID)
	if len(items) != 1 {
		t.Fatalf("a mochila tem %d itens; want 1, o entregue", len(items))
	}
	got := items[0]
	if got.catalogID != "espada-longa" || got.name != "Espada do Barão" || got.improvements != `["`+blade+`"]` {
		t.Errorf("o item entregue é %+v; want a espada longa chamada Espada do Barão, com a Lâmina do Barão", got)
	}
	if got.equipped.Valid {
		t.Errorf("o item entregue chegou %q; ele chega GUARDADO, e quem o usa é o jogador", got.equipped.String)
	}
}

// Sem nome e sem melhoria, é o espólio do livro: o item com o nome dele.
func TestThePlainDeliveryKeepsTheBookName(t *testing.T) {
	f := newSceneFixture(t)
	inCampaign(t, f, f.charID)

	f.posts(t, f.gm, deliveryURL(f, f.charID, "gravar"), deliverySignals("espada-longa", "   "))

	items := deliveredItems(t, f, f.charID)
	if len(items) != 1 || items[0].name != "Espada longa" || items[0].improvements != "[]" {
		t.Errorf("a entrega simples gravou %+v; want a Espada longa do livro, sem melhoria", items)
	}
}

// A recusa é do SERVIDOR, e ela é a fronteira: o pedido se monta à mão.
func TestTheDeliveryRefusesWhatDoesNotFit(t *testing.T) {
	f := newSceneFixture(t)
	inCampaign(t, f, f.charID)
	other := seedCharacterAtLevel(t, f.s, f.player, "Outro", "Guerreiro", 3, 0, 2)
	seedMember(t, f.s, f.campaignID, other)
	inCampaign(t, f, other)
	blade := seedsImprovement(t, f, "Lâmina do Barão", "weapon", f.charID)
	theirs := seedsImprovement(t, f, "Só do outro", "weapon", other)
	badge := seedsImprovement(t, f, "Insígnia", "apparel", 0)

	cases := []struct {
		name, signals, refusal string
	}{
		{"melhoria de outro personagem", deliverySignals("espada-longa", "", theirs), "não é para este personagem"},
		{"melhoria que não cabe no item", deliverySignals("espada-longa", "", badge), "não cabe em"},
		{"melhoria que não existe nesta mesa", deliverySignals("espada-longa", "", "melhoria-da-mesa-9"), "não existe mais"},
		{"melhoria do livro", deliverySignals("espada-longa", "", "melhoria-certeira"), "só as melhorias da mesa"},
		{"melhoria repetida", deliverySignals("espada-longa", "", blade, blade), "duas vezes"},
		{"item que não existe", deliverySignals("espada-de-plastico", ""), "não existe no livro"},
		{"item que não recebe melhoria", deliverySignals("pocao-de-compreensao", "", blade), "não recebe melhoria"},
		{"sem item", deliverySignals("", ""), "escolha o item"},
		{"nome comprido", deliverySignals("espada-longa", strings.Repeat("a", 81)), "80"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// A conta é do subteste: um caso que vaze não pode reprovar os seguintes por ele.
			before := len(deliveredItems(t, f, f.charID))
			body := f.posts(t, f.gm, deliveryURL(f, f.charID, "gravar"), c.signals)
			if !strings.Contains(body, `role="alert"`) || !strings.Contains(body, c.refusal) {
				t.Errorf("a recusa não veio com %q:\n%s", c.refusal, firstRows(body, 8))
			}
			if items := deliveredItems(t, f, f.charID); len(items) != before {
				t.Errorf("a entrega recusada gravou %+v", items[before:])
			}
		})
	}
}

// A trava do Elenco vale para a entrega: o id viaja no caminho, e o caminho é digitável.
func TestTheGMDeliversOnlyToTheCampaignCast(t *testing.T) {
	f := newSceneFixture(t)
	outsider := seedCharacterAtLevel(t, f.s, f.player, "Forasteiro", "Guerreiro", 3, 0, 2)

	body := f.posts(t, f.gm, deliveryURL(f, outsider, "gravar"), deliverySignals("espada-longa", ""))

	if !strings.Contains(body, "não é jogador desta campanha") {
		t.Errorf("a recusa não veio:\n%s", firstRows(body, 6))
	}
	if items := deliveredItems(t, f, outsider); len(items) != 0 {
		t.Errorf("o forasteiro recebeu %+v", items)
	}
}

// Só o mestre entrega: o jogador põe item na própria mochila pela ficha, e o item dele não muda nada.
func TestThePlayerDeliversNothing(t *testing.T) {
	f := newSceneFixture(t)
	inCampaign(t, f, f.charID)

	rec := f.requests(t, f.player, http.MethodPost, deliveryURL(f, f.charID, "gravar"), deliverySignals("espada-longa", ""))

	if rec.Code != http.StatusForbidden {
		t.Errorf("o jogador entregou um item: %d", rec.Code)
	}
	if items := deliveredItems(t, f, f.charID); len(items) != 0 {
		t.Errorf("o pedido do jogador gravou %+v", items)
	}
}

// O diálogo oferece só as melhorias que cabem no item escolhido e que aquele personagem pode usar.
func TestTheDeliveryOffersOnlyTheImprovementsThatFit(t *testing.T) {
	f := newSceneFixture(t)
	inCampaign(t, f, f.charID)
	other := seedCharacterAtLevel(t, f.s, f.player, "Outro", "Guerreiro", 3, 0, 2)
	seedMember(t, f.s, f.campaignID, other)
	seedsImprovement(t, f, "Lâmina do Barão", "weapon", f.charID)
	seedsImprovement(t, f, "Só do outro", "weapon", other)
	seedsImprovement(t, f, "Insígnia", "apparel", 0)

	body := f.posts(t, f.gm, deliveryURL(f, f.charID, "rascunho"), deliverySignals("espada-longa", ""))

	if !strings.Contains(body, "Lâmina do Barão") {
		t.Errorf("o diálogo não oferece a Lâmina do Barão, que cabe na espada e é deste personagem:\n%s", firstRows(body, 12))
	}
	for _, absent := range []string{"Só do outro", "Insígnia"} {
		if strings.Contains(body, absent) {
			t.Errorf("o diálogo oferece %q, que não cabe na espada ou não é deste personagem", absent)
		}
	}
}

// O espólio simples soma na pilha que já existe, como o gesto do jogador; a pilha cheia é recusa no diálogo, e
// não uma falha.
func TestTheDeliveryRefusesAStackPastTheCeiling(t *testing.T) {
	f := newSceneFixture(t)
	inCampaign(t, f, f.charID)
	potion := book.ItemByID("pocao-de-compreensao")
	if _, err := f.s.pools.Writes.ExecContext(context.Background(),
		`INSERT INTO character_items (characterId, catalogId, name, quantity, slots, improvements, createdAt) VALUES (?, ?, ?, ?, ?, '[]', ?)`,
		f.charID, potion.ID, potion.Name, sheet.MaxItemQuantity, potion.Slots, dbvalue.NowISO()); err != nil {
		t.Fatal(err)
	}

	rec := f.requests(t, f.gm, http.MethodPost, deliveryURL(f, f.charID, "gravar"), deliverySignals(potion.ID, ""))

	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `role="alert"`) || !strings.Contains(body, strconv.Itoa(sheet.MaxItemQuantity)) {
		t.Errorf("a pilha cheia não voltou como recusa no diálogo: %d\n%s", rec.Code, firstRows(body, 6))
	}
}
