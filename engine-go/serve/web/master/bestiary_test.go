package master

import (
	"testing"

	"t20engine/serve/web/routes"
)

// Uma base vazia produz `@get(”)`, que o navegador resolve para a página ATUAL:
// o filtro pareceria funcionar — a página recarrega — e não filtraria nada. É o
// defeito silencioso desta forma, e a resposta é recusar em vez de escolher um
// padrão que só um dos dois chamadores quer.
func TestTheBestiaryBaseHasNoDefault(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("uma cena sem Base foi montada em silêncio")
		}
	}()
	_ = BestiaryView{}.BestiaryBase()
}

// E a cena do mestre continua falando para a rota dela: o campo tem de chegar
// preenchido, senão cai no caso de cima.
func TestTheGmSceneTalksToTheGmRoute(t *testing.T) {
	v := cenaSemLivro().loadBestiary(BestiaryCriteria{CRMax: 20})
	if v.Base != routes.MasterBestiary {
		t.Errorf("a cena do mestre nasceu com Base %q", v.Base)
	}
}
