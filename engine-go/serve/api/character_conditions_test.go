package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/sheet"
	"t20engine/infra/events"
)

// A validação de condições tinha uma CÓPIA da tabela do livro escrita à mão na
// API: 34 ids ao lado das 35 do catálogo. A que faltava era `enfeitiçado`, e
// aplicá-la dava 400 — na ficha do jogador e na do mestre.
//
// Este teste PERCORRE o catálogo em vez de repetir a lista, que é o que o
// repositório faz com dado transcrito do livro: repetir a tabela num `expect`
// só recria a cópia que desviou.
func TestEveryCatalogConditionIsAccepted(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	character := seedCharacter(t, s, owner, "Herói")
	path := "/personagens/" + id64(character) + "/conditions"

	conditions := book.Catalogs().Conditions
	if len(conditions) < 30 {
		t.Fatalf("o livro devolveu %d condições: a leitura está incompleta", len(conditions))
	}

	for _, condition := range conditions {
		id := condition.ID
		t.Run(id, func(t *testing.T) {
			body, _ := json.Marshal(map[string][]string{"activeConditions": {id}})

			rec := authed(t, s, owner, http.MethodPatch, path, string(body))

			// A única que o app deriva: quem a dá é a carga, e ela não entra por porta nenhuma. Escrita à mão, porque
			// perguntar à regra faria o esperado mudar junto com ela.
			if id == "sobrecarregado" {
				if rec.Code != http.StatusBadRequest {
					t.Errorf("condição derivada %q aceita com %d: %s", id, rec.Code, rec.Body.String())
				}
				return
			}
			if rec.Code != http.StatusOK {
				t.Errorf("condição %q recusada com %d: %s", id, rec.Code, rec.Body.String())
			}
		})
	}
}

// O outro lado da regra: um id que não é do livro continua sendo recusado, e a
// mensagem diz qual.
func TestAnUnknownConditionIsRejected(t *testing.T) {
	s := newTestServer(t)
	owner := seedUser(t, s, "dono@t20.local")
	character := seedCharacter(t, s, owner, "Herói")

	rec := authed(t, s, owner, http.MethodPatch, "/personagens/"+id64(character)+"/conditions",
		`{"activeConditions":["caido","enfeiticado","voando"]}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400, veio %d (%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "voando") {
		t.Errorf("a mensagem tem de nomear o id ofensivo, veio %s", rec.Body.String())
	}
}

// A TROCA DA LISTA PERGUNTA O MESMO que os gestos (ver GLOSSARY, **condição**), e só pelo que ENTRA: o osteon não
// recebe Envenenado (p228), e o que já estava gravado passa direto.
func TestTheConditionListAsksWhoCanReceiveWhatEnters(t *testing.T) {
	f := newSceneFixture(t)
	seedRaca(t, f.s, f.charID, "Osteon")
	path := "/personagens/" + id64(f.charID) + "/conditions"

	rec := authed(t, f.s, f.player, http.MethodPatch, path, `{"activeConditions":["envenenado"]}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "veneno") {
		t.Errorf("a lista deu Envenenado ao osteon: %d %s", rec.Code, rec.Body.String())
	}
	if got := conditions(t, f, f.charID); len(got) != 0 {
		t.Fatalf("a recusa gravou assim mesmo: %v", got)
	}

	if err := markConditions(t, f.s, f.charID, []string{"envenenado"}...); err != nil {
		t.Fatalf("gravar a marca antiga: %v", err)
	}
	rec = authed(t, f.s, f.player, http.MethodPatch, path, `{"activeConditions":["envenenado","caido"]}`)
	if rec.Code != http.StatusOK {
		t.Errorf("a marca antiga barrou a lista que só acrescenta Caído: %d %s", rec.Code, rec.Body.String())
	}
	if got := conditions(t, f, f.charID); len(got) != 2 {
		t.Errorf("a ficha ficou com %v; want a marca antiga e o Caído", got)
	}
}

