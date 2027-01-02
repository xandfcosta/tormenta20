package table

import (
	"slices"

	"github.com/a-h/templ"

	"t20engine/serve/web/master"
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
	// Body desenha o miolo dele. É função para a lista não montar corpo nenhum a quem só quer os nomes.
	Body func(View) templ.Component
	// Surface é a superfície dele no celular, a que `barSurfaces` ou `moreSurfaces` leva. Vazia, ele não existe lá.
	Surface string
}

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
	tablesModule   = "tables"
)

// gmModules é a lista ÚNICA dos módulos, na ordem da marcação.
//
// O corpo das notificações é vazio: o nó delas é um só, e a ilha o traz do pé da tela para o módulo.
var gmModules = []gmModule{
	{ID: queueModule, Label: "Fila", Icon: "ListOrdered", Subject: "A Fila", Dock: dockLeft, OnDesk: true, Cells: gmModuleCells{8, 14}, Body: gmQueueModule, Surface: superficieDaMesa},
	{ID: boardModule, Label: "Tabuleiro", Icon: "LayoutGrid", Subject: "O Tabuleiro", Dock: dockLeft, OnDesk: true, Cells: gmModuleCells{18, 14}, Body: gmBoardRegion, Surface: superficieDoTabuleiro},
	{ID: inboxModule, Label: "Notificações", Icon: "Bell", Subject: "O módulo das notificações", Dock: dockBottom, Cells: gmModuleCells{9, 11}, Body: func(View) templ.Component { return gmInboxModule() }},
	{ID: notesModule, Label: "Notas", Icon: "FileText", Subject: "O módulo das notas", Dock: dockLeft, Cells: gmModuleCells{9, 11}, Page: notesPath, Body: func(v View) templ.Component { return gmConsultModule("Notas da sessão", gmNotesBody(v)) }, Surface: notesModule},
	{ID: groupModule, Label: "Grupo", Icon: "Users2", Subject: "O Grupo", Dock: dockRight, Cells: gmModuleCells{9, 14}, Page: string(pageGroup), Body: func(v View) templ.Component { return gmConsultModule("Personagens do grupo", gmGroupBody(v)) }, Surface: groupModule},
	{ID: castModule, Label: "Elenco", Icon: "Theater", Subject: "O Elenco", Dock: dockRight, Cells: gmModuleCells{9, 11}, Page: string(pageCast), Body: func(v View) templ.Component { return gmConsultModule("NPCs da campanha", gmCastBody(v)) }, Surface: castModule},
	{ID: bestiaryModule, Label: "Bestiário", Icon: "Skull", Subject: "O Bestiário", Dock: dockRight, Cells: gmModuleCells{9, 14}, Page: string(pageBestiary), Body: func(v View) templ.Component { return gmConsultModule("Criaturas do livro", gmBestiaryBody(v.Bestiary)) }, Surface: bestiaryModule},
	{ID: hazardsModule, Label: "Perigos", Icon: "TriangleAlert", Subject: "O módulo dos perigos", Dock: dockRight, Cells: gmModuleCells{9, 13}, Page: string(pageHazards), Body: func(v View) templ.Component { return gmConsultModule("Perigos do livro", gmHazardsBody(v)) }, Surface: hazardsModule},
	{ID: tablesModule, Label: "Tabelas", Icon: "Dices", Subject: "O módulo das tabelas", Dock: dockRight, Cells: gmModuleCells{9, 14}, Page: string(pageTables), Body: func(v View) templ.Component { return gmConsultModule("Tabelas do mestre", master.TablesModule(v.Book)) }, Surface: tablesModule},
	{ID: libraryModule, Label: "Biblioteca", Icon: "Images", Subject: "A Biblioteca", Dock: dockRight, Cells: gmModuleCells{9, 14}, Page: string(pageLibrary), Body: func(v View) templ.Component {
		return gmConsultModule("Imagens prontas e as suas", gmLibraryBody(v.libraryPanel()))
	}, Surface: libraryModule},
	{ID: sceneModule, Label: "Cena", Icon: "Clapperboard", Subject: "A Cena", Dock: dockRight, Cells: gmModuleCells{9, 6}, Body: gmScene, Surface: sceneModule},
}

// gmDockedAt são os módulos cujo ícone nasce em `side`.
func gmDockedAt(side gmDockSide) []gmModule {
	var docked []gmModule
	for _, m := range gmModules {
		if m.Dock == side {
			docked = append(docked, m)
		}
	}
	return docked
}

// gmModulesNamed são os módulos de `ids`, na ordem de `ids`.
func gmModulesNamed(ids []string) []gmModule {
	named := make([]gmModule, 0, len(ids))
	for _, id := range ids {
		named = append(named, gmModules[slices.IndexFunc(gmModules, func(m gmModule) bool { return m.ID == id })])
	}
	return named
}
