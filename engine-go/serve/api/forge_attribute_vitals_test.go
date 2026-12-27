package api

import (
	"net/http"
	"strconv"
	"testing"

	"t20engine/domain/sheet"
)

// fereOHeroi grava o dano DIRETO no banco: é o arranjo do caso, não o código
// sob teste. O caminho de ferir de verdade é o da Mesa, e trazê-lo para cá
// poria dois handlers na frente da pergunta.
func fereOHeroi(t *testing.T, f sceneFixture, id, currentHP, currentPM int64) {
	t.Helper()
	arrangePools(t, f.s, id, func(p sheet.Pools) (sheet.Pools, error) {
		p.HpCurrent, p.MpCurrent = currentHP, currentPM
		return p, nil
	})
}

func osVitaisDe(t *testing.T, f sceneFixture, id int64) (pv, pvMax, pm, pmMax int64) {
	t.Helper()
	pool := poolsOf(t, f.s, id)
	return pool.HpCurrent, pool.HpMax, pool.MpCurrent, pool.MpMax
}

// umHeroiForjado devolve o id de um herói recém-nascido e o endereço dos
// atributos dele.
func umHeroiForjado(t *testing.T, f sceneFixture) (int64, string) {
	t.Helper()
	rec := postaAForja(t, f, f.player, "/personagens/nova", aFolhaPreenchida())
	id := oIDDoDestino(t, rec.Header().Get("Location"))
	return id, "/personagens/" + strconv.FormatInt(id, 10) + "/atributos"
}

// O atual ACOMPANHA o delta do máximo, nos dois sentidos, e o passo de atributo NÃO CURA.
//
// O gesto aceita qualquer herói do dono, forjado há um minuto ou no meio de um combate: a ficha não guarda se ainda
// está nascendo. Descer um atributo e devolver o ponto são dois cliques que não mudam nada nela; se o passo enchesse o
// poço, eles curariam a Lenda com 3 de 180 PV, e o dano é do mestre.
func TestTheAttributeStepWalksTheWoundedPoolWithTheMax(t *testing.T) {
	f := newSceneFixture(t)
	id, attributes := umHeroiForjado(t, f)

	// O elfo tem Constituição −1: com a base em +1 o total é 0, e o guerreiro de
	// nível 1 fica com 20 de PV máximo. Os números são escritos à mão de
	// propósito — derivá-los do motor os faria andar junto com o defeito.
	if code := postaAForja(t, f, f.player, attributes+"/constitution/1", nil).Code; code != http.StatusOK {
		t.Fatalf("subir a Constituição respondeu %d", code)
	}
	if pv, pvMax, _, _ := osVitaisDe(t, f, id); pv != 20 || pvMax != 20 {
		t.Fatalf("o herói recém-nascido está em %d/%d e devia estar CHEIO em 20/20", pv, pvMax)
	}

	fereOHeroi(t, f, id, 3, 0)

	// Base +2 num elfo dá Con +1: +1 de PV máximo por nível, e o nível é 1.
	if code := postaAForja(t, f, f.player, attributes+"/constitution/2", nil).Code; code != http.StatusOK {
		t.Fatalf("subir a Constituição de novo respondeu %d", code)
	}
	if pv, pvMax, _, _ := osVitaisDe(t, f, id); pv != 4 || pvMax != 21 {
		t.Errorf("o ferido ficou em %d/%d, e acompanhando o delta seria 4/21", pv, pvMax)
	}

	// E DE VOLTA: o mesmo delta para baixo desfaz exatamente o passo.
	if code := postaAForja(t, f, f.player, attributes+"/constitution/1", nil).Code; code != http.StatusOK {
		t.Fatalf("descer a Constituição respondeu %d", code)
	}
	if pv, pvMax, _, _ := osVitaisDe(t, f, id); pv != 3 || pvMax != 20 {
		t.Errorf("a volta deixou %d/%d, e o ciclo tem de fechar exato em 3/20 — "+
			"é isso que impede o gesto de virar uma bomba de PV", pv, pvMax)
	}
}

// O CONTROLE do conserto.
//
// A razão escrita no chamador — "o herói ainda está sendo forjado, então ele
// fica com os poços CHEIOS" — continua valendo, e é ela que impede alguém de
// abrir a ficha com 18 de 20 PV sem nunca ter apanhado. O que deixou de
// acontecer é a CURA de quem apanhou.
func TestTheNewbornStillLeavesTheForgeWithFullPools(t *testing.T) {
	f := newSceneFixture(t)
	id, attributes := umHeroiForjado(t, f)

	if pv, pvMax, pm, pmMax := osVitaisDe(t, f, id); pv != pvMax || pm != pmMax {
		t.Fatalf("o herói nasceu em %d/%d PV e %d/%d PM, e devia nascer CHEIO", pv, pvMax, pm, pmMax)
	}
	// Cheio continua cheio quando o máximo SOBE: Constituição livre 2 leva o elfo
	// a Con +1, e o poço acompanha.
	if code := postaAForja(t, f, f.player, attributes+"/constitution/2", nil).Code; code != http.StatusOK {
		t.Fatalf("subir a Constituição respondeu %d", code)
	}
	if pv, pvMax, _, _ := osVitaisDe(t, f, id); pv != 21 || pvMax != 21 {
		t.Errorf("o recém-nascido ficou em %d/%d, e cheio segue cheio em 21/21", pv, pvMax)
	}
}
