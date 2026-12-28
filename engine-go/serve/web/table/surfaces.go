package table

import (
	"fmt"

	"github.com/a-h/templ"
)

// AS SUPERFÍCIES DO JOGADOR.
//
// Cada superfície ocupa a TELA INTEIRA, e um seletor ancorado no topo troca
// entre elas. É a mesma decisão da forma do mestre, do outro lado da mesa: o que
// está na tela está inteiro.
//
// A FICHA e as AÇÕES só aparecem para QUEM TEM personagem na sessão. O mestre
// não tem "minha ficha" nem vez para gastar — ele vê a mesa inteira —, e um
// jogador sem personagem na campanha clicaria numa aba vazia.

const (
	superficieDasAcoes    = "acoes"
	superficieDaFicha     = "ficha"
	superficieDaMesa      = "mesa"
	superficieDoTabuleiro = "tabuleiro"
	DefaultOpeningSurface = superficieDaMesa
)

type playerSurface struct {
	ID    string
	Label string
	Icon  string
}

// PlayerSurfaces, na ordem em que aparecem.
//
// A MESA primeiro porque é ela que abre: quem entra na sessão quer saber de quem
// é a vez e quem está em cena, e o tabuleiro pode nem estar aberto.
var PlayerSurfaces = []playerSurface{
	{superficieDaMesa, "Mesa", "Users2"},
	{superficieDoTabuleiro, "Tabuleiro", "LayoutGrid"},
}

// surfaces são as superfícies que ESTE leitor recebe.
//
// A "Ficha" entra na frente das outras — primeiro o que é do jogador, depois o
// que é da mesa —, mas ela não é a que ABRE: quem entra na sessão quer saber de
// quem é a vez, e o `DefaultOpeningSurface` continua na Mesa.
func surfaces(v View) []playerSurface {
	if v.MySheet == nil {
		return PlayerSurfaces
	}
	// "Ficha" e não "Minha ficha": com QUATRO superfícies o telefone dá ~93px
	// por botão, e a 390px o rótulo longo sai truncado. A palavra é a do
	// glossário.
	//
	// AÇÕES VEM ANTES DA FICHA, e a ordem é a do uso: na vez dele o jogador quer
	// o que dá para fazer, e a ficha é onde ele vai quando a resposta não está
	// ali. A que ABRE continua sendo a Mesa — quem entra na sessão quer saber de
	// quem é a vez.
	withSheet := []playerSurface{
		{superficieDasAcoes, "Ações", "Swords"},
		{superficieDaFicha, "Ficha", "ScrollText"},
	}
	return append(withSheet, PlayerSurfaces...)
}

// surface é a condição que mostra uma superfície — e o mesmo teste marca o
// botão dela. Escrita aqui e não no `.templ` porque o id do botão tem de casar
// com o do painel, e dois literais divergem no dia em que alguém renomear um.
func surface(which string) string {
	return fmt.Sprintf("$surface === %q", which)
}

// surfaceShown é o `data-show` de uma superfície e o `display:none` de quem não é a da abertura: o `data-show` só vale
// depois que o Datastar carrega, e até lá as quatro apareceriam empilhadas.
//
//	surfaceShown(superficieDaFicha) // data-show="$surface === …" style="display:none"
func surfaceShown(which string) templ.Attributes {
	attrs := templ.Attributes{"data-show": surface(which)}
	if which == superficieDasAcoes {
		attrs["data-show"] = actionsSurfaceShows()
	}
	if which != DefaultOpeningSurface {
		attrs["style"] = "display:none"
	}
	return attrs
}

// surfaceMark marca o botão da superfície aberta. O `aria-current` escrito aqui vale até o Datastar carregar, pela
// mesma razão do `display:none` do surfaceShown.
//
//	surfaceMark(superficieDaMesa) // data-attr:aria-current="$surface === …" aria-current="page"
func surfaceMark(which string) templ.Attributes {
	opening := "false"
	if which == DefaultOpeningSurface {
		opening = "page"
	}
	return templ.Attributes{
		"aria-current":           opening,
		"data-attr:aria-current": surface(which) + " ? 'page' : 'false'",
	}
}

// pickSurface liga a pedida. Não desliga ao reclicar, ao contrário do
// trilho de ferramentas do mapa: uma superfície desligada não deixaria nada na
// tela.
func pickSurface(which string) string {
	return fmt.Sprintf("$surface = %q", which)
}

// sessionSurfaceIcon é o ícone de cada superfície na barra da sessão do
// jogador. Ações é o ALVO, e não as espadas: as espadas são da seção Combate
// da ficha, logo acima.
func sessionSurfaceIcon(id string) string {
	switch id {
	case superficieDasAcoes:
		return "Target"
	case superficieDaFicha:
		return "ScrollText"
	case superficieDaMesa:
		return "Users2"
	}
	return "LayoutGrid"
}
