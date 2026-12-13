package api

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// O ZUMBIFICAR (Tenebra, p136) dá o cadáver reanimado como parceiro: o tipo se escolhe no passo Devoção, como a
// escolha de um poder (decisão do dono), e o Usar o chama por um dia.

const zombieCall = "deus.tenebra.zumbificar"

// tenebraDevote é o ladino devoto de Tenebra com o Zumbificar, em sessão, com o PM cheio.
func tenebraDevote(t *testing.T) (sceneFixture, int64) {
	t.Helper()
	f, id := classCharacterWithMpSpent(t, "Ladino", 3, 0)
	for _, path := range []string{devotionPath("tenebra"), grantedPath("zumbificar")} {
		if refusal := powerCommand(t, f, id, path, ""); refusal != "" {
			t.Fatalf("%s: %q", path, refusal)
		}
	}
	return f, id
}

// O passo Devoção oferece os três tipos do livro na linha do Zumbificar, e só eles; sem a escolha, o Usar recusa
// antes de cobrar.
func TestTheZombieTypeIsChosenInTheDevotionStep(t *testing.T) {
	f, id := tenebraDevote(t)
	screen := powerScreen(t, f, id)
	for _, kind := range []string{"combatente", "fortao", "guardiao"} {
		if !strings.Contains(screen, "/poderes/escolha/zumbificar/"+kind) {
			t.Errorf("o passo Devoção não oferece o cadáver %s (p136)", kind)
		}
	}
	if strings.Contains(screen, "/poderes/escolha/zumbificar/adepto") {
		t.Error("o passo Devoção oferece o cadáver adepto; o livro limita a combatente, fortão ou guardião (p136)")
	}
	if step := choiceStepTitled(t, screen, "Devoção"); step.Tag != "falta 1" {
		t.Errorf("o passo Devoção sem o tipo do cadáver diz %q; falta escolher o tipo", step.Tag)
	}
	before, _ := partnerCallSheet(t, f, id)
	if refusal := powerCommand(t, f, id, "usa/"+zombieCall, ""); !strings.Contains(refusal, "tipo do parceiro") {
		t.Errorf("o Zumbificar sem o tipo saiu com a recusa %q; ele não tem quem reanimar", refusal)
	}
	if after, _ := partnerCallSheet(t, f, id); after.ManaAvailable() != before.ManaAvailable() {
		t.Errorf("o Usar recusado cobrou %d PM", before.ManaAvailable()-after.ManaAvailable())
	}
}

// Com o tipo escolhido, o Usar gasta 3 PM e reanima o cadáver, que fica pelo dia: o fim da cena não o leva.
func TestZumbificarRaisesTheCorpseForADay(t *testing.T) {
	f, id := tenebraDevote(t)
	if refusal := powerCommand(t, f, id, "escolha/zumbificar/fortao", ""); refusal != "" {
		t.Fatalf("escolher o cadáver fortão foi recusado: %q", refusal)
	}
	if powers, _ := storedChoices(t, f.s, id); strings.Contains(powers, "zumbificar") {
		t.Errorf("escolher o tipo pôs o Zumbificar nos poderes da classe (%s); o poder concedido não ocupa vaga", powers)
	}
	if step := choiceStepTitled(t, powerScreen(t, f, id), "Devoção"); step.Tag != "feito" {
		t.Errorf("o passo Devoção com o tipo escolhido ainda diz %q", step.Tag)
	}
	before, partners := partnerCallSheet(t, f, id)
	if want := "Zumbificar: fortão iniciante (ausente)"; len(partners) != 1 || partners[0] != want {
		t.Fatalf("antes de reanimar o devoto tem %v; want %q", partners, want)
	}
	if !strings.Contains(powerScreen(t, f, id), "não está presente: chame com o Usar") {
		t.Error("a folha do Zumbificar não diz que o cadáver ausente se reanima com o Usar")
	}
	if refusal := powerCommand(t, f, id, "usa/"+zombieCall, ""); refusal != "" {
		t.Fatalf("reanimar o cadáver foi recusado: %q", refusal)
	}
	after, partners := partnerCallSheet(t, f, id)
	if want := "Zumbificar: fortão iniciante"; len(partners) != 1 || partners[0] != want {
		t.Errorf("depois do Usar o devoto tem %v; o livro dá %q (p136)", partners, want)
	}
	if !strings.Contains(powerScreen(t, f, id), "Fortão iniciante") {
		t.Error("a folha do Zumbificar não mostra o cadáver reanimado, o fortão iniciante")
	}
	if spent := before.ManaAvailable() - after.ManaAvailable(); spent != 3 {
		t.Errorf("reanimar o cadáver custou %d PM, e o livro diz 3 (p136)", spent)
	}
	if status, err := f.s.tableRules().EndScene(context.Background(), AuthUser{ID: f.player}, id); err != nil {
		t.Fatalf("expirar a cena: %d %v", status, err)
	}
	if _, partners := partnerCallSheet(t, f, id); len(partners) != 1 || strings.HasSuffix(partners[0], "(ausente)") {
		t.Errorf("o fim da cena levou o cadáver (%v); ele dura um dia (p136)", partners)
	}
}

