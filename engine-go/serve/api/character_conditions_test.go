package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
	"t20engine/infra/db/sqlcgen"
	"t20engine/infra/journal"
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

			// A que o app deriva (Sobrecarregado, da carga) não entra por porta nenhuma (`engine.HandMarkRefusal`).
			if engine.HandMarkRefusal(id) != nil {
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
	if _, err := f.s.db.ExecContext(t.Context(), "UPDATE characters SET updatedAt = ? WHERE id = ?", old, f.charID); err != nil {
		t.Fatal(err)
	}
	if rec := f.requests(t, f.player, http.MethodPost,
		fmt.Sprintf("/personagens/%d/efeitos/condicao/caido?tab=conditionals", f.charID), ""); rec.Code != http.StatusOK {
		t.Fatalf("marcar pela ficha deu %d", rec.Code)
	}
	var stamp string
	if err := f.s.db.QueryRowContext(t.Context(), "SELECT updatedAt FROM characters WHERE id = ?", f.charID).Scan(&stamp); err != nil {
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
	return journal.InGesture(t.Context(), s.db, s.queries, "preparar o caso", func(ctx context.Context, q *sqlcgen.Queries) error {
		return sheet.ChangeConditions(ctx, q, characterID, mark, nil)
	})
}