// Marcar uma condição CARIMBA a ficha: o updatedAt é a versão que a ficha embutida e a fila da Mesa servem, e a
// condição saiu da linha para a tabela dela — sem o carimbo, a ficha aberta continuaria sem o Caído.
func TestMarkingAConditionStampsTheSheet(t *testing.T) {
	f := newSceneFixture(t)
	const old = "2020-01-01T00:00:00.000Z"
	if _, err := f.s.pools.Writes.ExecContext(t.Context(), "UPDATE characters SET updatedAt = ? WHERE id = ?", old, f.charID); err != nil {
		t.Fatal(err)
	}
	if rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/efeitos/condicao/caido?tab=conditionals", f.charID), ""); rec.Code != http.StatusOK {
		t.Fatalf("marcar pela ficha deu %d", rec.Code)
	}
	var stamp string
	if err := f.s.pools.Writes.QueryRowContext(t.Context(), "SELECT updatedAt FROM characters WHERE id = ?", f.charID).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	if stamp == old {
		t.Error("a ficha ganhou Caído e o carimbo continuou o de antes: a ficha aberta não seria relida")
	}
}

// A troca da lista também TIRA: o que fica de fora da lista nova sai da ficha. É a porta que a faxina do e2e usa
// para limpar a ficha, mandando a lista vazia.
func TestTheConditionListTakesOutWhatIsLeftOut(t *testing.T) {
	f := newSceneFixture(t)
	path := "/personagens/" + id64(f.charID) + "/conditions"
	if err := markConditions(t, f.s, f.charID, []string{"abalado", "caido"}...); err != nil {
		t.Fatalf("marcar as duas: %v", err)
	}

	if rec := authed(t, f.s, f.player, http.MethodPatch, path, `{"activeConditions":["caido"]}`); rec.Code != http.StatusOK {
		t.Fatalf("trocar a lista deu %d: %s", rec.Code, rec.Body.String())
	}
	if got := conditions(t, f, f.charID); len(got) != 1 || got[0] != "caido" {
		t.Errorf("a lista nova só tem Caído e a ficha ficou com %v", got)
	}
	if rec := authed(t, f.s, f.player, http.MethodPatch, path, `{"activeConditions":[]}`); rec.Code != http.StatusOK {
		t.Fatalf("limpar a lista deu %d: %s", rec.Code, rec.Body.String())
	}
	if got := conditions(t, f, f.charID); len(got) != 0 {
		t.Errorf("a lista vazia deixou %v na ficha", got)
	}
}

// markConditions põe as condições na ficha como um gesto do app as poria: na transação do gesto, que é onde o fato
// da ficha se grava.
func markConditions(t *testing.T, s *Server, characterID int64, mark ...string) error {
	t.Helper()
	return s.gestureTx.Do(t.Context(), "preparar o caso", sheetDecided(s, characterID,
		func(d *sheet.Decision, _ *sheet.CharacterDTO) error { return d.ChangeConditions(mark, nil) }))
}

// A CONDIÇÃO MARCADA NA FICHA AVISA A MESA AO VIVO, UMA VEZ.
//
// O motor deriva Defesa e perícias da condição, então uma marcada sem aviso faz o jogador e o mestre verem
// números diferentes do mesmo personagem. Quem avisa é o gateway dos comandos da ficha, por todos eles; um
// comando que avisasse também por conta própria faria toda tela que escuta refazer a ficha duas vezes.
func TestAConditionMarkedOnTheSheetTellsTheLiveTableOnce(t *testing.T) {
	f := newSceneFixture(t)
	subscription, stop := f.s.bus.Subscribe(events.OfCharacter(f.charID))
	defer stop()

	rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/efeitos/condicao/%s", f.charID, "abalado"), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("marcar abalado pela ficha deu %d: %s", rec.Code, rec.Body.String())
	}

	notices := 0
	for {
		select {
		case ev := <-subscription.C:
			if changed, ok := ev.(events.CharacterChanged); ok && changed.CharacterID == f.charID {
				notices++
			}
			continue
		default:
		}
		break
	}
	if notices != 1 {
		t.Errorf("marcar a condição avisou a ficha %d vez(es), quer 1: sem aviso a Mesa segue com a Defesa velha, "+
			"e em dobro toda tela que escuta refaz a ficha duas vezes", notices)
	}
}