// raisedCorpse é o devoto com o cadáver fortão reanimado.
func raisedCorpse(t *testing.T) (sceneFixture, int64) {
	t.Helper()
	f, id := tenebraDevote(t)
	for _, path := range []string{"escolha/zumbificar/fortao", "usa/" + zombieCall} {
		if refusal := powerCommand(t, f, id, path, ""); refusal != "" {
			t.Fatalf("%s: %q", path, refusal)
		}
	}
	return f, id
}

const corpseSacrifice = "/vitais/pv/sacrificio/" + zombieCall + "/"

// O SACRIFÍCIO (decisão do dono): com o cadáver presente, o diálogo do PV oferece o Dano que o sacrifica, ao lado do
// Dano; sem cadáver, não há o que sacrificar.
func TestTheHitPointDialogOffersTheCorpseSacrifice(t *testing.T) {
	f, id := tenebraDevote(t)
	if refusal := powerCommand(t, f, id, "escolha/zumbificar/fortao", ""); refusal != "" {
		t.Fatalf("escolher o cadáver fortão foi recusado: %q", refusal)
	}
	page := func() string {
		return f.requests(t, f.player, http.MethodGet, fmt.Sprintf("/personagens/%d", id), "").Body.String()
	}
	if strings.Contains(page(), "sacrificando o cadáver") {
		t.Error("o diálogo do PV oferece sacrificar o cadáver ausente, que não foi reanimado")
	}
	f, id = raisedCorpse(t)
	screen := page()
	if !strings.Contains(screen, "Dano, sacrificando o cadáver") || !strings.Contains(screen, corpseSacrifice) {
		t.Error("com o cadáver presente, o diálogo do PV não oferece o Dano que o sacrifica (p136)")
	}
}

// Sacrificar o cadáver ao sofrer 7 de dano tira só 3 PV, a metade arredondada para baixo (p136, p226), e o
// cadáver é destruído: o efeito que o reanimou sai.
func TestSacrificingTheCorpseHalvesTheDamageAndDestroysIt(t *testing.T) {
	f, id := raisedCorpse(t)
	before := poolsOf(t, f.s, id).HpCurrent
	if refusal := sheetPost(t, f, id, corpseSacrifice+"7", ""); refusal != "" {
		t.Fatalf("sacrificar o cadáver foi recusado: %q", refusal)
	}
	if lost := before - poolsOf(t, f.s, id).HpCurrent; lost != 3 {
		t.Errorf("sacrificar o cadáver contra 7 de dano tirou %d PV; o livro dá a metade, 3 (p136, p226)", lost)
	}
	if _, partners := partnerCallSheet(t, f, id); len(partners) != 1 || !strings.HasSuffix(partners[0], "(ausente)") {
		t.Errorf("depois do sacrifício o devoto tem %v; o cadáver é destruído (p136)", partners)
	}
	again := poolsOf(t, f.s, id).HpCurrent
	if refusal := sheetPost(t, f, id, corpseSacrifice+"7", ""); refusal == "" {
		t.Error("sacrificar de novo o cadáver destruído não foi recusado")
	}
	if now := poolsOf(t, f.s, id).HpCurrent; now != again {
		t.Errorf("o sacrifício recusado mexeu no PV: %d virou %d", again, now)
	}
}
