package api

import (
	"strconv"
	"strings"
	"testing"

	"t20engine/domain/board"
)

// A peça ocupa no mapa o espaço que a ficha diz (p107, p261), e a acompanha no meio da cena.

// horsemanOnTheMap é um cavaleiro com um cavalo, a pé, na vez e com a peça já no tabuleiro.
func horsemanOnTheMap(t *testing.T) (sceneFixture, string) {
	t.Helper()
	f := newSceneFixture(t)
	seedClasse(t, f.s, f.charID, "Cavaleiro", 5)
	seedPowerChoices(t, f.s, f.charID, `["class.cavaleiro.caminho-montaria"]`, `{}`)
	return f, putsOnTheMap(t, f)
}

func putsOnTheMap(t *testing.T, f sceneFixture) string {
	t.Helper()
	f.actionSceneWithTheGoblinFirst(t, "Cavaleiro da vez", f.charID, 2)
	f.seedOpenBoard(t, "stone")
	entry := entryOnTurn(t, f)
	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/pecas", `{"map_selection":"`+entry+`"}`)
	b := nowBoard(t, f)
	if len(b.Tokens) != 1 {
		t.Fatalf("o mapa ficou com %d peças, esperado 1", len(b.Tokens))
	}
	return b.Tokens[0].ID
}

func mustRide(t *testing.T, f sceneFixture) {
	t.Helper()
	if refusal := powerCommand(t, f, f.charID, "monta/"+knightsHorse, ""); refusal != "" {
		t.Fatalf("montar foi recusado: %q", refusal)
	}
}

func mustDismount(t *testing.T, f sceneFixture) {
	t.Helper()
	if refusal := sheetPost(t, f, f.charID, "/efeitos/montaria", ""); refusal != "" {
		t.Fatalf("desmontar foi recusado: %q", refusal)
	}
}

func wantsSide(t *testing.T, f sceneFixture, id string, side int, when string) {
	t.Helper()
	if token := board.FindToken(nowBoard(t, f), id); token.Footprint != side {
		t.Errorf("%s, a peça ocupa %d×%d (%s); esperado %d×%d", when, token.Footprint, token.Footprint, token.Size, side, side)
	}
}

func TestTheMountedPieceTakesTheSpaceOfTheMount(t *testing.T) {
	f, id := horsemanOnTheMap(t)
	wantsSide(t, f, id, 1, "a pé")
	mustRide(t, f)
	wantsSide(t, f, id, 2, "no cavalo")
	mustDismount(t, f)
	wantsSide(t, f, id, 1, "de volta a pé")
}

func TestThePieceBornMountedAlreadyTakesTheSpace(t *testing.T) {
	f := newSceneFixture(t)
	seedClasse(t, f.s, f.charID, "Cavaleiro", 5)
	seedPowerChoices(t, f.s, f.charID, `["class.cavaleiro.caminho-montaria"]`, `{}`)
	mustRide(t, f)
	wantsSide(t, f, putsOnTheMap(t, f), 2, "posta no mapa já montada")
}

// A Feroz Aprimorada torna o druida Grande e não mexe no deslocamento (p63): é o tamanho sozinho que muda a peça.
func TestTheDruidInAGrandeShapeTakesTheSpace(t *testing.T) {
	f := newSceneFixture(t)
	seedClasse(t, f.s, f.charID, "Druida", 10)
	seedPowerChoices(t, f.s, f.charID, `["class.druida.forma-selvagem","class.druida.forma-selvagem-aprimorada"]`, `{}`)
	id := putsOnTheMap(t, f)
	wantsSide(t, f, id, 1, "na forma humana")
	shape := `{"wild_form":"feroz","wild_tier":"aprimorada","wild_damage":"corte","wild_move":""}`
	if refusal := powerCommand(t, f, f.charID, "forma-selvagem", shape); refusal != "" {
		t.Fatalf("a transformação foi recusada: %q", refusal)
	}
	wantsSide(t, f, id, 2, "na Feroz Aprimorada")
}

// O tamanho que o mestre pôs à mão vale até o tamanho da FICHA mudar (decisão do dono): o dano no meio do combate não o
// desfaz, e montar, sim.
func TestTheSizeTheGMChoseLastsUntilTheSheetSizeChanges(t *testing.T) {
	f, id := horsemanOnTheMap(t)
	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/pecas/"+id+"/editar", `{"token_name":"Gigante","token_size":"Enorme"}`)
	wantsSide(t, f, id, 3, "aumentada pelo mestre")
	if refusal := sheetPost(t, f, f.charID, "/efeitos/condicao/lento", ""); refusal != "" {
		t.Fatalf("aplicar o Lento foi recusado: %q", refusal)
	}
	wantsSide(t, f, id, 3, "com a ficha mudada, e o tamanho dela não")
	mustRide(t, f)
	wantsSide(t, f, id, 2, "no cavalo, depois da escolha do mestre")
}

// A criatura do livro e a que o mestre guardou no elenco trazem o tamanho do bloco, e não um quadrado para todas.
func TestTheCreatureOfTheQueueIsBornOnTheMapWithItsSize(t *testing.T) {
	f := newSceneFixture(t)
	f.seedOpenBoard(t, "stone")
	f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/do-verbete", `{"creature":"ogro","npc_name":"Gruk"}`)
	f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/"+strconv.FormatInt(f.dbCast(t)[0].ID, 10)+"/na-fila", "{}")
	f.posts(t, f.gm, f.tableUrl()+"/bestiario/enviar", `{"creature":"ogro","entry_hp":130,"entry_initiative":5,"entry_copies":1}`)

	var chosen []string
	for _, row := range stateOf(t, f.s.sessions, f.sessionID).Initiative {
		chosen = append(chosen, row.ID)
	}
	if len(chosen) != 2 {
		t.Fatalf("a fila tem %d linhas, esperado o NPC do elenco e o Ogro do livro", len(chosen))
	}
	f.posts(t, f.gm, f.tableUrl()+"/tabuleiro/pecas", `{"map_selection":"`+strings.Join(chosen, ",")+`"}`)

	tokens := nowBoard(t, f).Tokens
	if len(tokens) != 2 {
		t.Fatalf("o mapa ficou com %d peças, esperado 2", len(tokens))
	}
	for _, token := range tokens {
		wantsSide(t, f, token.ID, 2, token.Label+" recém-posto no mapa")
	}
}
