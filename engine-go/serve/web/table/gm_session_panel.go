package table

import (
	"fmt"
	"time"

	"t20engine/domain/live"
)

// clockOf escreve a hora de um instante gravado, no fuso da máquina, que é o da mesa. O que não se lê sai vazio.
//
//	clockOf("2026-12-29T23:10:00Z") // "20:10"
func clockOf(iso string) string {
	at, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return ""
	}
	return at.In(time.Local).Format("15:04")
}

// sceneClock diz como a cena em curso mede o tempo: só a de ação conta rodadas (p252).
func (v View) sceneClock() string {
	if v.Scene.Kind != live.SceneAction {
		return "O tempo corre solto, sem turnos."
	}
	return fmt.Sprintf("Rodada %d", v.Round)
}

// sceneLine é a cena numa linha, para o painel da sessão.
func (v View) sceneLine() string {
	switch {
	case v.Scene == nil:
		return "nenhuma"
	case v.Scene.Kind == live.SceneAction:
		return fmt.Sprintf("%s · rodada %d", v.Scene.Name, v.Round)
	}
	return v.Scene.Name
}
