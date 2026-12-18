package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"t20engine/domain/creature"
	"t20engine/infra/db/sqlcgen"
)

// Os guardas do EDITOR DE BLOCO (ALE-269).
//
// A forma do bloco tem guarda em `creature/block.go` (a validação) e a cópia do
// livro tem o oráculo do `piloto_verbete_para_bloco`. O que se prende aqui é o
// que só existe DESDE o editor: que o rascunho atravessa os gestos de forma sem
// perder o que estava digitado, que a AUSÊNCIA de mana sobrevive à ida e à volta
// pelo formulário, que a recusa fala DENTRO do editor, e que o id do rascunho não
// alcança o elenco de outra campanha.

// dbNpc lê o bloco guardado pelo nome, para as asserções não dependerem do
// id que o banco escolheu.
func dbNpc(t *testing.T, f sceneFixture, name string) creature.Block {
	t.Helper()
	for _, npc := range f.s.tableScene.CampaignCast(context.Background(), f.campaignID) {
		if npc.Name != name {
			continue
		}
		rows, err := f.s.fixtureWrites().ListCampaignCreatures(context.Background(), f.campaignID)
		if err != nil {
			t.Fatalf("ler o elenco: %v", err)
		}
		for _, l := range rows {
			if l.Name != name {
				continue
			}
			var block creature.Block
			if err := json.Unmarshal([]byte(l.Block), &block); err != nil {
				t.Fatalf("o bloco de %q está ilegível: %v", name, err)
			}
			return block
		}
	}
	t.Fatalf("%q não está no elenco", name)
	return creature.Block{}
}

// Acrescentar um ataque PRECISA do servidor (Datastar não tem laço no cliente),
// e é aí que mora o risco: se o gesto gravasse, "Cancelar desfaz de verdade"
// seria mentira; se ele não devolvesse o rascunho inteiro, o nome que estava
// sendo digitado sumiria no clique.
//
// Este caso afirma as duas metades de uma vez: o banco continua vazio E o nome
// volta na resposta.
func TestTheShapeGestureNeitherSavesNorLosesWhatWasTyped(t *testing.T) {
	f := newSceneFixture(t)

	response := f.posts(t, f.gm,
		f.tableUrl()+"/elenco/npc/rascunho/ataque/nova",
		bodyDraft(`"id":0,"nome":"Ogro Capitão","conjura":false,"bloco":{`+minimalBlock+`}`))

	if cast := f.s.tableScene.CampaignCast(context.Background(), f.campaignID); len(cast) != 0 {
		t.Errorf("acrescentar um ataque GRAVOU no elenco: %+v", cast)
	}
	// O nome volta DENTRO de `rascunho`, e a asserção lê a CHAVE em vez de
	// procurar o texto na resposta inteira: `Contains(resposta, "Ogro Capitão")`
	// passa verde com o sinal renomeado, porque o texto continua no corpo — ligado
	// a coisa nenhuma.
	if name := responseDraft(t, response)["nome"]; name != "Ogro Capitão" {
		t.Errorf("o rascunho voltou com nome %v, esperado o que estava sendo digitado:\n%s", name, response)
	}
	// A LINHA nova volta como HTML, e não só como sinal: um `data-bind` para uma
	// posição que a tela não desenhou é um campo que não existe.
	if !strings.Contains(response, `id="npc-attacks"`) {
		t.Errorf("a lista de ataques não foi redesenhada:\n%s", response)
	}
	// O CAMINHO do campo vai escrito à mão: derivá-lo do `rowField` da cena
	// faria o esperado sair do código sob teste.
	if !strings.Contains(response, "draft.bloco.attacks.0.name") {
		t.Errorf("a linha nova não tem onde escrever o nome:\n%s", response)
	}
	// E o botão de TIRAR a linha aponta para ESTA mesa.
	//
	// O fragmento é desenhado a partir de uma `View` mínima, montada com os dois
	// ids do pedido (`commandCtx.sessionView`). É um sítio com um modo de falha
	// silencioso: uma view montada sem eles produziria
	// `/campanhas/0/sessoes/0/…`, um endereço que EXISTE, responde 403, e devolve
	// uma tela que não mudou — a mesma família que a prévia das notas já teve.
	remove := f.tableUrl() + "/elenco/npc/rascunho/ataque/0/remover"
	if !strings.Contains(response, remove) {
		t.Errorf("o botão de tirar a linha não aponta para %s:\n%s", remove, response)
	}
}

