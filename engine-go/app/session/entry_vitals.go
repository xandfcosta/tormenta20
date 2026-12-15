package session

import (
	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// OS VITAIS DA FILA com o piso do livro. O PV desce abaixo de zero até o limiar
// da morte (p236), e esse número é do motor, que o regime não alcança — então
// esta camada, que conhece os dois, o calcula e o entrega (ALE-366).

// hpFloorOf é o PV mais baixo a que esta linha pode chegar. Linha sem PV máximo
// — o capanga digitado na hora — cai no –10, que é o único número que o livro
// dá para quem não tem total conhecido.
func hpFloorOf(s *live.SessionRuntimeState, entryID string) int64 {
	idx := live.FindEntryIndex(s, entryID)
	if idx < 0 {
		return engine.DeathThreshold(0)
	}
	return engine.DeathThreshold(live.DerefOr(s.Initiative[idx].HpMax, 0))
}

// flooredVitals decide os vitais absolutos da linha com o piso dela: o que a ficha devolveu depois de mudar, ou o
// que o mestre fixou no NPC. O piso vem daqui para nenhum chamador esquecê-lo — sem ele, o PV pararia em 0, e não
// no limiar da morte.
func flooredVitals(s *live.SessionRuntimeState, entryID string, hp, mp *int64) ([]live.SessionFact, error) {
	return live.SetEntryVitals(s, entryID, hp, mp, hpFloorOf(s, entryID))
}
