package table

import (
	"testing"

	"t20engine/domain/live"
)

// Os guardas do RASTREADOR DO MESTRE.
//
// As regras têm teste próprio no `live`, contra as bordas que cada issue
// nomeia. O que se prende aqui é a COMPOSIÇÃO — que a cena pergunta a coisa
// certa a cada regra, que é onde um argumento trocado passa por dado plausível.

func stateWith(activeScene bool, round, turn int, queue ...live.InitiativeEntry) *live.SessionRuntimeState {
	return &live.SessionRuntimeState{
		Scene: anActionScene(activeScene), Round: round, TurnIndex: turn, Initiative: queue,
	}
}

// Separar "não há para onde ir" de "o botão está quebrado" é o ponto: um botão
// aceso que recusa é pior que um apagado que explica. E são DOIS motivos
// diferentes de estar apagado — sem cena, e em cena sem ninguém na fila —, que
// é o que o contador diz enquanto o botão fica quieto.
func TestAdvanceOnlyLightsUpWithASceneAndATracker(t *testing.T) {
	arwen := live.InitiativeEntry{Label: "Arwen"}

	cases := []struct {
		name string
		st   *live.SessionRuntimeState
		want bool
	}{
		{"fora de cena, com fila", stateWith(false, 0, -1, arwen), false},
		{"em cena, sem fila", stateWith(true, 0, -1), false},
		{"em cena, com fila", stateWith(true, 0, -1, arwen), true},
		{"em combate", stateWith(true, 2, 0, arwen), true},
	}
	for _, c := range cases {
		v := ofViewGm(c.st)
		if v.CanAdvance != c.want {
			t.Errorf("%s: PodeAvancar = %v, quero %v", c.name, v.CanAdvance, c.want)
		}
	}
}

// O guarda da COMPOSIÇÃO: as duas regras recebem os
// mesmos argumentos e é fácil trocar um: passar `Round` onde vai `TurnIndex`
// compila, e a tela mente com números plausíveis. Aqui se afirma que as duas
// concordam sobre o estado.
func TestTheCounterAndTheAdvanceTellTheSameStory(t *testing.T) {
	queue := []live.InitiativeEntry{{Label: "Arwen"}, {Label: "Ogro"}}

	outside := ofViewGm(stateWith(false, 0, -1, queue...))
	if outside.Counter != "Fora de cena" {
		t.Errorf("fora de cena o contador diz %q", outside.Counter)
	}

	building := ofViewGm(stateWith(true, 0, -1, queue...))
	if building.Counter != "Rodada 0 · 2 na fila" {
		t.Errorf("montando a ordem o contador diz %q", building.Counter)
	}
	// Fora de combate o verbo é COMEÇAR, e o contador concorda dizendo que a
	// rodada ainda é 0.
	if building.Advance.Label != "Começar: Arwen" {
		t.Errorf("montando a ordem o botão diz %q", building.Advance.Label)
	}

	inCombat := ofViewGm(stateWith(true, 1, 0, queue...))
	if inCombat.Counter != "Rodada 1 · Turno 1/2 · padrão e movimento" {
		t.Errorf("em combate o contador diz %q", inCombat.Counter)
	}
	if inCombat.Advance.Label != "Próximo: Ogro" {
		t.Errorf("em combate o botão diz %q", inCombat.Advance.Label)
	}
}

// anActionScene monta a cena que o caso quer, ou nenhuma. Os casos deste arquivo
// são todos sobre o COMBATE, que é a cena de ação.
func anActionScene(on bool) *live.Scene {
	if !on {
		return nil
	}
	return &live.Scene{Kind: live.SceneAction, Number: 1, StandardLeft: true, MovementLeft: true}
}
