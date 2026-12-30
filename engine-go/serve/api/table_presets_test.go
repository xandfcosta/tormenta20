package api

import (
	"fmt"
	"strings"
	"testing"

	"t20engine/domain/account"
)

const ambushDesk = `"layout":{"modules":[{"id":"board","x":0,"y":0,"w":18,"h":14}],"docks":{"left":["notes"],"top":["queue"],"bottom":["inbox"],"right":["group"]}}`

func presetsOf(t *testing.T, f sceneFixture, user int64) []account.DeskPreset {
	t.Helper()
	list, err := f.s.accountReads().DeskPresets(t.Context(), user)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// O preset é da CONTA: guardado numa sessão, aparece em qualquer mesa do mesmo mestre, e as barras vão junto.
func TestThePresetIsKeptInTheAccountWithTheDocks(t *testing.T) {
	f := newSceneFixture(t)
	body := f.posts(t, f.gm, f.tableUrl()+"/presets", `{"preset_name":"Emboscada",`+ambushDesk+`}`)
	if !strings.Contains(body, `id="gm-presets-list"`) || !strings.Contains(body, "Emboscada") {
		t.Errorf("a resposta não redesenha a lista com o preset novo: %s", body)
	}
	kept := presetsOf(t, f, f.gm)
	if len(kept) != 1 || kept[0].Name != "Emboscada" || len(kept[0].Layout.Docks["top"]) != 1 || kept[0].Layout.Modules[0].W != 18 {
		t.Fatalf("a conta guardou %+v", kept)
	}
	if page := f.requests(t, f.gm, "GET", f.tableUrl(), "").Body.String(); !strings.Contains(page, "Emboscada") {
		t.Error("a mesa aberta depois não traz o preset guardado")
	}

	// O MESMO NOME pergunta antes: o arranjo antigo não tem volta.
	wider := strings.Replace(ambushDesk, `"w":18`, `"w":20`, 1)
	body = f.posts(t, f.gm, f.tableUrl()+"/presets", `{"preset_name":"Emboscada",`+wider+`}`)
	if kept = presetsOf(t, f, f.gm); !strings.Contains(body, `"preset_taken":true`) || kept[0].Layout.Modules[0].W != 18 {
		t.Fatalf("o nome repetido não perguntou antes de trocar: ficou %+v, e a resposta foi %s", kept, body)
	}
	f.posts(t, f.gm, f.tableUrl()+"/presets", `{"preset_name":"Emboscada","preset_taken":true,`+wider+`}`)
	if kept = presetsOf(t, f, f.gm); len(kept) != 1 || kept[0].Layout.Modules[0].W != 20 {
		t.Fatalf("confirmar a troca deixou %+v; esperado o mesmo preset com o arranjo novo", kept)
	}

	f.posts(t, f.gm, fmt.Sprintf("%s/presets/%d/apagar", f.tableUrl(), kept[0].ID), "{}")
	if kept = presetsOf(t, f, f.gm); len(kept) != 0 {
		t.Errorf("apagado, o preset continua na conta: %+v", kept)
	}
}

func TestThePresetRefusalIsSaidAndKeepsNothing(t *testing.T) {
	f := newSceneFixture(t)
	body := f.posts(t, f.gm, f.tableUrl()+"/presets", `{"preset_name":"  ",`+ambushDesk+`}`)
	if !strings.Contains(body, "preset_error") || len(presetsOf(t, f, f.gm)) != 0 {
		t.Errorf("sem nome, a resposta foi %s", body)
	}
	body = f.posts(t, f.gm, f.tableUrl()+"/presets", `{"preset_name":"combate",`+ambushDesk+`}`)
	if !strings.Contains(body, "Combate já vem com o app") || len(presetsOf(t, f, f.gm)) != 0 {
		t.Errorf("com o nome de um que vem com o app, a resposta foi %s", body)
	}
}

// Só o mestre tem a mesa que se arruma, e ninguém apaga o preset de outra conta.
func TestThePresetOfAnotherAccountIsOutOfReach(t *testing.T) {
	f := newSceneFixture(t)
	if rec := f.requests(t, f.player, "POST", f.tableUrl()+"/presets", `{"preset_name":"Emboscada",`+ambushDesk+`}`); rec.Code != 403 {
		t.Errorf("o jogador guardou um preset pela mesa: %d", rec.Code)
	}
	theirs, err := f.s.accountCommands().KeepDeskPreset(t.Context(), f.player, account.DeskPreset{Name: "Do outro", Layout: account.DeskLayout{Modules: []account.DeskModule{{ID: "board", W: 18, H: 14}}}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.posts(t, f.gm, fmt.Sprintf("%s/presets/%d/apagar", f.tableUrl(), theirs), "{}")
	if len(presetsOf(t, f, f.player)) != 1 {
		t.Error("o mestre apagou o preset de outra conta")
	}
}
