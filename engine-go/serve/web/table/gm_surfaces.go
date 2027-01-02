package table

import (
	"fmt"
	"slices"
	"strings"

	"t20engine/domain/live"
	"t20engine/serve/web/ds"
)

// AS SUPERFÍCIES DO MESTRE NO CELULAR: o que ocupa a tela, uma por vez. São os mesmos módulos da mesa infinita
// (`gmModules`), e nenhuma recarrega nem abre outra aba: trocar é um sinal, e o que se digitou numa continua lá.

// barSurfaces e moreSurfaces são por onde se chega a cada uma, na ordem da tela: a barra, e a folha do Mais. É uma
// ordem à parte da dos módulos, que é a dos ícones nas bordas do desktop.
var (
	barSurfaces  = []string{queueModule, boardModule, groupModule, bestiaryModule}
	moreSurfaces = []string{sceneModule, castModule, hazardsModule, tablesModule, libraryModule, notesModule}
)

// moreSheet é o id da folha do Mais, e o que o botão da barra abre.
const moreSheet = "gm-more"

// onThePhone diz, numa expressão, que a tela é a mesa do mestre na largura em que as superfícies se revezam. As
// páginas à parte dividem o corpo com os módulos e não têm superfície nenhuma: nelas o elo segue sendo elo.
const onThePhone = "(document.querySelector('[data-desk]') && !window.matchMedia('(min-width: 64rem)').matches)"

// picksGmSurface mostra a superfície. A da barra fica lembrada, porque é para ela que se volta ao fechar uma do Mais.
func picksGmSurface(m gmModule) string {
	if slices.Contains(barSurfaces, m.ID) {
		return showsBarSurface(m.Surface)
	}
	return fmt.Sprintf("$surface = %q; document.getElementById('%s').hidePopover()", m.Surface, moreSheet)
}

// showsBarSurface é uma expressão só, e não duas instruções: ela também entra no meio de um `&&` e de um `?:`.
func showsBarSurface(which string) string {
	return fmt.Sprintf("($surface = %q, $gm_bar_surface = %q)", which, which)
}

// linksToGmSurface é o que um elo para uma página à parte faz antes de navegar: no celular, a página é uma superfície
// daqui.
//
//	<a href=… data-on:click={ linksToGmSurface(bestiaryModule) }>
func linksToGmSurface(which string) string {
	shows := fmt.Sprintf("$surface = %q", which)
	if slices.Contains(barSurfaces, which) {
		shows = showsBarSurface(which)
	}
	return fmt.Sprintf("%s && (evt.preventDefault(), %s)", onThePhone, shows)
}

// moreMark acende o Mais enquanto a superfície aberta é uma das dele.
func moreMark() string {
	var inside []string
	for _, m := range gmModulesNamed(moreSurfaces) {
		inside = append(inside, surface(m.Surface))
	}
	return "(" + strings.Join(inside, " || ") + ") ? 'page' : 'false'"
}

// sceneKinds são as três cenas do livro (p252), na ordem em que a mesa as oferece.
var sceneKinds = []live.SceneKind{live.SceneAction, live.SceneExploration, live.SceneRoleplay}

// startsSceneWith é o peso do botão de cada cena: a de ação é a que mais se começa.
func startsSceneWith(kind live.SceneKind) ds.ButtonVariant {
	if kind == live.SceneAction {
		return ds.ButtonPrimary
	}
	return ds.ButtonSecondary
}
