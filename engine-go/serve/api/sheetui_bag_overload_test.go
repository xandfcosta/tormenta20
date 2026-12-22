package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"t20engine/app"
	"t20engine/infra/journal"
)

// Entre o limite e o dobro a mochila aceita, porque há regra para quem passa (p141), e o
// aviso diz o que ela faz com ESTE personagem: o anão não perde deslocamento (p20), mas a
// penalidade de armadura vale para ele. Acima do dobro o livro proíbe, e ela recusa.
func TestOverloadTellsTheDwarfApartAndTheBagRefusesPastTheDouble(t *testing.T) {
	for _, c := range []struct {
		race, wants, refuses string
	}{
		{"anao", "deslocamento sem redução (Devagar e Sempre)", "-3m de deslocamento"},
		{"elfo", "-3m de deslocamento", "Devagar e Sempre"},
	} {
		t.Run(c.race, func(t *testing.T) {
			f := newSceneFixture(t)
			form := aFolhaPreenchida()
			form.Set("race", c.race)
			id := oIDDoDestino(t, postaAForja(t, f, f.player, "/personagens/nova", form).Header().Get("Location"))

			// Força 0: limite 10, dobro 20. O kit desta folha ocupa 8, então 6 a mais dão 14.
			if refusal := customItem(t, f, id, `{"item_name":"Barril","item_qty":1,"item_slots":6}`); refusal != "" {
				t.Fatalf("a mochila recusou passar do limite, e isso tem regra: %q", refusal)
			}
			page := fmt.Sprintf("/personagens/%s?tab=bag", strconv.FormatInt(id, 10))
			body := f.requests(t, f.player, http.MethodGet, page, "").Body.String()
			if !strings.Contains(body, "Sobrecarregado (p141): -5 em Acrobacia, Furtividade e Ladinagem") {
				t.Fatal("o aviso de sobrecarga não saiu com a penalidade de armadura: o caso não mede nada")
			}
			if !strings.Contains(body, c.wants) {
				t.Errorf("o aviso não diz %q", c.wants)
			}
			if strings.Contains(body, c.refuses) {
				t.Errorf("o aviso diz %q", c.refuses)
			}

			// 14 + 7 = 21 passa do dobro; a recusa diz o número e o teto.
			refusal := customItem(t, f, id, `{"item_name":"Bigorna","item_qty":1,"item_slots":7}`)
			if !strings.Contains(refusal, "21") || !strings.Contains(refusal, "20") {
				t.Errorf("passar do dobro não foi recusado com os números: %q", refusal)
			}
			// 14 + 6 = 20 é exatamente o dobro, e cabe.
			if refusal := customItem(t, f, id, `{"item_name":"Saco","item_qty":1,"item_slots":6}`); refusal != "" {
				t.Errorf("o dobro exato foi recusado: %q", refusal)
			}

			// EDITAR para crescer além do dobro também é recusado; para encolher, nunca.
			barrel := sheetNameItem(t, f, id, "Barril")
			edit := fmt.Sprintf("/personagens/%d/itens/%d/edita?tab=bag", id, barrel.ID)
			grown := f.requests(t, f.player, http.MethodPost, edit, `{"item_name":"Barril","item_qty":1,"item_slots":7}`)
			if refusal := bagRefusal(t, grown.Body.String()); refusal == "" {
				t.Error("editar o item para passar do dobro foi aceito")
			}
			shrunk := f.requests(t, f.player, http.MethodPost, edit, `{"item_name":"Barril","item_qty":1,"item_slots":1}`)
			if refusal := bagRefusal(t, shrunk.Body.String()); refusal != "" {
				t.Errorf("encolher o item foi recusado: %q", refusal)
			}
		})
	}
}

// MARCAR A CATEGORIA MAIOR PÕE UM ESPAÇO NA MOCHILA (p106), e o teto do dobro da carga vale para ele como para o
// item novo (p141). Desmarcar tira o espaço, e passa mesmo com a mochila acima do dobro.
func TestMarkingOversizedRespectsTheDoubleLoad(t *testing.T) {
	f := newSceneFixture(t)
	id := oIDDoDestino(t, postaAForja(t, f, f.player, "/personagens/nova", aFolhaPreenchida()).Header().Get("Location"))
	commands, player := f.s.characterCommands(), app.Caller{ID: f.player}
	asPlayer := journal.WithActor(t.Context(), f.player)

	// Força 0: dobro 20. O kit desta folha ocupa 8, a espada 1, e o barril 11: a mochila fica no dobro exato.
	sword, err := commands.AddCatalogItem(asPlayer, player, id, "espada-longa")
	if err != nil {
		t.Fatal(err)
	}
	if refusal := customItem(t, f, id, `{"item_name":"Barril","item_qty":1,"item_slots":11}`); refusal != "" {
		t.Fatalf("o controle: o barril cabe no dobro exato, e foi recusado: %q", refusal)
	}
	err = commands.ToggleOversizedWeapon(asPlayer, player, id, sword)
	if err == nil || !strings.Contains(err.Error(), "21") || !strings.Contains(err.Error(), "20") {
		t.Fatalf("marcar a espada no dobro exato deu %v; want a recusa com 21 e 20", err)
	}
	if marked := sheetNameItem(t, f, id, "Espada longa").Slots; marked != 1 {
		t.Fatalf("a recusa mudou o espaço da espada para %v", marked)
	}

	barrel := sheetNameItem(t, f, id, "Barril")
	if err := commands.RemoveItem(asPlayer, player, id, barrel.ID); err != nil {
		t.Fatal(err)
	}
	if err := commands.ToggleOversizedWeapon(asPlayer, player, id, sword); err != nil {
		t.Fatalf("marcar a espada com folga foi recusado: %v", err)
	}
	if refusal := customItem(t, f, id, `{"item_name":"Bigorna","item_qty":1,"item_slots":10}`); refusal != "" {
		t.Fatalf("o controle: a bigorna cabe no dobro exato, e foi recusada: %q", refusal)
	}
	if err := commands.ToggleOversizedWeapon(asPlayer, player, id, sword); err != nil {
		t.Errorf("desmarcar a espada no dobro foi recusado: %v", err)
	}
}
