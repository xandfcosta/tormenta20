package table

import (
	"t20engine/domain/board"
	"t20engine/domain/live"
)

// boardDrawing é tudo o que o desenho de um tabuleiro precisa saber, já redigido para quem olha.
//
// A mesa, a Tela da mesa e o rascunho desenham o MESMO mapa por aqui. Eram três passos que cada um chamava na ordem dele — a
// cena, o estado das peças e as caras —, e uma ordem trocada deixava uma marca de fora sem erro nenhum.
type boardDrawing struct {
	Scene *board.BoardState
	// State é a fila de onde a peça tira a vez, o alvo e as condições, e nil no rascunho, que não tem mesa.
	State *live.SessionRuntimeState
	// Health é a porcentagem de PV por linha da fila (`saudeDaFila`). Quem não está nela tem o PV escondido de quem olha.
	Health map[string]int
	Viewer board.Mover
	// Mine são os personagens de quem olha.
	Mine                  map[int64]bool
	CampaignID, SessionID int64
	SheetConditions       map[int64][]string
	// SeesObjects diz que quem olha sabe o PV dos objetos: o mestre fora da lente.
	SeesObjects bool
	Faces       pieceFaces
}

// view é o tabuleiro pronto para a tela.
//
//	boardDrawing{Scene: scene, Viewer: board.Mover{Role: "gm"}, SeesObjects: true, Faces: faces}.view()
func (d boardDrawing) view() BoardView {
	v := d.withoutFaces()
	v.showStates(d.State, d.SheetConditions, d.SeesObjects)
	d.Faces.showOn(&v)
	v.showTexture(d.Faces.asset)
	return v
}
