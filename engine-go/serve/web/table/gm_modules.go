package table

import "github.com/a-h/templ"

// gmModule é um módulo da mesa infinita (ver GLOSSARY). A marcação leva tudo que a ilha precisa saber dele, e nem o
// `lib/gm-desk.ts` nem a folha de estilo têm uma lista própria: módulo novo é uma linha em gmModules.
type gmModule struct {
	// ID é o nome que o navegador casa, e o que o arranjo guardado no aparelho escreve.
	ID, Label, Icon string
	// Subject é como o aviso de desfazer o chama: "A Fila mudou de lugar".
	Subject string
	// Optional é o que entra e sai da mesa. Os outros estão sempre nela.
	Optional bool
	// Cells é o tamanho com que um opcional entra, em células.
	Cells gmModuleCells
	Body  templ.Component
	Attrs templ.Attributes
	// Opens é a expressão que o abre antes de a mesa o mostrar: a Fila recolhida não tem o que mostrar.
	Opens string
}

type gmModuleCells struct{ Width, Height int }

// gmModules é a lista ÚNICA dos módulos, na ordem da marcação.
//
// O corpo das notificações é vazio: o nó delas é um só, e a ilha o traz do pé da tela para o módulo.
func gmModules(v View) []gmModule {
	return []gmModule{
		{ID: "queue", Label: "Fila", Icon: "ListOrdered", Subject: "A Fila", Body: gmQueueModule(v), Attrs: surfaceShown(superficieDaMesa), Opens: "$gm_queue_open = true"},
		{ID: "board", Label: "Tabuleiro", Icon: "LayoutGrid", Subject: "O Tabuleiro", Body: gmBoardRegion(v), Attrs: surfaceShown(superficieDoTabuleiro)},
		{ID: "inbox", Label: "Notificações", Icon: "Bell", Subject: "O módulo das notificações", Optional: true, Cells: gmModuleCells{9, 11}, Body: gmInboxModule()},
		{ID: "scene", Label: "Cena", Icon: "Clapperboard", Subject: "A Cena", Optional: true, Cells: gmModuleCells{9, 6}, Body: gmScene(v)},
	}
}

// menuAttrs é o que a linha dele no menu de módulos faz além de pô-lo na mesa.
func (m gmModule) menuAttrs() templ.Attributes {
	if m.Opens == "" {
		return nil
	}
	return templ.Attributes{"data-on:click": m.Opens}
}
