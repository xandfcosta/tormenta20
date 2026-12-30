package table

import (
	"slices"

	"github.com/a-h/templ"
)

// gmModule é um módulo da mesa infinita (ver GLOSSARY). A marcação leva tudo que a ilha precisa saber dele, e nem o
// `lib/gm-desk.ts` nem a folha de estilo têm uma lista própria: módulo novo é uma linha em gmModules.
type gmModule struct {
	// ID é o nome que o navegador casa, e o que o arranjo guardado no aparelho escreve.
	ID, Label, Icon string
	// Subject é como o aviso de desfazer o chama: "A Fila mudou de lugar".
	Subject string
	// Dock é a borda ou barra onde o ícone dele nasce, e OnDesk diz que a mesa abre com ele posto.
	Dock   gmDockSide
	OnDesk bool
	// Cells é o tamanho com que ele entra na mesa, em células.
	Cells gmModuleCells
	// Page é a página à parte do módulo, que ele abre em outra janela; vazio, ele só existe na mesa.
	Page string
	Body templ.Component
	// Surface é a superfície dele no celular, e Spot, por onde se chega a ela. Vazia, ele não existe lá.
	Surface string
	Spot    gmSurfaceSpot
}

// gmSurfaceSpot é o caminho até uma superfície do mestre no celular.
type gmSurfaceSpot string

const (
	spotBar  gmSurfaceSpot = "bar"
	spotMore gmSurfaceSpot = "more"
)

type gmModuleCells struct{ Width, Height int }

// gmDockSide é uma borda ou barra da mesa do mestre (ver GLOSSARY).
type gmDockSide struct{ ID, Name, Icon string }

var (
	dockLeft   = gmDockSide{"left", "na borda esquerda", "PanelLeft"}
	dockTop    = gmDockSide{"top", "na barra de cima", "PanelTop"}
	dockBottom = gmDockSide{"bottom", "na barra de baixo", "PanelBottom"}
	dockRight  = gmDockSide{"right", "na borda direita", "PanelRight"}
)

// gmDockSides são as quatro, na ordem dos botões do menu de módulos.
var gmDockSides = []gmDockSide{dockLeft, dockTop, dockBottom, dockRight}

// inboxModule é o módulo das notificações, o único cujo ícone, o sino, fica à vista mesmo com ele na mesa.
const inboxModule = "inbox"

const (
	queueModule = "queue"
	boardModule = "board"
	sceneModule = "scene"
)

// Os módulos que também são página à parte: a página diz qual ela é, e a mesa a reconhece.
const (
	notesModule    = "notes"
	groupModule    = "group"
	castModule     = "cast"
	bestiaryModule = "bestiary"
	hazardsModule  = "hazards"
	libraryModule  = "library"
)

// gmModules é a lista ÚNICA dos módulos, na ordem da marcação.
//
// O corpo das notificações é vazio: o nó delas é um só, e a ilha o traz do pé da tela para o módulo.
func gmModules(v View) []gmModule {
	return []gmModule{
		{ID: queueModule, Label: "Fila", Icon: "ListOrdered", Subject: "A Fila", Dock: dockLeft, OnDesk: true, Cells: gmModuleCells{8, 14}, Body: gmQueueModule(v), Surface: superficieDaMesa, Spot: spotBar},
		{ID: boardModule, Label: "Tabuleiro", Icon: "LayoutGrid", Subject: "O Tabuleiro", Dock: dockLeft, OnDesk: true, Cells: gmModuleCells{18, 14}, Body: gmBoardRegion(v), Surface: superficieDoTabuleiro, Spot: spotBar},
		{ID: inboxModule, Label: "Notificações", Icon: "Bell", Subject: "O módulo das notificações", Dock: dockBottom, Cells: gmModuleCells{9, 11}, Body: gmInboxModule()},
		{ID: notesModule, Label: "Notas", Icon: "FileText", Subject: "O módulo das notas", Dock: dockLeft, Cells: gmModuleCells{9, 11}, Page: notesPath, Body: gmConsultModule("Notas da sessão", gmNotesBody(v)), Surface: notesModule, Spot: spotMore},
		{ID: groupModule, Label: "Grupo", Icon: "Users2", Subject: "O Grupo", Dock: dockRight, Cells: gmModuleCells{9, 14}, Page: string(pageGroup), Body: gmConsultModule("Personagens do grupo", gmGroupBody(v)), Surface: groupModule, Spot: spotBar},
		{ID: castModule, Label: "Elenco", Icon: "Theater", Subject: "O Elenco", Dock: dockRight, Cells: gmModuleCells{9, 11}, Page: string(pageCast), Body: gmConsultModule("NPCs da campanha", gmCastBody(v)), Surface: castModule, Spot: spotMore},
		{ID: bestiaryModule, Label: "Bestiário", Icon: "Skull", Subject: "O Bestiário", Dock: dockRight, Cells: gmModuleCells{9, 14}, Page: string(pageBestiary), Body: gmConsultModule("Criaturas do livro", gmBestiaryBody(v.Bestiary)), Surface: bestiaryModule, Spot: spotBar},
		{ID: hazardsModule, Label: "Perigos", Icon: "TriangleAlert", Subject: "O módulo dos perigos", Dock: dockRight, Cells: gmModuleCells{9, 13}, Page: string(pageHazards), Body: gmConsultModule("Perigos do livro", gmHazardsBody(v)), Surface: hazardsModule, Spot: spotMore},
		{ID: libraryModule, Label: "Biblioteca", Icon: "Images", Subject: "A Biblioteca", Dock: dockRight, Cells: gmModuleCells{9, 14}, Page: string(pageLibrary), Body: gmConsultModule("Imagens prontas e as suas", gmLibraryBody(v.libraryPanel())), Surface: libraryModule, Spot: spotMore},
		{ID: sceneModule, Label: "Cena", Icon: "Clapperboard", Subject: "A Cena", Dock: dockRight, Cells: gmModuleCells{9, 6}, Body: gmScene(v), Surface: sceneModule, Spot: spotMore},
	}
}

// gmDockedAt são os módulos cujo ícone nasce em `side`.
func gmDockedAt(v View, side gmDockSide) []gmModule {
	return slices.DeleteFunc(gmModules(v), func(m gmModule) bool { return m.Dock != side })
}

// gmSurfacesAt são os módulos cuja superfície, no celular, se alcança por `spot`.
func gmSurfacesAt(v View, spot gmSurfaceSpot) []gmModule {
	return slices.DeleteFunc(gmModules(v), func(m gmModule) bool { return m.Spot != spot })
}
