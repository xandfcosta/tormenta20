package api

import (
	"context"
	"fmt"
	"testing"

	"t20engine/app"
	"t20engine/app/rest"
)

// A MONTARIA QUE VAI EMBORA LEVA O CAVALEIRO DO CHÃO (decisão do dono): o fim da cena, o descanso e o Tirar
// desmontam quem estava na montaria que eles levaram. Sem isso o "montado" ficava gravado, e a montaria invocada na
// cena seguinte chegava já com o paladino nela, sem o gesto Montar.

func TestTheMountThatLeavesTakesTheRiderOff(t *testing.T) {
	ends := []struct {
		name string
		end  func(t *testing.T, f sceneFixture, id int64)
	}{
		{"do fim da cena", func(t *testing.T, f sceneFixture, id int64) {
			if err := rest.NewScopes(f.s.gestureTx, f.s.catalogs).EndScene(context.Background(), app.Caller{ID: f.player}, id); err != nil {
				t.Fatalf("encerrar a cena: %v", err)
			}
		}},
		{"do descanso", func(t *testing.T, f sceneFixture, id int64) {
			if err := rest.NewScopes(f.s.gestureTx, f.s.catalogs).EndDay(context.Background(), app.Caller{ID: f.player}, id); err != nil {
				t.Fatalf("encerrar o dia: %v", err)
			}
		}},
		{"do Tirar", func(t *testing.T, f sceneFixture, id int64) {
			var effect int64
			if err := f.s.pools.Writes.QueryRowContext(context.Background(), `SELECT id FROM active_effects WHERE characterId = ? AND catalogId = ?`,
				id, sacredMountCall).Scan(&effect); err != nil {
				t.Fatalf("achar o efeito da invocação: %v", err)
			}
			if refusal := sheetPost(t, f, id, fmt.Sprintf("/efeitos/encerra/%d", effect), ""); refusal != "" {
				t.Fatalf("tirar a invocação foi recusado: %q", refusal)
			}
		}},
	}
	for _, c := range ends {
		t.Run(c.name, func(t *testing.T) {
			f, id := mountedPaladinIn(t)
			if refusal := powerCommand(t, f, id, "usa/"+sacredMountCall, ""); refusal != "" {
				t.Fatalf("invocar a montaria foi recusado: %q", refusal)
			}
			if refusal := powerCommand(t, f, id, "monta/"+sacredMountCall+":cavalo", ""); refusal != "" {
				t.Fatalf("montar a montaria invocada foi recusado: %q", refusal)
			}
			if !riding(t, f, id) {
				t.Fatal("o controle: montado na montaria invocada, a ficha não diz montado")
			}
			c.end(t, f, id)
			if refusal := powerCommand(t, f, id, "usa/"+sacredMountCall, ""); refusal != "" {
				t.Fatalf("invocar de novo foi recusado: %q", refusal)
			}
			if riding(t, f, id) {
				t.Errorf("depois %s, a montaria invocada de novo chegou com o paladino nela; montar é o gesto Montar", c.name)
			}
		})
	}
}

func riding(t *testing.T, f sceneFixture, id int64) bool {
	t.Helper()
	dto, ec := loadedSheet(t, f, id)
	_, mounted := dto.Ruleset.RidingOf(ec)
	return mounted
}

// O que NÃO desmonta: usar de novo com a montaria presente renova a invocação na mesma linha, e a montaria que a
// regra da mesa mantém não tem invocação para sair com o fim da cena.
func TestTheMountThatStaysKeepsTheRider(t *testing.T) {
	t.Run("usar de novo", func(t *testing.T) {
		f, id := mountedPaladinIn(t)
		for _, gesture := range []string{"usa/" + sacredMountCall, "monta/" + sacredMountCall + ":cavalo", "usa/" + sacredMountCall} {
			if refusal := powerCommand(t, f, id, gesture, ""); refusal != "" {
				t.Fatalf("%s foi recusado: %q", gesture, refusal)
			}
		}
		if !riding(t, f, id) {
			t.Error("invocar de novo a montaria presente derrubou o paladino dela")
		}
	})
	t.Run("a regra da mesa", func(t *testing.T) {
		f, id := mountedPaladinIn(t)
		seedsRule(t, f, "Montaria mundana", `[]`, keepsTheMount)
		if refusal := powerCommand(t, f, id, "monta/"+sacredMountCall+":cavalo", ""); refusal != "" {
			t.Fatalf("montar a montaria mundana foi recusado: %q", refusal)
		}
		if err := rest.NewScopes(f.s.gestureTx, f.s.catalogs).EndScene(context.Background(), app.Caller{ID: f.player}, id); err != nil {
			t.Fatalf("encerrar a cena: %v", err)
		}
		if !riding(t, f, id) {
			t.Error("o fim da cena derrubou o paladino da montaria que a regra mantém")
		}
	})
}
