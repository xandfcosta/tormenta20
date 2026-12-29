package sheetui

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/sheet"
)

func warriorInTraining(t *testing.T, training *engine.Training, classes ...sheet.ClassDTO) sheet.CharacterDTO {
	t.Helper()
	catalogs, err := book.EngineCatalogs()
	if err != nil {
		t.Fatal(err)
	}
	dto := sheet.CharacterDTO{Ruleset: engine.BookRuleset(catalogs), Constitution: 3, Training: training, Classes: classes, OriginChoices: "[]"}
	rows := []sheet.LevelChoiceDTO{}
	for _, class := range classes {
		dto.Level += class.Level
		for range class.Level {
			at := int64(len(rows) + 1)
			rows = append(rows, sheet.LevelChoiceDTO{ID: at, Level: at, Kind: sheet.LevelKindClass, Ref: class.ClassName})
		}
	}
	return sheet.WithLevelChoices(dto, rows)
}

func TestTheTrainingDialogShowsWhatTheNextLevelGives(t *testing.T) {
	dto := warriorInTraining(t, &engine.Training{ClassName: "Guerreiro", HitPoints: true}, sheet.ClassDTO{ClassName: "Guerreiro", Level: 5})
	view := trainingViewOf(dto, &trainingAsked{Class: "Guerreiro"})
	if view.Title != "Nível 6 · Guerreiro 6" || view.Dialog.Difficulty != 12 {
		t.Errorf("o cartão é %q, com CD %d", view.Title, view.Dialog.Difficulty)
	}
	lines := []string{}
	for _, row := range view.Dialog.Benefits {
		line := row.Name + " (" + row.Account + ")"
		if row.Trained {
			line += " já treinado"
		}
		lines = append(lines, line)
	}
	want := []string{
		"8 PV (5 da classe + 3 de Constituição) já treinado", "3 PM (3 da classe)", "Ataque Extra (Habilidade do Guerreiro 6)",
		"Um poder (De Guerreiro ou geral, no lugar de Ataque Extra)", "+1 em todas as perícias (O nível 6 é par)",
	}
	if !slices.Equal(lines, want) {
		t.Errorf("o diálogo mostra\n%s\ne devia mostrar\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	if left := trainingLeftText(*view); left != "3 PM, Ataque Extra, um poder ou +1 em todas as perícias" {
		t.Errorf("o que falta treinar saiu %q", left)
	}
}

// A ficha de duas classes escolhe a do próximo nível no primeiro treino; com ela escolhida, o diálogo não pergunta mais.
func TestTheClassIsAskedOnlyOnTheFirstTraining(t *testing.T) {
	classes := []sheet.ClassDTO{{ClassName: "Guerreiro", Level: 3}, {ClassName: "Bardo", Level: 1}}
	first := trainingViewOf(warriorInTraining(t, nil, classes...), trainingAskedIn(url.Values{"treinar": {""}}))
	if first.Class != "" || !slices.Equal(first.Dialog.Classes, []string{"Guerreiro", "Bardo"}) {
		t.Errorf("o primeiro treino pergunta %v, com a classe %q já posta", first.Dialog.Classes, first.Class)
	}
	next := trainingViewOf(warriorInTraining(t, &engine.Training{ClassName: "Bardo", ManaPoints: true}, classes...), nil)
	if next.Class != "Bardo" || next.Title != "Nível 5 · Bardo 2" || next.Dialog != nil {
		t.Errorf("o treino seguinte saiu %+v", next)
	}
}

func TestTheLastLevelHasNoTrainingCard(t *testing.T) {
	dto := warriorInTraining(t, nil, sheet.ClassDTO{ClassName: "Guerreiro", Level: 20})
	if view := trainingViewOf(dto, nil); view != nil {
		t.Errorf("o 20º nível oferece treino: %+v", view)
	}
}

func TestLevellingUpSaysWhatTheTrainingAlreadyGave(t *testing.T) {
	dto := warriorInTraining(t, &engine.Training{ClassName: "Guerreiro", HitPoints: true, Ability: "class.guerreiro.ataque-extra"},
		sheet.ClassDTO{ClassName: "Guerreiro", Level: 5})
	up := levelUpTrainingOf(dto)
	if want := "Já treinado: 8 PV, Ataque Extra. Falta receber: 3 PM, +1 em todas as perícias, um poder"; up.Account != want {
		t.Errorf("a classe do treino diz %q, e devia dizer %q", up.Account, want)
	}
	if trainingLoss(up, "Guerreiro") != "" || trainingLoss(up, "Bardo") != "O treino era de Guerreiro, e se perde" {
		t.Errorf("os avisos saíram %q e %q", trainingLoss(up, "Guerreiro"), trainingLoss(up, "Bardo"))
	}
	if loss := lastLevelOf(dto); !slices.Contains(loss.Lines, "Treinamento: 8 PV") {
		t.Errorf("o − não diz que o treino vai junto: %v", loss.Lines)
	}
}

// Na mesa em que o treino não acaba ao subir, o `+` diz que ele continua, e o que ainda se escolhe não some da conta.
func TestLevellingUpSaysWhenTheTrainingCarriesOver(t *testing.T) {
	dto := warriorInTraining(t, &engine.Training{ClassName: "Guerreiro", ToChoose: 1}, sheet.ClassDTO{ClassName: "Guerreiro", Level: 5})
	dto.IgnoredRules.TrainingEnds = true
	if got, want := levelUpText(levelUpTrainingOf(dto)), "O nível 6 dá só o que faltava, e o treino passa para o 7."; got != want {
		t.Errorf("o + diz %q, e devia dizer %q", got, want)
	}
	if card := trainingViewOf(dto, nil); trainingLeftTitle(*card) != "1 benefício a escolher" {
		t.Errorf("o cartão diz %q com um benefício a escolher", trainingLeftTitle(*card))
	}
}