// Índice fora por um é a classe de erro clássica desta operação, e o sintoma na
// mesa é o pior possível: o mestre clica no lixo do terceiro ataque e some o
// segundo, que ele acabou de escrever.
func TestRemovingARowRemovesThatRow(t *testing.T) {
	f := newSceneFixture(t)
	three := `"attacks":[{"name":"Clava"},{"name":"Mordida"},{"name":"Cauda"}],"skills":[],"specialAbilities":[]`
	response := f.posts(t, f.gm,
		f.tableUrl()+"/elenco/npc/rascunho/ataque/1/remover",
		bodyDraft(`"id":0,"nome":"Hidra","conjura":false,"bloco":{"nd":1,"tipo":"monstro","size":"grande","hp":10,"defesa":10,"deslocamento":"9m",`+three+`}`))

	if strings.Contains(response, "Mordida") {
		t.Errorf("a linha do meio sobreviveu ao remover:\n%s", response)
	}
	for _, survivor := range []string{"Clava", "Cauda"} {
		if !strings.Contains(response, survivor) {
			t.Errorf("%q sumiu junto com a linha removida:\n%s", survivor, response)
		}
	}
}

// O índice vem do BOTÃO, e o botão pode ser de uma tela velha — outra aba já
// tirou a linha. Um `panic` aqui derrubaria a resposta inteira; a recusa com o
// número diz o que aconteceu.
func TestARowThatDoesNotExistRefusesInsteadOfBlowingUp(t *testing.T) {
	f := newSceneFixture(t)
	response := f.posts(t, f.gm,
		f.tableUrl()+"/elenco/npc/rascunho/ataque/7/remover",
		bodyDraft(`"id":0,"nome":"Ogro","conjura":false,"bloco":{`+minimalBlock+`}`))
	if !strings.Contains(response, "draft_error") {
		t.Errorf("a linha inexistente não recusou:\n%s", response)
	}
}

// A linha de PM só existe em quem conjura — o Centauro Xamã tem 20 PM (p290), o
// Bandido não tem linha nenhuma —, e um zero ali diria "tem mana e está sem", que
// é outro estado e o errado na hora de gastar.
//
// O formulário não sabe digitar "ausente": ele guarda um número e um interruptor.
// Este caso prende a tradução nos DOIS sentidos, porque é onde ela se perde.
func TestTheAbsenceOfManaSurvivesTheForm(t *testing.T) {
	f := newSceneFixture(t)
	base := f.tableUrl() + "/elenco/npc/rascunho/salvar"

	// Sem conjurar: o número no formulário é ignorado e o bloco fica SEM a linha.
	f.posts(t, f.gm, base,
		bodyDraft(`"id":0,"nome":"Bandido","conjura":false,"bloco":{`+minimalBlock+`,"pm":7}`))
	if pm := dbNpc(t, f, "Bandido").PM; pm != nil {
		t.Errorf("o Bandido guardou %d PM sem conjurar — a ausência virou número", *pm)
	}

	// Conjurando: o número atravessa.
	f.posts(t, f.gm, base,
		bodyDraft(`"id":0,"nome":"Centauro Xamã","conjura":true,"bloco":{`+minimalBlock+`,"pm":20}`))
	pm := dbNpc(t, f, "Centauro Xamã").PM
	if pm == nil || *pm != 20 {
		t.Errorf("o Centauro Xamã guardou %v PM, esperado 20", pm)
	}
}

// Campo opcional com `omitempty` sai AUSENTE do sinal, e um `data-bind` para um
// caminho ausente escreve a palavra "undefined" dentro da caixa — que o mestre
// então salva como o efeito do ataque.
//
// O guarda é sobre o que o servidor MANDA: os campos opcionais têm de estar lá,
// com valor vazio, e não faltando.
func TestTheFormIsNotBornWithTheWordUndefined(t *testing.T) {
	f := newSceneFixture(t)
	withEmptyOptionals := `"attacks":[{"name":"Clava","attackBonus":7,"damage":"1d6+3"}],` +
		`"skills":[{"name":"Furtividade","bonus":5}],"specialAbilities":[]`
	f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/rascunho/salvar",
		bodyDraft(`"id":0,"nome":"Ogro","conjura":false,"bloco":{"nd":1,"tipo":"monstro","size":"grande","hp":10,"defesa":10,"deslocamento":"9m",`+withEmptyOptionals+`}`))

	id := npcId(t, f, "Ogro")
	open := f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/"+id+"/editar", "{}")
	for _, field := range []string{`"special"`, `"nota"`, `"pm"`} {
		if !strings.Contains(open, field) {
			t.Errorf("o campo %s não veio no rascunho — a caixa dele nasceria escrita \"undefined\":\n%s", field, open)
		}
	}
}

// A recusa do `gmCommand` sai por padrão no `command_error`, que é o rodapé do
// mestre — e o editor é um DIÁLOGO por cima dele. Salvar sem nome não diria
// absolutamente nada, porque a frase ficaria atrás do painel.
//
// E a frase é em PORTUGUÊS: "creature name is required" ao lado de uma caixa
// escrita "Nome" manda o mestre procurar um campo que não existe.
func TestSavingWithoutANameSpeaksInsideTheEditor(t *testing.T) {
	f := newSceneFixture(t)
	response := f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/rascunho/salvar",
		bodyDraft(`"id":0,"nome":"","conjura":false,"bloco":{`+minimalBlock+`}`))

	if !strings.Contains(response, "draft_error") || !strings.Contains(response, "precisa de um nome") {
		t.Errorf("a recusa não falou no editor:\n%s", response)
	}
	if cast := f.s.tableScene.CampaignCast(context.Background(), f.campaignID); len(cast) != 0 {
		t.Errorf("o NPC sem nome foi gravado assim mesmo: %+v", cast)
	}
}

