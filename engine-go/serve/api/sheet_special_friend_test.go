package api

import (
	"context"
	"strings"
	"testing"
)

// O ANIMAL DO AMIGO ESPECIAL TEM TELA. O poder único da origem Amigo dos Animais dá um animal de estimação com +2
// numa perícia à escolha, exceto Luta e Pontaria (p85). A perícia se escolhe num passo do Escolher, como o poder
// que a Capanga deixa escolher, e a escolha mora sob o id do poder único.

const specialFriend = "origin-amigo-animais-unique"

func TestTheSpecialFriendPetExpertiseIsPickedInTheChoices(t *testing.T) {
	f, id := barbaro(t, 5)
	if _, err := f.s.pools.Writes.ExecContext(context.Background(),
		`UPDATE characters SET origin = 'amigo-dos-animais', originChoices = '["`+specialFriend+`"]' WHERE id = ?`, id); err != nil {
		t.Fatalf("semear a origem: %v", err)
	}
	restartStartedTimelineOf(t, f.s, id)
	page := sheetTabWith(t, f, id, "abilities", `{"sheet_dialog":"power-choices"}`)
	_, step, ok := strings.Cut(page, `id="choice-step-origin-pick-`+specialFriend+`"`)
	if !ok {
		t.Fatal("o Escolher não tem o passo da perícia do animal do Amigo Especial")
	}
	step, _, _ = strings.Cut(step, `id="choice-step-`)
	if !strings.Contains(step, "/poderes/escolha/"+specialFriend+"/Atletismo") {
		t.Error("o passo não oferece Atletismo")
	}
	if strings.Contains(step, "/poderes/escolha/"+specialFriend+"/Luta") {
		t.Error("o passo oferece Luta, que o livro exclui (p85)")
	}
	// A tela não oferece Luta, mas o endereço se digita à mão: a recusa é do servidor, e não do botão que falta.
	if refusal := powerCommand(t, f, id, "escolha/"+specialFriend+"/Luta", ""); !strings.Contains(refusal, "Atletismo") {
		t.Errorf("escolher Luta à mão foi recusado com %q; want a recusa que lista as perícias que o livro oferece", refusal)
	}
	if _, picks := storedChoices(t, f.s, id); strings.Contains(picks, "Luta") {
		t.Errorf("a Luta mandada à mão foi gravada: %s", picks)
	}
	if refusal := powerCommand(t, f, id, "escolha/"+specialFriend+"/Atletismo", ""); refusal != "" {
		t.Fatalf("escolher Atletismo foi recusado: %q", refusal)
	}
	powers, picks := storedChoices(t, f.s, id)
	if !strings.Contains(picks, `"`+specialFriend+`":["Atletismo"]`) {
		t.Errorf("a escolha não foi gravada no poder único: %s", picks)
	}
	if strings.Contains(powers, specialFriend) {
		t.Errorf("a escolha pôs o poder único na lista de poderes escolhidos, e ele vem da origem: %s", powers)
	}
	if refusal := powerCommand(t, f, id, "origem/"+specialFriend, ""); refusal != "" {
		t.Fatalf("desmarcar o Amigo Especial foi recusado: %q", refusal)
	}
	if _, picks := storedChoices(t, f.s, id); strings.Contains(picks, specialFriend) {
		t.Errorf("o Amigo Especial saiu e a perícia do animal ficou: %s", picks)
	}
}
