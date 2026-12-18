package api

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"t20engine/infra/db/sqlcgen"
)

// O ANIMAL COMPRADO (p162) é parceiro, e mora na folha do item na Mochila, como o parceiro de poder mora na folha
// do poder: o patamar, o que ele dá, o Montar e o aviso do Cavalgar sem treino de guerra.

func TestTheBoughtHorseSheetMountsTheHorse(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Cavaleira comprada", "Guerreiro", 1, 0, 0)
	horse := itemSemeia(t, f, id, "cavalo", "Cavalo", "")
	key := fmt.Sprintf("item:%d:1:cavalo", horse)

	sheet := itemSheetOfBag(t, f, id, horse)
	for _, want := range []string{"Cavalo iniciante", "montado: deslocamento 12m", "Cavalgar CD 20 por rodada", "/poderes/monta/" + key} {
		if !strings.Contains(sheet, want) {
			t.Errorf("a folha do cavalo comprado não diz %q", want)
		}
	}
	// O animal não se veste nem se empunha: a folha dele não oferece o Equipar.
	if strings.Contains(sheet, ">Vestir<") || strings.Contains(sheet, "Empunhar (1 mão)") {
		t.Error("a folha do cavalo oferece vesti-lo ou empunhá-lo")
	}
	if refusal := powerCommand(t, f, id, "monta/"+key, ""); refusal != "" {
		t.Fatalf("montar o cavalo comprado foi recusado: %q", refusal)
	}
	if !strings.Contains(effectScreen(t, f, id), "Montado: cavalo iniciante") {
		t.Error("montado no cavalo comprado, a aba Efeitos não mostra a montaria")
	}
	if !strings.Contains(itemSheetOfBag(t, f, id, horse), ">Desmontar<") {
		t.Error("montado, a folha do cavalo oferece o Desmontar")
	}
}

// O cão de caça (p162) é perseguidor para quem é treinado em Adestramento e montaria para quem é menor que ele. O
// hynne treinado pode os dois, e a folha oferece a escolha; quem não pode nenhum vê o porquê.
func TestTheHuntingDogSheetChoosesWhatItServes(t *testing.T) {
	f := newSceneFixture(t)
	id := seedCharacterAtLevel(t, f.s, f.player, "Hynne do cão", "Guerreiro", 1, 0, 0)
	dog := itemSemeia(t, f, id, "cao-de-caca", "Cão de caça", "")
	choicePath := func(kind string) string { return fmt.Sprintf("/personagens/%d/itens/%d/parceiro/%s", id, dog, kind) }

	if sheet := itemSheetOfBag(t, f, id, dog); !strings.Contains(sheet, "Adestramento") || !strings.Contains(sheet, "p162") {
		t.Error("o humano sem treino não usa o cão, e a folha não diz por quê")
	} else if strings.Contains(sheet, "Perseguidor iniciante") {
		t.Error("o cão que o humano sem treino não usa aparece como perseguidor na folha")
	}

	seedPericia(t, f.s, id, "Adestramento", "charisma", true)
	if err := f.s.fixtureWrites().CreateRace(context.Background(), sqlcgen.CreateRaceParams{Characterid: id, Race: "hynne"}); err != nil {
		t.Fatalf("semear o hynne: %v", err)
	}
	sheet := itemSheetOfBag(t, f, id, dog)
	if !strings.Contains(sheet, "Perseguidor iniciante") || !strings.Contains(sheet, choicePath("cao-de-caca")) || !strings.Contains(sheet, choicePath("perseguidor")) {
		t.Fatal("o hynne treinado tem o cão como perseguidor, e a folha oferece as duas escolhas")
	}
	if !strings.Contains(sheet, ">Montaria<") {
		t.Error("a escolha do cão chama a espécie de montaria pelo nome do animal, e não de Montaria")
	}

	if refusal := bagCommand(t, f, id, fmt.Sprintf("itens/%d/parceiro/cao-de-caca", dog)); refusal != "" {
		t.Fatalf("escolher a montaria foi recusado: %q", refusal)
	}
	if got := storedItemChoice(t, f, dog); got != "cao-de-caca" {
		t.Errorf("a escolha gravada foi %q; want cao-de-caca", got)
	}
	if !strings.Contains(itemSheetOfBag(t, f, id, dog), "Cão de caça iniciante") {
		t.Error("com a montaria escolhida, a folha mostra o cão de caça montaria")
	}

	if refusal := bagCommand(t, f, id, fmt.Sprintf("itens/%d/parceiro/cavalo", dog)); !strings.Contains(refusal, "cavalo") {
		t.Errorf("escolher cavalo no cão deu %q; want a recusa", refusal)
	}
	horse := itemSemeia(t, f, id, "cavalo", "Cavalo", "")
	if refusal := bagCommand(t, f, id, fmt.Sprintf("itens/%d/parceiro/cavalo", horse)); !strings.Contains(refusal, "não tem escolha") {
		t.Errorf("escolher o tipo do cavalo deu %q; want a recusa", refusal)
	}
}