// O id vem do RASCUNHO, que vem do navegador: sem a conferência de campanha, o
// mestre de uma mesa reescreveria a preparação de outra. É a mesma trava que o
// `campaignNpc` já fazia para o caminho, e o editor tinha de reusá-la em vez
// de confiar no número que chegou.
func TestTheEditorDoesNotReachAnotherCampaignsCast(t *testing.T) {
	f := newSceneFixture(t)
	// Um NPC guardado numa campanha VIZINHA do mesmo mestre.
	neighbor := seedCampaign(t, f.s, f.gm)
	now := "2026-01-01T00:00:00Z"
	row, err := f.s.fixtureWrites().CreateCampaignCreature(context.Background(), sqlcgen.CreateCampaignCreatureParams{
		Campaignid: neighbor, Name: "Vilão da vizinha",
		Block:     `{` + minimalBlock + `}`,
		Createdat: now, Updatedat: now,
	})
	if err != nil {
		t.Fatalf("semear o NPC vizinho: %v", err)
	}
	restartCampaignTimelineOf(t, f.s, neighbor)

	response := f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/rascunho/salvar",
		bodyDraft(`"id":`+strconv.FormatInt(row.ID, 10)+`,"nome":"Sequestrado","conjura":false,"bloco":{`+minimalBlock+`}`))

	if !strings.Contains(response, "não é desta campanha") {
		t.Errorf("o editor aceitou reescrever o elenco da vizinha:\n%s", response)
	}
	after, err := f.s.fixtureWrites().GetCampaignCreature(context.Background(), row.ID)
	if err != nil {
		t.Fatalf("reler o NPC vizinho: %v", err)
	}
	if after.Name != row.Name {
		t.Errorf("o NPC da vizinha virou %q", after.Name)
	}
}

// A trava é do SERVIDOR, e não o botão escondido.
func TestOnlyTheGmTouchesTheCast(t *testing.T) {
	f := newSceneFixture(t)
	for _, path := range []string{
		"/elenco/npc/novo",
		"/elenco/npc/rascunho/ataque/nova",
		"/elenco/npc/rascunho/salvar",
	} {
		rec := f.requests(t, f.player, http.MethodPost, f.tableUrl()+path,
			bodyDraft(`"id":0,"nome":"Intruso","conjura":false,"bloco":{`+minimalBlock+`}`))
		if rec.Code != http.StatusForbidden {
			t.Errorf("o jogador alcançou %s: %d", path, rec.Code)
		}
	}
}

// Dois caminhos com duas telas seriam duas telas para envelhecer, e o defeito
// apareceria como "criar do zero não tem a aba de perícias". A prova é que os
// dois abrem devolvendo a MESMA forma de rascunho — o que muda é a semente.
func TestCreatingFromScratchAndEditingAreTheSameForm(t *testing.T) {
	f := newSceneFixture(t)
	f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/rascunho/salvar",
		bodyDraft(`"id":0,"nome":"Ogro","conjura":false,"bloco":{`+minimalBlock+`}`))

	doZero := f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/novo", "{}")
	fromCopy := f.posts(t, f.gm, f.tableUrl()+"/elenco/npc/"+npcId(t, f, "Ogro")+"/editar", "{}")

	for _, field := range []string{`"nd"`, `"tipo"`, `"size"`, `"attacks"`, `"skills"`, `"specialAbilities"`, `"conjura"`} {
		if !strings.Contains(doZero, field) {
			t.Errorf("criar do zero não tem %s:\n%s", field, doZero)
		}
		if !strings.Contains(fromCopy, field) {
			t.Errorf("editar não tem %s:\n%s", field, fromCopy)
		}
	}
	// A diferença é a SEMENTE, e ela precisa aparecer: o do zero não tem id.
	if !strings.Contains(doZero, `"id":0`) {
		t.Errorf("criar do zero nasceu com id:\n%s", doZero)
	}
	if strings.Contains(fromCopy, `"id":0`) {
		t.Errorf("editar abriu sem o id do NPC:\n%s", fromCopy)
	}
}

// npcId acha o id pelo nome, para o teste não depender do número que o banco
// escolheu.
func npcId(t *testing.T, f sceneFixture, name string) string {
	t.Helper()
	for _, npc := range f.s.tableScene.CampaignCast(context.Background(), f.campaignID) {
		if npc.Name == name {
			return strconv.FormatInt(npc.ID, 10)
		}
	}
	t.Fatalf("%q não está no elenco", name)
	return ""
}
