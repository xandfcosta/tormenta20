package api

import (
	"context"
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
	if refusal := powerCommand(t, f, id, "usa/"+zombieCall, ""); refusal != "" {
		t.Fatalf("reanimar o cadáver foi recusado: %q", refusal)
	}
	after, partners := partnerCallSheet(t, f, id)
	if want := "Zumbificar: fortão iniciante"; len(partners) != 1 || partners[0] != want {
		t.Errorf("depois do Usar o devoto tem %v; o livro dá %q (p136)", partners, want)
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
