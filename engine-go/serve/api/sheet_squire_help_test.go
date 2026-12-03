package api

import (
	"strings"
	"testing"
)

// A AJUDA DO ESCUDEIRO (p54): "você pode pagar 1 PM para receber ajuda do escudeiro em combate", e recebe uma ação
// de movimento — para se levantar, sacar um item ou trazer a montaria. O gesto é o Usar do poder: cobra o PM, e na
// vez de quem o tem acende a ação de movimento a mais do turno.

const squire = "class.cavaleiro.escudeiro"

func TestTheSquireHelpGivesAMovementActionOnYourTurn(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Sir Aldo", "Cavaleiro", 1, 0, 0)
	seedPowerChoices(t, f.s, id, `["`+squire+`"]`, `{}`)
	seedMember(t, f.s, f.campaignID, id)
	f.actionSceneWithTheGoblinFirst(t, "Sir Aldo", id, 1)

	before := mpOf(t, f.s, id)
	if refusal := powerCommand(t, f, id, "usa/"+squire, ""); !strings.Contains(refusal, "vez") {
		t.Errorf("fora da vez, a ajuda do escudeiro devia ser recusada dizendo que não é a vez: %q", refusal)
	}
	if spent := before - mpOf(t, f.s, id); spent != 0 {
		t.Fatalf("a recusa cobrou %d PM", spent)
	}

	passToTheCharacterWith(t, f, id)
	if refusal := powerCommand(t, f, id, "usa/"+squire, ""); refusal != "" {
		t.Fatalf("a ajuda do escudeiro na vez foi recusada: %q", refusal)
	}
	if spent := before - mpOf(t, f.s, id); spent != 1 {
		t.Errorf("a ajuda do escudeiro cobrou %d PM, e o livro cobra 1", spent)
	}
	if !stateOf(t, f.s.sessions, f.sessionID).Scene.ExtraMovementLeft {
		t.Error("a ajuda do escudeiro não deu a ação de movimento a mais do turno")
	}
	if refusal := powerCommand(t, f, id, "usa/"+squire, ""); !strings.Contains(refusal, "movimento") {
		t.Errorf("com a ação de movimento a mais ainda de pé, pedir outra devia ser recusado dizendo por quê: %q", refusal)
	}
	if spent := before - mpOf(t, f.s, id); spent != 1 {
		t.Errorf("a segunda ajuda, recusada, cobrou PM: %d no total", spent)
	}
}

// passToTheCharacterWith gira a vez até chegar no personagem `id`.
func passToTheCharacterWith(t *testing.T, f sceneFixture, id int64) {
	t.Helper()
	f.charID = id
	passToTheCharacter(t, f)
}
