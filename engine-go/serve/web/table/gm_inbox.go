package table

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"

	"t20engine/domain/live"
)

// AS NOTIFICAÇÕES DO MESTRE (ver GLOSSARY, **notificações**, **pedido** e **sino**): o que cada pedido é para o
// navegador, que mostra o aviso quando a CHAVE dele muda, e o que o sino conta.

// attackRequestKey é a chave do ataque proposto, vazia quando ele não espera o mestre: o dano é rolado por quem
// atacou, e o ataque encerrado não pede mais nada. O estágio entra na chave porque julgar e confirmar são duas
// perguntas.
func attackRequestKey(a *attackProposal) string {
	if a == nil {
		return ""
	}
	switch a.Stage {
	case stageJudge, stageManeuver, stageConfirm:
		return a.Stage + ":" + a.Attacker + ":" + a.TargetEntryID
	}
	return ""
}

// moveRequestKey é a chave do movimento proposto: a peça, e não o caminho, para mais uma parada no mesmo
// movimento não reabrir o aviso que o mestre já viu.
func moveRequestKey(m *moveView) string {
	if m == nil || !m.Mine {
		return ""
	}
	return m.TokenID
}

// bleedingRequestKey é a chave do teste de quem sangra: o dado que o passo pede e a frase, que diz de quem é, ou nada
// quando só resta a frase. O dado sozinho seria o mesmo em duas vezes seguidas de quem sangra.
func bleedingRequestKey(b *bleedingView) string {
	if b == nil || !b.CanAnswer || b.Die == "" {
		return ""
	}
	return b.Die + ":" + b.Line
}

// bannerRequestKey é a chave do Estandarte: os cavaleiros que ainda o oferecem, e não os aliados que faltam,
// para entregar a um não reabrir o aviso.
func bannerRequestKey(bands []bannerBand) string {
	keys := make([]string, len(bands))
	for i, band := range bands {
		keys[i] = band.Done
	}
	return strings.Join(keys, " ")
}

// openMarksKey é a chave do Marcar: o que está aberto, para o aviso aparecer quando mais um abre e não a cada marca.
func openMarksKey(open []live.OpenTally) string {
	keys := make([]string, len(open))
	for i, o := range open {
		if o.Clock != nil {
			keys[i] = o.Clock.ID
		} else {
			keys[i] = o.Tests[0].ID
		}
	}
	return strings.Join(keys, " ")
}

// gmRequestEntry é um pedido na lista das notificações: o invólucro dele no painel e a região que o fluxo remenda.
type gmRequestEntry struct {
	// Kind e What são do invólucro: o nome que o navegador casa, e o que os botões dizem abrir ou fechar.
	Kind, What string
	// Region é o id da raiz de Body, que o fluxo remenda.
	Region string
	Body   templ.Component
	// Key distingue este pedido do anterior, e é vazia quando ele não espera o mestre.
	Key string
	// Ongoing é o que fica aberto a cena inteira (o Marcar): o sino não o conta, ou nunca voltaria a zero.
	Ongoing bool
	// Compact é o que, no celular, chega recolhido: a lista de aliados do Estandarte tomaria a tela de quem não a pediu,
	// e a cabeça do movimento já traz o Confirmar.
	Compact bool
	Attrs   templ.Attributes
}

// gmRequests é a lista ÚNICA dos pedidos, na ordem do painel: dela saem o painel, a conta do sino e as regiões do
// fluxo. Em três listas, um pedido novo aparecia no painel e o sino não o dizia.
func gmRequests(v View) []gmRequestEntry {
	return []gmRequestEntry{
		{Kind: "attack", What: "o ataque", Region: "table-attack", Body: gmAttack(v), Key: attackRequestKey(v.Attack)},
		{Kind: "move", What: "o movimento", Region: "table-move", Body: gmMove(v.Board), Key: moveRequestKey(v.Board.Movement), Compact: true, Attrs: templ.Attributes{"data-attr:data-in-place": surface(superficieDoTabuleiro)}},
		{Kind: "bleeding", What: "o sangramento", Region: "table-bleeding", Body: gmBleeding(v), Key: bleedingRequestKey(v.Bleeding)},
		{Kind: "banner", What: "o Estandarte", Region: "table-banner", Body: gmBanner(v), Key: bannerRequestKey(v.Banners), Compact: true},
		{Kind: "marks", What: "o Marcar", Region: "table-extended-marks", Body: gmExtendedMarks(v), Key: openMarksKey(v.Open), Ongoing: true, Compact: true},
	}
}

// requestsWaiting é quantos pedidos esperam o mestre.
//
// Exemplo: um ataque para julgar e um movimento proposto dão 2.
func requestsWaiting(v View) int {
	waiting := 0
	for _, request := range gmRequests(v) {
		if request.Key != "" && !request.Ongoing {
			waiting++
		}
	}
	return waiting
}

// bellLabel é o nome do sino para quem não vê o número.
func bellLabel(waiting int) string {
	if waiting == 0 {
		return "Notificações: nada esperando"
	}
	return fmt.Sprintf("Notificações: %d esperando", waiting)
}

// bellSignals leva a conta ao sino: `$gm_waiting` é o número, e `$gm_bell` o nome dele. O remendo da linha do turno
// troca o atributo, e o Datastar o reaplica. Um `data-effect` que escrevesse os dois se realimentava e travava a página.
//
//	bellSignals(1) // {gm_waiting: 1, gm_bell: "Notificações: 1 esperando"}
func bellSignals(waiting int) string {
	return fmt.Sprintf("{gm_waiting: %d, gm_bell: %q}", waiting, bellLabel(waiting))
}
