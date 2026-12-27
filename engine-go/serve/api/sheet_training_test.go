package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"t20engine/domain/sheet"
)

func trainingGesture(t *testing.T, f sceneFixture, id int64, path string) string {
	t.Helper()
	body := f.requests(t, f.player, http.MethodPost, fmt.Sprintf("/personagens/%d/%s?tab=abilities&visao=nivel", id, path), "").Body.String()
	if refusal := sceneRefusal(body); refusal != "" {
		t.Fatalf("%s foi recusado: %q", path, refusal)
	}
	return body
}

// O treino vai e volta pela tela: receber, desfazer, e subir de nível com ele, que guarda o poder e encerra o treino.
func TestTheTrainingGesturesGoThroughTheScreen(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Guerreiro", 5, 0)
	const warrior = "treinamento/Guerreiro/"
	trained := trainingGesture(t, f, id, warrior+sheet.TrainedHitPoints)
	if !strings.Contains(trained, "Já somados ao máximo") {
		t.Error("o cartão do próximo nível não mostra o PV treinado")
	}
	if undone := trainingGesture(t, f, id, "treinamento/desfaz/"+sheet.TrainedHitPoints); !strings.Contains(undone, "Nenhum benefício ainda") {
		t.Error("desfazer o único benefício deixou o cartão com treino")
	}
	trainingGesture(t, f, id, warrior+sheet.TrainedAbility+"/vitalidade")
	row, found := rowWith(levelRows(t, f, id), sheet.LevelKindPower, "vitalidade")
	if !found || row.Level != 6 {
		t.Fatalf("o poder treinado ficou %+v, e devia esperar no nível 6", row)
	}
	trainingGesture(t, f, id, "nivel/Guerreiro/1")
	if after, found := rowWith(levelRows(t, f, id), sheet.LevelKindPower, "vitalidade"); !found || after != row {
		t.Errorf("o nível chegou, e a escolha foi de %+v para %+v", row, after)
	}
	if left := trainingRowsStored(t, f, id); left != 0 {
		t.Errorf("subir de nível deixou %d treino gravado", left)
	}
}

// Trocar de classe no meio do treino o apaga do banco, com o poder que ele escolheu.
func TestLevellingAnotherClassErasesTheStoredTraining(t *testing.T) {
	f, id := classCharacterWithMpSpent(t, "Guerreiro", 5, 0)
	trainingGesture(t, f, id, "treinamento/Guerreiro/"+sheet.TrainedAbility+"/vitalidade")
	trainingGesture(t, f, id, "classes/"+url.PathEscape("Bárbaro")+"/entra")
	if _, found := rowWith(levelRows(t, f, id), sheet.LevelKindPower, "vitalidade"); found || trainingRowsStored(t, f, id) != 0 {
		t.Error("a entrada em outra classe deixou o treino, ou o poder dele, gravado")
	}
}

func TestTheCampaignCopyKeepsTheTraining(t *testing.T) {
	f := newSceneFixture(t)
	if _, err := f.s.pools.Writes.ExecContext(context.Background(),
		`INSERT INTO character_training (characterId, className, hitPoints, manaPoints, expertises, ability) VALUES (?, 'Guerreiro', 1, 0, 1, '')`,
		f.charID); err != nil {
		t.Fatal(err)
	}
	if copied := cloneForCampaignTest(t, f); trainingRowsStored(t, f, copied) != 1 {
		t.Error("a cópia da mesa não trouxe o treino do rascunho")
	}
}

func trainingRowsStored(t *testing.T, f sceneFixture, id int64) int {
	t.Helper()
	var rows int
	if err := f.s.pools.Writes.QueryRowContext(context.Background(),
		"SELECT COUNT(*) FROM character_training WHERE characterId = ?", id).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	return rows
}
