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
}

type gmModuleCells struct{ Width, Height int }

// gmModules é a lista ÚNICA dos módulos, na ordem da marcação.
//
// O corpo das notificações é vazio: o nó delas é um só, e a ilha o traz do pé da tela para o módulo.
func gmModules(v View) []gmModule {
	return []gmModule{
		{ID: "queue", Label: "Fila", Icon: "ListOrdered", Subject: "A Fila", Body: gmQueueModule(v), Attrs: surfaceShown(superficieDaMesa)},
		{ID: "board", Label: "Tabuleiro", Icon: "LayoutGrid", Subject: "O Tabuleiro", Body: gmBoardRegion(v), Attrs: surfaceShown(superficieDoTabuleiro)},
		{ID: "inbox", Label: "Notificações", Icon: "Bell", Subject: "O módulo das notificações", Optional: true, Cells: gmModuleCells{9, 11}, Body: gmInboxModule()},
	}
}
