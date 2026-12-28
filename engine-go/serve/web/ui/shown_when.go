package ui

import (
	"strings"

	"github.com/a-h/templ"
)

// ShownStart é como o nó aparece até o Datastar carregar e avaliar a condição. Quando quem sabe é o servidor, converta o
// que ele sabe: `ui.ShownStart(which == DefaultOpeningSurface)`.
type ShownStart bool

const (
	StartsShown  ShownStart = true
	StartsHidden ShownStart = false
)

// ShownWhen mostra o nó quando a condição do Datastar vale, e é o ÚNICO lugar que escreve `data-show`.
//
//	<p { ui.ShownWhen("$error != ''", ui.StartsHidden)... }>
//
// O começo é obrigatório porque o `data-show` só vale depois que o runtime carrega: o nó que não diz como nasce é
// pintado e some logo depois. Quem erra o começo só pisca; a condição corrige.
//
// `styles` é o estilo próprio do nó, com o `;` no fim, que tem de vir por aqui: um segundo `style` na mesma tag é descartado pelo
// navegador, sem erro.
func ShownWhen(condition string, start ShownStart, styles ...string) templ.Attributes {
	style := strings.Join(styles, "")
	if start == StartsHidden {
		style += "display:none"
	}
	attributes := templ.Attributes{"data-show": condition}
	if style != "" {
		attributes["style"] = style
	}
	return attributes
}
